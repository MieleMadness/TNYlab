// Package cameras provides an opt-in, authenticated, video-only go2rtc relay.
// Camera source URLs and go2rtc administrative APIs are never exposed to clients.
package cameras

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"regexp"
	"strings"
	"unicode"
)

const maxCameras = 32

var identifierPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)
var userIDPattern = regexp.MustCompile(`^[a-zA-Z0-9]{1,64}$`)

// Config is read once at startup from TNYLAB_CAMERAS_CONFIG. An unset path
// disables the module without opening an upstream connection.
type Config struct {
	Go2RTCURL string   `json:"go2rtc_url"`
	Cameras   []Camera `json:"cameras"`
}

// Camera holds server-only stream aliases and an explicit sharing allowlist.
// Admin users may view all cameras. An empty Viewers list grants no other user.
type Camera struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Location   string   `json:"location,omitempty"`
	Stream     string   `json:"stream"`
	MainStream string   `json:"main_stream,omitempty"`
	Viewers    []string `json:"viewers,omitempty"`
}

func loadConfig() (*Config, error) {
	filename := os.Getenv("TNYLAB_CAMERAS_CONFIG")
	if filename == "" {
		return nil, nil
	}
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("cannot read camera configuration: %w", err)
	}
	defer file.Close()
	var config Config
	if err := readJSON(file, 128*1024, &config); err != nil {
		return nil, errors.New("camera configuration must be a valid JSON object with only documented fields")
	}
	if err := config.validate(); err != nil {
		return nil, err
	}
	return &config, nil
}

func readJSON(reader io.Reader, limit int64, value any) error {
	raw, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if err != nil || int64(len(raw)) > limit {
		return errors.New("JSON body is too large or unreadable")
	}
	if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return errors.New("JSON object is required")
	}
	return decodeJSON(bytes.NewReader(raw), value)
}

func (c *Config) validate() error {
	if c.Go2RTCURL == "" {
		c.Go2RTCURL = "http://127.0.0.1:1984"
	}
	upstream, err := url.Parse(c.Go2RTCURL)
	if err != nil || upstream == nil || (upstream.Scheme != "http" && upstream.Scheme != "https") ||
		upstream.Hostname() == "" || upstream.User != nil || upstream.RawQuery != "" ||
		upstream.Fragment != "" || (upstream.Path != "" && upstream.Path != "/") || upstream.Opaque != "" {
		return errors.New("go2rtc_url must be an HTTP(S) origin without credentials, a path, query, or fragment")
	}
	if len(c.Cameras) > maxCameras {
		return fmt.Errorf("camera configuration supports at most %d cameras", maxCameras)
	}
	seen := make(map[string]bool, len(c.Cameras))
	for i := range c.Cameras {
		camera := &c.Cameras[i]
		if !identifierPattern.MatchString(camera.ID) || seen[camera.ID] {
			return fmt.Errorf("camera %d has an invalid or duplicate id", i+1)
		}
		seen[camera.ID] = true
		if !displayText(camera.Name, 80, true) || !displayText(camera.Location, 120, false) {
			return fmt.Errorf("camera %d needs a short name and optional location without control characters", i+1)
		}
		if !identifierPattern.MatchString(camera.Stream) ||
			(camera.MainStream != "" && !identifierPattern.MatchString(camera.MainStream)) {
			return fmt.Errorf("camera %d stream fields must be configured go2rtc aliases, not URLs", i+1)
		}
		if len(camera.Viewers) > 100 {
			return fmt.Errorf("camera %d has too many viewers", i+1)
		}
		for _, viewer := range camera.Viewers {
			if !userIDPattern.MatchString(viewer) {
				return fmt.Errorf("camera %d viewers must contain user record IDs, without wildcards", i+1)
			}
		}
	}
	return nil
}

func displayText(value string, max int, required bool) bool {
	if len([]rune(value)) > max || (required && strings.TrimSpace(value) == "") {
		return false
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

// decodeJSON rejects unknown fields and trailing JSON objects. The caller
// supplies a bounded reader so neither configuration nor handshakes grow freely.
func decodeJSON(reader io.Reader, value any) error {
	decoder := json.NewDecoder(reader)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		return err
	}
	var extra any
	if decoder.Decode(&extra) != io.EOF {
		return errors.New("unexpected trailing JSON data")
	}
	return nil
}
