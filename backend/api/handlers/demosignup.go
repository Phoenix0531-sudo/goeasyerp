package handlers

import (
	"database/sql"
	"errors"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/hansjlachmann/goeasyerp/backend/api/middleware"
	apitypes "github.com/hansjlachmann/goeasyerp/backend/api/types"
	"github.com/hansjlachmann/goeasyerp/backend/business-logic/tables"
	"github.com/hansjlachmann/goeasyerp/backend/foundation/database"
	apperrors "github.com/hansjlachmann/goeasyerp/backend/foundation/errors"
	"github.com/hansjlachmann/goeasyerp/backend/foundation/securitylog"
)

// Demo sign-up: POST /api/demo/users makes a temporary user for a visitor of a demo installation
// (tables.CreateDemoUser) and answers its user ID, password and expiry once. Off unless the
// installation sets DEMO_SIGNUP=true — never on a production server. No login: the route is
// registered before the login, the global limit and the cross-site check, so it keeps its own
// rules here: only the demo itself and the web sites in DEMO_SIGNUP_ORIGINS may call it (CORS
// without cookies), a few users per client address an hour, and a limit for all addresses.
//
// Settings (environment): DEMO_SIGNUP (true: on), DEMO_SIGNUP_TEMPLATE_USER (the user whose roles
// the visitors get, default DEMO; never SUPER), DEMO_SIGNUP_ORIGINS (web sites that show the
// button, e.g. https://example.com), DEMO_SIGNUP_PER_ADDRESS (users an address makes an hour,
// default 3), DEMO_SIGNUP_PER_HOUR (users made an hour in all, default 100).

// demoUserValidFor: how long a demo user works
const demoUserValidFor = 24 * time.Hour

// demoSignupWindow: the period the limits count in
const demoSignupWindow = time.Hour

// demoSignupMaxAddresses: addresses the limit remembers; when full, new addresses wait
const demoSignupMaxAddresses = 10000

// DemoSignupConfig is the demo sign-up's setting, read from the environment
type DemoSignupConfig struct {
	Enabled      bool
	TemplateUser string
	Origins      map[string]bool // lower case, without a trailing slash
	PerAddress   int
	PerHour      int
}

// DemoSignupConfigFromEnv reads the setting
func DemoSignupConfigFromEnv() DemoSignupConfig {
	config := DemoSignupConfig{
		Enabled:      strings.EqualFold(strings.TrimSpace(os.Getenv("DEMO_SIGNUP")), "true"),
		TemplateUser: strings.TrimSpace(os.Getenv("DEMO_SIGNUP_TEMPLATE_USER")),
		Origins:      map[string]bool{},
		PerAddress:   envInt("DEMO_SIGNUP_PER_ADDRESS", 3),
		PerHour:      envInt("DEMO_SIGNUP_PER_HOUR", 100),
	}
	if config.TemplateUser == "" {
		config.TemplateUser = "DEMO"
	}
	for _, origin := range strings.Split(os.Getenv("DEMO_SIGNUP_ORIGINS"), ",") {
		origin = strings.ToLower(strings.TrimRight(strings.TrimSpace(origin), "/"))
		if origin != "" && origin != "*" {
			config.Origins[origin] = true
		}
	}
	return config
}

// envInt reads a whole number above 0 from the environment, else the default
func envInt(name string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(name))
	number := 0
	for _, r := range value {
		if r < '0' || r > '9' || number > 1_000_000 {
			return fallback
		}
		number = number*10 + int(r-'0')
	}
	if number <= 0 {
		return fallback
	}
	return number
}

// DemoSignupHandler makes demo users
type DemoSignupHandler struct {
	db     *sql.DB
	dbType database.DBType
	config DemoSignupConfig
	now    func() time.Time

	mu        sync.Mutex
	addresses map[string][]time.Time // users made per client address in the window
	all       []time.Time            // users made in the window
}

// NewDemoSignupHandler creates the handler
func NewDemoSignupHandler(db *sql.DB, dbType database.DBType, config DemoSignupConfig) *DemoSignupHandler {
	return &DemoSignupHandler{db: db, dbType: dbType, config: config, now: time.Now, addresses: map[string][]time.Time{}}
}

// allowedOrigin: the request comes from the demo itself (no Origin, or the same host) or from a
// web site of DEMO_SIGNUP_ORIGINS; the second answer is the origin to name in the CORS answer
func (h *DemoSignupHandler) allowedOrigin(c *fiber.Ctx) (bool, string) {
	origin := strings.ToLower(strings.TrimRight(c.Get(fiber.HeaderOrigin), "/"))
	if origin == "" {
		return true, ""
	}
	if h.config.Origins[origin] {
		return true, origin
	}
	site := strings.ToLower(c.Get("Sec-Fetch-Site"))
	if site == "same-origin" {
		return true, ""
	}
	return false, ""
}

