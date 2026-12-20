package cameras

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"
)

type fixture struct {
	app   *tests.TestApp
	s     *service
	users map[string]*core.Record
	keys  map[string]string
	url   string
}

func newFixture(t *testing.T, config *Config) *fixture {
	t.Helper()
	app, err := tests.NewTestApp(t.TempDir())
	require.NoError(t, err)
	t.Cleanup(app.Cleanup)
	collection, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		collection = core.NewAuthCollection("users")
	}
	collection.Fields.Add(&core.TextField{Name: "role"})
	require.NoError(t, app.Save(collection))
	f := &fixture{app: app, users: map[string]*core.Record{}, keys: map[string]string{}}
	for _, role := range []string{"admin", "viewer", "other"} {
		user := core.NewRecord(collection)
		user.Set("email", role+"@example.test")
		user.Set("password", "test-password-only-123")
		user.Set("role", role)
		require.NoError(t, app.Save(user))
		f.users[role] = user
		f.keys[role], err = user.NewAuthToken()
		require.NoError(t, err)
	}
	if config != nil && len(config.Cameras) > 0 {
		config.Cameras[0].Viewers = []string{f.users["viewer"].Id}
	}
	f.s, err = newService(app, config, "relay-user", "relay-password")
	require.NoError(t, err)
	f.s.authInterval = 20 * time.Millisecond
	router, err := apis.NewRouter(app)
	require.NoError(t, err)
	f.s.registerRoutes(&core.ServeEvent{App: app, Router: router})
	mux, err := router.BuildMux()
	require.NoError(t, err)
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	f.url = server.URL
	return f
}

func (f *fixture) request(t *testing.T, method, path, user string, body string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(method, f.url+path, strings.NewReader(body))
	require.NoError(t, err)
	if user != "" {
		req.Header.Set("Authorization", f.keys[user])
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	response, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer response.Body.Close()
	contents, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	return response.StatusCode, string(contents)
}

func (f *fixture) ticket(t *testing.T, user, quality string) string {
	t.Helper()
	status, body := f.request(t, http.MethodPost, "/api/beszel/cameras/camera_1/ticket", user, `{"quality":"`+quality+`"}`)
	require.Equal(t, http.StatusOK, status, body)
	var response struct {
		Ticket    string `json:"ticket"`
		ExpiresIn int    `json:"expiresIn"`
	}
	require.NoError(t, json.Unmarshal([]byte(body), &response))
	require.Equal(t, 30, response.ExpiresIn)
	return response.Ticket
}

func (f *fixture) connect(t *testing.T, ticket string) *websocket.Conn {
	t.Helper()
	conn, response, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(f.url, "http")+"/api/beszel/cameras/camera_1/stream?t="+ticket, http.Header{"Origin": []string{f.url}})
	if response != nil && response.Body != nil {
		defer response.Body.Close()
	}
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	require.NoError(t, conn.WriteJSON(mseMessage{Type: "mse", Value: "avc1.640029,avc1.42E01E"}))
	return conn
}

func TestCatalogAndTicketAuthorization(t *testing.T) {
	config := testConfig()
	config.Cameras = append(config.Cameras, Camera{ID: "camera_2", Name: "Camera 2", Stream: "another_private_alias"})
	f := newFixture(t, config)
	status, _ := f.request(t, http.MethodGet, "/api/beszel/cameras", "", "")
	require.Equal(t, http.StatusUnauthorized, status)
	for _, test := range []struct {
		user  string
		count int
	}{{"admin", 2}, {"viewer", 1}, {"other", 0}} {
		status, body := f.request(t, http.MethodGet, "/api/beszel/cameras", test.user, "")
		require.Equal(t, http.StatusOK, status)
		var catalog catalogResponse
		require.NoError(t, json.Unmarshal([]byte(body), &catalog))
		require.True(t, catalog.Enabled)
		require.Len(t, catalog.Cameras, test.count)
		for _, secret := range []string{"private_preview", "private_main", "another_private_alias", "go2rtc_url", "relay-password", "viewers"} {
			require.NotContains(t, body, secret)
		}
	}
	status, _ = f.request(t, http.MethodPost, "/api/beszel/cameras/camera_1/ticket", "other", `{"quality":"preview"}`)
	require.Equal(t, http.StatusNotFound, status)
	for _, body := range []string{`{"quality":"invalid"}`, `{"quality":"preview","url":"rtsp://source"}`, `{"quality":"preview"} {}`, `{"quality":"preview"}` + strings.Repeat(" ", 1025)} {
		status, _ := f.request(t, http.MethodPost, "/api/beszel/cameras/camera_1/ticket", "admin", body)
		require.Equal(t, http.StatusBadRequest, status)
	}
	require.Len(t, f.ticket(t, "viewer", "main"), 64)
	status, _ = f.request(t, http.MethodPost, "/api/beszel/cameras/camera_2/ticket", "admin", `{"quality":"main"}`)
	require.Equal(t, http.StatusBadRequest, status)
}

