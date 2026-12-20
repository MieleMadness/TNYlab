package cameras

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

const (
	ticketLifetime     = 30 * time.Second
	maxTickets         = 128
	maxTicketsPerUser  = 16
	maxConnections     = 16
	maxConnectionsUser = 8
	streamLifetime     = 30 * time.Minute
	authCheckInterval  = 30 * time.Second
)

type ticket struct {
	userID    string
	authToken string
	cameraID  string
	stream    string
	expires   time.Time
}

type service struct {
	app      core.App
	config   *Config
	upstream *url.URL
	username string
	password string
	mu       sync.Mutex
	tickets  map[string]ticket
	active   map[string]int
	stopped  chan struct{}
	stopOnce sync.Once
	// Kept on the instance so lifecycle tests can exercise revocation without
	// waiting for the production poll interval.
	authInterval time.Duration
}

type publicCamera struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Location      string `json:"location"`
	HasMainStream bool   `json:"hasMainStream"`
}

type catalogResponse struct {
	Enabled bool           `json:"enabled"`
	Cameras []publicCamera `json:"cameras"`
}

// RegisterRoutes mounts the catalog and streaming endpoints. Registration does
// not contact go2rtc or open any DVR streams. Invalid opt-in config fails closed.
func RegisterRoutes(app core.App, se *core.ServeEvent) error {
	config, err := loadConfig()
	if err != nil {
		return err
	}
	s, err := newService(app, config, os.Getenv("TNYLAB_GO2RTC_USERNAME"), os.Getenv("TNYLAB_GO2RTC_PASSWORD"))
	if err != nil {
		return err
	}
	s.registerRoutes(se)
	return nil
}

func (s *service) registerRoutes(se *core.ServeEvent) {
	group := se.Router.Group("/api/beszel/cameras")
	group.GET("", s.catalog).Bind(apis.RequireAuth())
	group.POST("/{id}/ticket", s.issueTicket).Bind(apis.RequireAuth())
	// Browser WebSockets cannot carry the normal Authorization header. This
	// endpoint requires a one-use ticket minted by the authenticated POST above.
	group.GET("/{id}/stream", s.stream)
	s.app.OnTerminate().BindFunc(func(e *core.TerminateEvent) error {
		s.stopOnce.Do(func() { close(s.stopped) })
		return e.Next()
	})
}

func newService(app core.App, config *Config, username, password string) (*service, error) {
	s := &service{
		app: app, config: config, username: username, password: password,
		tickets: make(map[string]ticket), active: make(map[string]int), stopped: make(chan struct{}),
		authInterval: authCheckInterval,
	}
	if config == nil {
		return s, nil
	}
	if err := config.validate(); err != nil {
		return nil, err
	}
	if (username == "") != (password == "") {
		return nil, errors.New("both TNYLAB_GO2RTC_USERNAME and TNYLAB_GO2RTC_PASSWORD must be set together")
	}
	s.upstream, _ = url.Parse(config.Go2RTCURL)
	if username == "" {
		host := s.upstream.Hostname()
		addr, err := netip.ParseAddr(host)
		if !strings.EqualFold(host, "localhost") && (err != nil || !addr.IsLoopback()) {
			return nil, errors.New("go2rtc connections outside loopback require TNYLAB_GO2RTC_USERNAME and TNYLAB_GO2RTC_PASSWORD")
		}
	}
	return s, nil
}

func (s *service) findCamera(id string) *Camera {
	if s.config == nil {
		return nil
	}
	for i := range s.config.Cameras {
		if s.config.Cameras[i].ID == id {
			return &s.config.Cameras[i]
		}
	}
	return nil
}

func mayView(user *core.Record, camera *Camera) bool {
	if user == nil || camera == nil || user.Collection().Name != "users" {
		return false
	}
	return user.GetString("role") == "admin" || slices.Contains(camera.Viewers, user.Id)
}

func privateResponse(e *core.RequestEvent) {
	e.Response.Header().Set("Cache-Control", "no-store")
	e.Response.Header().Set("Referrer-Policy", "no-referrer")
}

func (s *service) catalog(e *core.RequestEvent) error {
	privateResponse(e)
	response := catalogResponse{Enabled: s.config != nil, Cameras: []publicCamera{}}
	if s.config != nil {
		for _, camera := range s.config.Cameras {
			if mayView(e.Auth, &camera) {
				response.Cameras = append(response.Cameras, publicCamera{
					ID: camera.ID, Name: camera.Name, Location: camera.Location, HasMainStream: camera.MainStream != "",
				})
			}
		}
	}
	return e.JSON(http.StatusOK, response)
}

