package cameras

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func testConfig() *Config {
	return &Config{Cameras: []Camera{{ID: "camera_1", Name: "Camera 1", Stream: "private_preview", MainStream: "private_main"}}}
}

func TestConfigurationFailsClosed(t *testing.T) {
	for _, test := range []struct {
		name string
		edit func(*Config)
	}{
		{"credentials in URL", func(c *Config) { c.Go2RTCURL = "http://admin:secret@localhost:1984" }},
		{"source query", func(c *Config) { c.Go2RTCURL = "http://localhost:1984?url=rtsp://source" }},
		{"API path", func(c *Config) { c.Go2RTCURL = "http://localhost:1984/api/streams" }},
		{"unsupported protocol", func(c *Config) { c.Go2RTCURL = "file:///tmp/source" }},
		{"missing host", func(c *Config) { c.Go2RTCURL = "http:" }},
		{"duplicate ID", func(c *Config) { c.Cameras = append(c.Cameras, c.Cameras[0]) }},
		{"invalid ID", func(c *Config) { c.Cameras[0].ID = "../secret" }},
		{"stream URL", func(c *Config) { c.Cameras[0].Stream = "rtsp://source" }},
		{"main stream query", func(c *Config) { c.Cameras[0].MainStream = "camera&url=rtsp://source" }},
		{"empty name", func(c *Config) { c.Cameras[0].Name = " " }},
		{"control character", func(c *Config) { c.Cameras[0].Location = "Room\nTwo" }},
		{"wildcard share", func(c *Config) { c.Cameras[0].Viewers = []string{"*"} }},
		{"too many cameras", func(c *Config) { c.Cameras = make([]Camera, maxCameras+1) }},
	} {
		t.Run(test.name, func(t *testing.T) {
			c := testConfig()
			test.edit(c)
			require.Error(t, c.validate())
		})
	}
	c := testConfig()
	require.NoError(t, c.validate())
	require.Equal(t, "http://127.0.0.1:1984", c.Go2RTCURL)
	_, err := newService(nil, c, "admin", "")
	require.Error(t, err)
	c.Go2RTCURL = "http://go2rtc:1984"
	_, err = newService(nil, c, "", "")
	require.Error(t, err, "non-loopback upstream must authenticate")
	_, err = newService(nil, c, "admin", "test-password")
	require.NoError(t, err)
}

func TestLoadConfigDisabledAndStrictJSON(t *testing.T) {
	t.Setenv("TNYLAB_CAMERAS_CONFIG", "")
	config, err := loadConfig()
	require.NoError(t, err)
	require.Nil(t, config)
	path := filepath.Join(t.TempDir(), "cameras.json")
	t.Setenv("TNYLAB_CAMERAS_CONFIG", path)
	for _, contents := range []string{`{"cameras":[],"password":"secret"}`, `{"cameras":[]} {}`, `null`, strings.Repeat(" ", 128*1024) + `{}`} {
		require.NoError(t, os.WriteFile(path, []byte(contents), 0600))
		_, err := loadConfig()
		require.Error(t, err, "invalid config: %.50s", contents)
	}
	require.NoError(t, os.WriteFile(path, []byte(`{"cameras":[]}`), 0600))
	config, err = loadConfig()
	require.NoError(t, err)
	require.NotNil(t, config)
}

func TestTicketsSingleUseExpiryScopeAndLimits(t *testing.T) {
	s, err := newService(nil, testConfig(), "", "")
	require.NoError(t, err)
	value := ticket{userID: "user1", cameraID: "camera_1", expires: time.Now().Add(time.Minute)}
	key, err := s.addTicket(value)
	require.NoError(t, err)
	require.Len(t, key, 64)
	actual, ok := s.takeTicket(key, "camera_1")
	require.True(t, ok)
	require.Equal(t, value, actual)
	_, ok = s.takeTicket(key, "camera_1")
	require.False(t, ok, "ticket must not be replayable")
	key, err = s.addTicket(value)
	require.NoError(t, err)
	_, ok = s.takeTicket(key, "another_camera")
	require.False(t, ok)
	_, ok = s.takeTicket(key, "camera_1")
	require.False(t, ok, "attempted scope mismatch consumes the ticket")
	value.expires = time.Now().Add(-time.Second)
	key, err = s.addTicket(value)
	require.NoError(t, err)
	_, ok = s.takeTicket(key, "camera_1")
	require.False(t, ok)
	value.expires = time.Now().Add(time.Minute)
	for range maxTicketsPerUser {
		_, err := s.addTicket(value)
		require.NoError(t, err)
	}
	_, err = s.addTicket(value)
	require.Error(t, err)
	for range maxConnectionsUser {
		require.True(t, s.reserveConnection("user1"))
	}
	require.False(t, s.reserveConnection("user1"))
	for range maxConnectionsUser {
		require.True(t, s.reserveConnection("user2"))
	}
	require.False(t, s.reserveConnection("user3"), "global connection limit")
	s.releaseConnection("user1")
	require.True(t, s.reserveConnection("user3"))
}

func TestH264NegotiationValidation(t *testing.T) {
	require.True(t, validCodecs("avc1.640029,avc1.42E01E"))
	require.True(t, validMIME(`video/mp4; codecs="avc1.64001F"`))
	for _, value := range []string{"", "avc1.1", "avc1.640029,opus", "hvc1.1.6.L153.B0", "avc1.640029\n", strings.Repeat("avc1.640029,", 50)} {
		require.False(t, validCodecs(value), value)
	}
	for _, value := range []string{`text/html`, `video/mp4; codecs="avc1.64001F,mp4a.40.2"`, `video/mp4; codecs="avc1.64001F"; url="secret"`} {
		require.False(t, validMIME(value), value)
	}
}