func TestDisabledCatalog(t *testing.T) {
	f := newFixture(t, nil)
	status, body := f.request(t, http.MethodGet, "/api/beszel/cameras", "admin", "")
	require.Equal(t, http.StatusOK, status)
	require.JSONEq(t, `{"enabled":false,"cameras":[]}`, body)
	status, _ = f.request(t, http.MethodPost, "/api/beszel/cameras/camera_1/ticket", "admin", `{"quality":"preview"}`)
	require.Equal(t, http.StatusNotFound, status)
}

func TestTicketRejectsRevokedAccountAndUnexpectedQuery(t *testing.T) {
	f := newFixture(t, testConfig())
	key := f.ticket(t, "viewer", "preview")
	viewer := f.users["viewer"]
	viewer.RefreshTokenKey()
	require.NoError(t, f.app.Save(viewer))
	req, err := http.NewRequest(http.MethodGet, f.url+"/api/beszel/cameras/camera_1/stream?t="+key, nil)
	require.NoError(t, err)
	req.Header.Set("Origin", f.url)
	response, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusUnauthorized, response.StatusCode)
	_ = response.Body.Close()
	for _, query := range []string{"t=" + strings.Repeat("a", 64) + "&url=rtsp://source", "t=1&t=2", "src=camera_1"} {
		status, _ := f.request(t, http.MethodGet, "/api/beszel/cameras/camera_1/stream?"+query, "", "")
		require.Equal(t, http.StatusBadRequest, status)
	}
}

func TestSameOriginAndProxyBasePath(t *testing.T) {
	f := newFixture(t, nil)
	f.app.Settings().Meta.AppURL = "https://dashboard.example.test/tnylab/"
	for _, test := range []struct {
		origin, host string
		allowed      bool
	}{
		{"http://localhost:8090", "localhost:8090", true},
		{"https://dashboard.example.test", "localhost:8090", true},
		{"http://dashboard.example.test", "dashboard.example.test", false},
		{"https://attacker.example.test", "localhost:8090", false},
		{"http://localhost:8091", "localhost:8090", false},
		{"null", "localhost:8090", false},
		{"", "localhost:8090", false},
		{"https://dashboard.example.test/path", "localhost:8090", false},
	} {
		req := httptest.NewRequest(http.MethodGet, "http://"+test.host+"/api/beszel/cameras/camera_1/stream", nil)
		req.Header.Set("Origin", test.origin)
		req.Header.Set("X-Forwarded-Host", "attacker.example.test")
		require.Equal(t, test.allowed, f.s.sameOrigin(req), test.origin)
	}
}

func TestDisconnectWhileCameraStartingReleasesUpstream(t *testing.T) {
	helloReceived := make(chan struct{})
	upstreamClosed := make(chan struct{})
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		defer close(upstreamClosed)
		_, _, _ = conn.ReadMessage()
		close(helloReceived)
		// Simulate a DVR which never supplies a ready/MIME response. Pausing
		// must close this socket, not wait for the fifteen-second setup timeout.
		_, _, _ = conn.ReadMessage()
	}))
	defer upstream.Close()
	config := testConfig()
	config.Go2RTCURL = upstream.URL
	f := newFixture(t, config)
	client := f.connect(t, f.ticket(t, "viewer", "preview"))
	select {
	case <-helloReceived:
	case <-time.After(2 * time.Second):
		t.Fatal("upstream never received the MSE hello")
	}
	require.NoError(t, client.Close())
	select {
	case <-upstreamClosed:
	case <-time.After(2 * time.Second):
		t.Fatal("upstream connection remained open after viewer paused during startup")
	}
	require.Eventually(t, func() bool {
		f.s.mu.Lock()
		defer f.s.mu.Unlock()
		return len(f.s.active) == 0
	}, time.Second, 5*time.Millisecond)
}

