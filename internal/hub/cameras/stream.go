package cameras

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"mime"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/gorilla/websocket"
)

const maxMediaMessage = 8 * 1024 * 1024

var h264CodecPattern = regexp.MustCompile(`^avc1\.[0-9a-fA-F]{6}$`)

type mseMessage struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

// upstreamStreamURL never copies a request path or query. go2rtc's API accepts
// source-patching parameters on its shared WebSocket endpoint, so the only
// upstream parameter is the server-configured, validated stream alias.
func (s *service) upstreamStreamURL(alias string) string {
	upstream := *s.upstream
	if upstream.Scheme == "https" {
		upstream.Scheme = "wss"
	} else {
		upstream.Scheme = "ws"
	}
	upstream.Path = "/api/ws"
	upstream.RawPath = ""
	upstream.RawQuery = url.Values{"src": []string{alias}}.Encode()
	return upstream.String()
}

func validCodecs(value string) bool {
	if len(value) == 0 || len(value) > 256 {
		return false
	}
	codecs := strings.Split(value, ",")
	if len(codecs) > 12 {
		return false
	}
	for _, codec := range codecs {
		if !h264CodecPattern.MatchString(codec) {
			return false
		}
	}
	return true
}

func validMIME(value string) bool {
	if len(value) > 512 {
		return false
	}
	mediaType, params, err := mime.ParseMediaType(value)
	return err == nil && mediaType == "video/mp4" && len(params) == 1 && validCodecs(params["codecs"])
}

func (s *service) stream(e *core.RequestEvent) error {
	privateResponse(e)
	query, err := url.ParseQuery(e.Request.URL.RawQuery)
	// Do not leave even a short-lived bearer ticket in application access logs.
	// Reverse proxies should also redact the query on this route.
	e.Request.URL.RawQuery = ""
	e.Request.RequestURI = e.Request.URL.RequestURI()
	if err != nil || len(query) != 1 || len(query["t"]) != 1 || len(query.Get("t")) != 64 {
		return e.BadRequestError("A single camera ticket is required.", nil)
	}
	if !s.sameOrigin(e.Request) {
		return e.ForbiddenError("Camera connections must originate from this TNYlab dashboard.", nil)
	}
	value, ok := s.takeTicket(query.Get("t"), e.Request.PathValue("id"))
	if !ok || !s.currentAccess(value) {
		return e.UnauthorizedError("Camera ticket expired or access was revoked. Reconnect from the dashboard.", nil)
	}
	if !s.reserveConnection(value.userID) {
		return e.JSON(http.StatusTooManyRequests, map[string]any{"status": http.StatusTooManyRequests, "message": "Camera viewing limit reached. Close an unused camera view and retry."})
	}
	defer s.releaseConnection(value.userID)
	upgrader := websocket.Upgrader{
		CheckOrigin:       s.sameOrigin,
		HandshakeTimeout:  8 * time.Second,
		ReadBufferSize:    1024,
		WriteBufferSize:   32 * 1024,
		EnableCompression: false,
	}
	client, err := upgrader.Upgrade(e.Response, e.Request, nil)
	if err != nil {
		return nil // Upgrade has already written the HTTP error response.
	}
	defer client.Close()
	client.SetReadLimit(1024)
	_ = client.SetReadDeadline(time.Now().Add(8 * time.Second))
	messageType, raw, err := client.ReadMessage()
	var hello mseMessage
	if err != nil || messageType != websocket.TextMessage ||
		decodeJSON(bytes.NewReader(raw), &hello) != nil || hello.Type != "mse" || !validCodecs(hello.Value) {
		closeWithReason(client, websocket.ClosePolicyViolation, "A video-only H.264 MSE handshake is required.")
		return nil
	}
	// A hijacked WebSocket does not automatically cancel Request.Context when
	// its peer closes. Start reading close/control frames before contacting the
	// DVR so pausing during a slow connection attempt immediately frees it.
	ctx, cancel := context.WithCancel(e.Request.Context())
	defer cancel()
	go func() {
		select {
		case <-s.stopped:
			cancel()
		case <-ctx.Done():
		}
	}()
	clientDone := make(chan struct{})
	_ = client.SetReadDeadline(time.Now().Add(60 * time.Second))
	client.SetPongHandler(func(string) error {
		return client.SetReadDeadline(time.Now().Add(60 * time.Second))
	})
	go func() {
		defer close(clientDone)
		defer cancel()
		// Gorilla handles ping/pong frames internally. Any application message
		// after the single hello is outside this read-only protocol.
		_, _, _ = client.ReadMessage()
	}()
	defer func() {
		_ = client.Close()
		<-clientDone
	}()
	upstreamHeaders := http.Header{}
	if s.username != "" {
		credentials := base64.StdEncoding.EncodeToString([]byte(s.username + ":" + s.password))
		upstreamHeaders.Set("Authorization", "Basic "+credentials)
	}
	// Do not inherit proxy settings or caller headers. The administrator selects
	// the companion service; HTTPS retains the normal certificate verification.
	dialer := websocket.Dialer{
		NetDialContext:    (&net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		HandshakeTimeout:  8 * time.Second,
		ReadBufferSize:    32 * 1024,
		WriteBufferSize:   1024,
		EnableCompression: false,
	}
	upstream, response, err := dialer.DialContext(ctx, s.upstreamStreamURL(value.stream), upstreamHeaders)
	if err != nil {
		if response != nil && response.Body != nil {
			_ = response.Body.Close()
		}
		writeStreamError(client, "The camera streaming service is unavailable. Check its connection and configuration.")
		return nil
	}
	defer upstream.Close()
	stopCancellation := context.AfterFunc(ctx, func() { _ = upstream.Close() })
	defer stopCancellation()
	upstream.SetReadLimit(maxMediaMessage)
	_ = upstream.SetWriteDeadline(time.Now().Add(5 * time.Second))
	if err := upstream.WriteJSON(hello); err != nil {
		writeStreamError(client, "The streaming service could not start this camera.")
		return nil
	}
	_ = upstream.SetReadDeadline(time.Now().Add(15 * time.Second))
	messageType, raw, err = upstream.ReadMessage()
	var ready mseMessage
	if err != nil || messageType != websocket.TextMessage || len(raw) > 1024 ||
		decodeJSON(bytes.NewReader(raw), &ready) != nil || ready.Type != "mse" || !validMIME(ready.Value) {
		// A go2rtc error may contain the DVR URL, username, password, or upstream
		// implementation details. Never copy that payload to the browser or logs.
		writeStreamError(client, "No compatible H.264 video stream was received. Check the camera source and video codec.")
		return nil
	}
	if !s.currentAccess(value) {
		closeWithReason(client, websocket.ClosePolicyViolation, "Camera access expired or was revoked.")
		return nil
	}
	_ = client.SetWriteDeadline(time.Now().Add(5 * time.Second))
	if err := client.WriteJSON(ready); err != nil {
		return nil
	}
	s.relay(ctx, clientDone, client, upstream, value)
	return nil
}

func writeStreamError(client *websocket.Conn, message string) {
	_ = client.SetWriteDeadline(time.Now().Add(3 * time.Second))
	_ = client.WriteJSON(mseMessage{Type: "error", Value: message})
	closeWithReason(client, websocket.CloseTryAgainLater, "Camera stream unavailable.")
}

func closeWithReason(conn *websocket.Conn, code int, reason string) {
	_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(code, reason), time.Now().Add(time.Second))
}