func (s *service) issueTicket(e *core.RequestEvent) error {
	privateResponse(e)
	camera := s.findCamera(e.Request.PathValue("id"))
	if !mayView(e.Auth, camera) {
		return e.NotFoundError("Camera not found or not shared with this account.", nil)
	}
	// Revalidate the actual bearer, not only e.Auth, which can also be supplied
	// by trusted-header or automatic-login middleware. The retained token lets
	// an active stream stop after logout-token revocation, deletion, or expiry.
	token := strings.TrimPrefix(e.Request.Header.Get("Authorization"), "Bearer ")
	user, err := s.app.FindAuthRecordByToken(token, core.TokenTypeAuth)
	if err != nil || user.Id != e.Auth.Id || !mayView(user, camera) {
		return e.UnauthorizedError("A valid TNYlab login is required to view cameras.", nil)
	}
	var body struct {
		Quality string `json:"quality"`
	}
	if err := readJSON(e.Request.Body, 1024, &body); err != nil {
		return e.BadRequestError("Choose preview or main quality.", nil)
	}
	alias := camera.Stream
	switch body.Quality {
	case "preview":
	case "main":
		if camera.MainStream == "" {
			return e.BadRequestError("This camera does not have a main stream configured.", nil)
		}
		alias = camera.MainStream
	default:
		return e.BadRequestError("Choose preview or main quality.", nil)
	}
	value, err := s.addTicket(ticket{
		userID: user.Id, authToken: token, cameraID: camera.ID, stream: alias,
		expires: time.Now().Add(ticketLifetime),
	})
	if err != nil {
		return e.JSON(http.StatusTooManyRequests, map[string]any{"status": http.StatusTooManyRequests, "message": "Too many pending camera connections. Try again shortly."})
	}
	return e.JSON(http.StatusOK, map[string]any{"ticket": value, "expiresIn": int(ticketLifetime.Seconds())})
}

func (s *service) addTicket(value ticket) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	userTickets := 0
	for key, existing := range s.tickets {
		if !time.Now().Before(existing.expires) {
			delete(s.tickets, key)
		} else if existing.userID == value.userID {
			userTickets++
		}
	}
	if len(s.tickets) >= maxTickets || userTickets >= maxTicketsPerUser {
		return "", errors.New("ticket limit reached")
	}
	var bytes [32]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return "", errors.New("cannot create camera ticket")
	}
	key := hex.EncodeToString(bytes[:])
	s.tickets[key] = value
	return key, nil
}

func (s *service) takeTicket(key, cameraID string) (ticket, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	value, ok := s.tickets[key]
	delete(s.tickets, key)
	return value, ok && value.cameraID == cameraID && time.Now().Before(value.expires)
}

func (s *service) reserveConnection(userID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	total := 0
	for _, count := range s.active {
		total += count
	}
	if total >= maxConnections || s.active[userID] >= maxConnectionsUser {
		return false
	}
	s.active[userID]++
	return true
}

func (s *service) releaseConnection(userID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active[userID] <= 1 {
		delete(s.active, userID)
	} else {
		s.active[userID]--
	}
}

func (s *service) currentAccess(value ticket) bool {
	user, err := s.app.FindAuthRecordByToken(value.authToken, core.TokenTypeAuth)
	return err == nil && user.Id == value.userID && mayView(user, s.findCamera(value.cameraID))
}

func (s *service) sameOrigin(r *http.Request) bool {
	origin, err := url.Parse(r.Header.Get("Origin"))
	if err != nil || origin == nil || (origin.Scheme != "http" && origin.Scheme != "https") ||
		origin.Host == "" || origin.User != nil || origin.RawQuery != "" || origin.Fragment != "" || origin.Path != "" {
		return false
	}
	// APP_URL is a trusted server setting. Use it for proxies which replace
	// Host, never arbitrary forwarded headers supplied by the caller.
	if s.app != nil {
		appURL, err := url.Parse(s.app.Settings().Meta.AppURL)
		if err == nil && strings.EqualFold(origin.Host, appURL.Host) {
			return origin.Scheme == appURL.Scheme
		}
	}
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return strings.EqualFold(origin.Host, r.Host) && origin.Scheme == scheme
}