func TestMSEProxyRestrictsCommandsAndCleansUp(t *testing.T) {
	upstreamClosed := make(chan struct{})
	upstreamRequest := make(chan string, 1)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstreamRequest <- r.URL.String()
		user, password, ok := r.BasicAuth()
		if !ok || user != "relay-user" || password != "relay-password" {
			t.Error("missing companion service authentication")
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.Close()
		defer close(upstreamClosed)
		var hello mseMessage
		if err := conn.ReadJSON(&hello); err != nil {
			t.Error(err)
			return
		}
		if hello.Type != "mse" || !validCodecs(hello.Value) {
			t.Errorf("invalid handshake: %#v", hello)
			return
		}
		_ = conn.WriteJSON(mseMessage{Type: "mse", Value: `video/mp4; codecs="avc1.64001F"`})
		_ = conn.WriteMessage(websocket.BinaryMessage, []byte("fMP4 fixture"))
		kind, _, err := conn.ReadMessage()
		if err == nil {
			t.Errorf("unexpected upstream message kind %d", kind)
		}
	}))
	defer upstream.Close()
	config := testConfig()
	config.Go2RTCURL = upstream.URL
	f := newFixture(t, config)
	key := f.ticket(t, "viewer", "main")
	client := f.connect(t, key)
	var mime mseMessage
	require.NoError(t, client.ReadJSON(&mime))
	require.Equal(t, "mse", mime.Type)
	kind, data, err := client.ReadMessage()
	require.NoError(t, err)
	require.Equal(t, websocket.BinaryMessage, kind)
	require.Equal(t, []byte("fMP4 fixture"), data)
	require.Equal(t, "/api/ws?src=private_main", <-upstreamRequest)
	// Sending another go2rtc command must close the relay rather than pass it on.
	require.NoError(t, client.WriteJSON(map[string]any{"type": "webrtc/offer", "value": "not allowed"}))
	_, _, err = client.ReadMessage()
	require.Error(t, err)
	select {
	case <-upstreamClosed:
	case <-time.After(2 * time.Second):
		t.Fatal("upstream remained open after client command rejection")
	}
	require.Eventually(t, func() bool {
		f.s.mu.Lock()
		defer f.s.mu.Unlock()
		return len(f.s.active) == 0
	}, time.Second, 5*time.Millisecond)
	_, response, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(f.url, "http")+"/api/beszel/cameras/camera_1/stream?t="+key, http.Header{"Origin": []string{f.url}})
	require.Error(t, err)
	require.NotNil(t, response)
	require.Equal(t, http.StatusUnauthorized, response.StatusCode)
	_ = response.Body.Close()
}

func TestUpstreamErrorsAreRedacted(t *testing.T) {
	for _, binaryFirst := range []bool{false, true} {
		t.Run(map[bool]string{false: "credential-bearing error", true: "binary before MIME"}[binaryFirst], func(t *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
				if err != nil {
					return
				}
				defer conn.Close()
				_, _, _ = conn.ReadMessage()
				if binaryFirst {
					_ = conn.WriteMessage(websocket.BinaryMessage, []byte("unnegotiated bytes"))
				} else {
					_ = conn.WriteJSON(mseMessage{Type: "error", Value: "RTSP error at rtsp://private-user:private-password@192.0.2.9/channel"})
				}
			}))
			defer upstream.Close()
			config := testConfig()
			config.Go2RTCURL = upstream.URL
			f := newFixture(t, config)
			client := f.connect(t, f.ticket(t, "admin", "preview"))
			kind, body, err := client.ReadMessage()
			require.NoError(t, err)
			require.Equal(t, websocket.TextMessage, kind)
			require.True(t, bytes.Contains(body, []byte(`"type":"error"`)))
			for _, private := range []string{"rtsp:", "private-user", "private-password", "192.0.2.9", "unnegotiated"} {
				require.NotContains(t, string(body), private)
			}
		})
	}
}

func TestActiveStreamStopsWhenAccessRevoked(t *testing.T) {
	upstreamClosed := make(chan struct{})
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		defer close(upstreamClosed)
		_, _, _ = conn.ReadMessage()
		_ = conn.WriteJSON(mseMessage{Type: "mse", Value: `video/mp4; codecs="avc1.64001F"`})
		_, _, _ = conn.ReadMessage()
	}))
	defer upstream.Close()
	config := testConfig()
	config.Go2RTCURL = upstream.URL
	f := newFixture(t, config)
	client := f.connect(t, f.ticket(t, "viewer", "preview"))
	var ready mseMessage
	require.NoError(t, client.ReadJSON(&ready))
	f.users["viewer"].RefreshTokenKey()
	require.NoError(t, f.app.Save(f.users["viewer"]))
	_, _, err := client.ReadMessage()
	require.True(t, websocket.IsCloseError(err, websocket.ClosePolicyViolation), "expected policy close, got %v", err)
	select {
	case <-upstreamClosed:
	case <-time.After(2 * time.Second):
		t.Fatal("upstream remained open after session revocation")
	}
}