// relay copies only negotiated fMP4 binary frames. The browser cannot send
// go2rtc administrative commands, camera talkback, a new source, or a second
// negotiation. Bounded reads/writes prevent stalled clients retaining buffers.
func (s *service) relay(ctx context.Context, clientDone <-chan struct{}, client, upstream *websocket.Conn, value ticket) {
	finished := make(chan error, 1)
	var workers sync.WaitGroup
	workers.Add(1)
	defer func() {
		_ = client.Close()
		_ = upstream.Close()
		workers.Wait()
	}()
	go func() {
		defer workers.Done()
		for {
			_ = upstream.SetReadDeadline(time.Now().Add(30 * time.Second))
			kind, payload, err := upstream.ReadMessage()
			if err != nil {
				finished <- errors.New("camera feed disconnected")
				return
			}
			if kind != websocket.BinaryMessage || len(payload) == 0 {
				finished <- errors.New("unexpected camera payload")
				return
			}
			_ = client.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if err := client.WriteMessage(websocket.BinaryMessage, payload); err != nil {
				finished <- err
				return
			}
		}
	}()
	ping := time.NewTicker(20 * time.Second)
	defer ping.Stop()
	auth := time.NewTicker(s.authInterval)
	defer auth.Stop()
	lifetime := time.NewTimer(streamLifetime)
	defer lifetime.Stop()
	for {
		select {
		case <-finished:
			closeWithReason(client, websocket.CloseTryAgainLater, "Camera stream ended. Reconnect to retry.")
			return
		case <-ctx.Done():
			return
		case <-clientDone:
			return
		case <-s.stopped:
			closeWithReason(client, websocket.CloseGoingAway, "TNYlab is stopping.")
			return
		case <-lifetime.C:
			closeWithReason(client, websocket.CloseGoingAway, "Reconnect to refresh camera access.")
			return
		case <-auth.C:
			if !s.currentAccess(value) {
				closeWithReason(client, websocket.ClosePolicyViolation, "Camera access expired or was revoked.")
				return
			}
		case <-ping.C:
			if err := client.WriteControl(websocket.PingMessage, nil, time.Now().Add(5*time.Second)); err != nil {
				return
			}
		}
	}
}