// Preflight answers a browser's OPTIONS for an allowed web site (a plain POST needs none)
func (h *DemoSignupHandler) Preflight(c *fiber.Ctx) error {
	allowed, origin := h.allowedOrigin(c)
	if !h.config.Enabled || !allowed || origin == "" {
		return c.SendStatus(fiber.StatusNoContent)
	}
	h.corsHeaders(c, origin)
	c.Set(fiber.HeaderAccessControlAllowMethods, "POST")
	c.Set(fiber.HeaderAccessControlMaxAge, "600")
	return c.SendStatus(fiber.StatusNoContent)
}

// corsHeaders let the web site read the answer (no cookies: the request carries none)
func (h *DemoSignupHandler) corsHeaders(c *fiber.Ctx, origin string) {
	if origin == "" {
		return
	}
	c.Set(fiber.HeaderAccessControlAllowOrigin, origin)
	c.Set(fiber.HeaderVary, fiber.HeaderOrigin)
	c.Set("Cross-Origin-Resource-Policy", "cross-origin")
}

// CreateDemoUser makes a demo user and answers its user ID, password and expiry
func (h *DemoSignupHandler) CreateDemoUser(c *fiber.Ctx) error {
	const language = "en-US" // the web site's language; the user chooses theirs after logging in
	if !h.config.Enabled {
		return c.Status(fiber.StatusNotFound).JSON(apitypes.NewErrorResponse(apperrors.DemoSignupOff().Message(language)))
	}
	allowed, origin := h.allowedOrigin(c)
	if !allowed {
		middleware.SecurityEventRecorded(c)
		securitylog.Record(securitylog.Event{Kind: securitylog.CrossSiteRefused, Address: c.IP(),
			Details: "demo sign-up from " + c.Get(fiber.HeaderOrigin)})
		return c.Status(fiber.StatusForbidden).JSON(apitypes.NewErrorResponse(apperrors.CrossSiteRequest().Message(language)))
	}
	h.corsHeaders(c, origin)
	address := middleware.ClientKey(c)
	if !h.take(address) {
		return c.Status(fiber.StatusTooManyRequests).JSON(apitypes.NewErrorResponse(apperrors.TooManyRequests().Message(language)))
	}

	demoUser, err := tables.CreateDemoUser(h.db, h.dbType, h.config.TemplateUser, demoUserValidFor)
	if err != nil {
		h.giveBack(address)
		var appErr *apperrors.AppError
		if errors.As(err, &appErr) && appErr.Code == apperrors.ErrDemoSignupUnavailable {
			log.Printf("Demo sign-up: %s", strings.Join(appErr.Params, " "))
		} else {
			log.Printf("Demo sign-up: %v", err)
		}
		return c.Status(fiber.StatusServiceUnavailable).JSON(apitypes.NewErrorResponse(apperrors.DemoSignupUnavailable("").Message(language)))
	}
	securitylog.Record(securitylog.Event{Kind: securitylog.DemoUserCreated, UserID: demoUser.UserID, Address: c.IP(),
		Details: "expires " + demoUser.ExpiresAt.UTC().Format(time.RFC3339)})
	return c.JSON(apitypes.NewSuccessResponse(fiber.Map{
		"user_id":    demoUser.UserID,
		"password":   demoUser.Password,
		"expires_at": demoUser.ExpiresAt.UTC().Format(time.RFC3339),
	}))
}

// take counts a user made by address, false when the address or all addresses reached the limit
func (h *DemoSignupHandler) take(address string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	now := h.now()
	since := now.Add(-demoSignupWindow)
	h.all = recentTimes(h.all, since)
	if len(h.all) >= h.config.PerHour {
		return false
	}
	times := recentTimes(h.addresses[address], since)
	if len(times) >= h.config.PerAddress {
		h.addresses[address] = times
		return false
	}
	_, known := h.addresses[address]
	if !known && len(h.addresses) >= demoSignupMaxAddresses {
		for key, keyTimes := range h.addresses {
			if len(recentTimes(keyTimes, since)) == 0 {
				delete(h.addresses, key)
			}
		}
		if len(h.addresses) >= demoSignupMaxAddresses {
			return false
		}
	}
	h.addresses[address] = append(times, now)
	h.all = append(h.all, now)
	return true
}

// giveBack uncounts the last user of address (it could not be made)
func (h *DemoSignupHandler) giveBack(address string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	times := h.addresses[address]
	if len(times) > 0 {
		h.addresses[address] = times[:len(times)-1]
	}
	if len(h.all) > 0 {
		h.all = h.all[:len(h.all)-1]
	}
}

// recentTimes keeps the times after since
func recentTimes(times []time.Time, since time.Time) []time.Time {
	kept := times[:0]
	for _, t := range times {
		if t.After(since) {
			kept = append(kept, t)
		}
	}
	return kept
}
