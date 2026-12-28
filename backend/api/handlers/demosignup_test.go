package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/hansjlachmann/goeasyerp/backend/business-logic/tables"
	"github.com/hansjlachmann/goeasyerp/backend/foundation/database"
	ftables "github.com/hansjlachmann/goeasyerp/backend/foundation/tables"
	"github.com/hansjlachmann/goeasyerp/backend/foundation/types"
	gtables "github.com/hansjlachmann/goeasyerp/backend/generated/tables"
)

// demoSignupDatabases: users DEMO (role VISITOR in all companies, VIEWER in alpha) and ADMIN
// (SUPER), on SQLite and, with TEST_POSTGRES_DSN, on Postgres (the sequence)
func demoSignupDatabases(t *testing.T) []renameDB {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	fillDemoSignupDB(t, db, database.DBTypeSQLite)
	out := []renameDB{{db, database.DBTypeSQLite}}
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		return out
	}
	admin, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("demosignup_test_%d", time.Now().UnixNano())
	if _, err := admin.Exec(`CREATE SCHEMA ` + schema); err != nil {
		t.Fatal(err)
	}
	sep := "?"
	if strings.Contains(dsn, "?") {
		sep = "&"
	}
	pg, err := sql.Open("postgres", dsn+sep+"search_path="+schema)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = pg.Close()
		_, _ = admin.Exec(`DROP SCHEMA ` + schema + ` CASCADE`)
		_ = admin.Close()
	})
	fillDemoSignupDB(t, pg, database.DBTypePostgres)
	return append(out, renameDB{pg, database.DBTypePostgres})
}

func fillDemoSignupDB(t *testing.T, db *sql.DB, dbType database.DBType) {
	t.Helper()
	for _, tbl := range []interface {
		CreateTableWithDBType(database.Executor, string, database.DBType) error
	}{&gtables.Company{}, &gtables.User{}, &gtables.UserMember{}, &gtables.UserRole{}} {
		if err := tbl.CreateTableWithDBType(db, "", dbType); err != nil {
			t.Fatal(err)
		}
	}
	src := ftables.DBSource(db, "", dbType)
	for _, id := range []string{"DEMO", "ADMIN"} {
		u := gtables.NewUser(src)
		u.User_id = types.NewCode(id)
		u.Active = true
		u.Language = types.NewCode("NB-NO")
		if err := tables.SetPassword(u, "long-secret-1"); err != nil {
			t.Fatal(err)
		}
		if err := u.InsertOrError(false); err != nil {
			t.Fatal(err)
		}
	}
	for _, m := range [][3]string{{"DEMO", "VISITOR", ""}, {"DEMO", "VIEWER", "alpha"}, {"ADMIN", "SUPER", ""}} {
		member := gtables.NewUserMember(src)
		member.User_id = types.NewCode(m[0])
		member.Role_id = types.NewCode(m[1])
		member.Company = types.NewText(m[2])
		if err := member.InsertOrError(false); err != nil {
			t.Fatal(err)
		}
	}
}

type demoSignupAnswer struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
	Data    struct {
		UserID    string `json:"user_id"`
		Password  string `json:"password"`
		ExpiresAt string `json:"expires_at"`
	} `json:"data"`
}

func demoSignupRequest(t *testing.T, app *fiber.App, origin, address string) (int, demoSignupAnswer, string) {
	t.Helper()
	req := httptest.NewRequest(fiber.MethodPost, "/api/demo/users", nil)
	if origin != "" {
		req.Header.Set(fiber.HeaderOrigin, origin)
		req.Header.Set("Sec-Fetch-Site", "cross-site")
	}
	req.Header.Set(fiber.HeaderXForwardedFor, address)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	var answer demoSignupAnswer
	_ = json.Unmarshal(body, &answer)
	return resp.StatusCode, answer, resp.Header.Get(fiber.HeaderAccessControlAllowOrigin)
}

func demoSignupApp(db *sql.DB, dbType database.DBType, config DemoSignupConfig) *fiber.App {
	app := fiber.New(fiber.Config{ProxyHeader: fiber.HeaderXForwardedFor})
	h := NewDemoSignupHandler(db, dbType, config)
	app.Options("/api/demo/users", h.Preflight)
	app.Post("/api/demo/users", h.CreateDemoUser)
	return app
}

// A visitor of the web site gets DEMO1, DEMO2 …: a password that logs in, an expiry a day ahead
// and the template user's roles; other web sites are refused, and an address makes only a few
func TestDemoSignup(t *testing.T) {
	for _, d := range demoSignupDatabases(t) {
		t.Run(string(d.dbType), func(t *testing.T) {
			config := DemoSignupConfig{Enabled: true, TemplateUser: "demo", PerAddress: 2, PerHour: 100,
				Origins: map[string]bool{"https://example.com": true}}
			app := demoSignupApp(d.db, d.dbType, config)

			status, answer, allowOrigin := demoSignupRequest(t, app, "https://example.com", "198.51.100.1")
			if status != fiber.StatusOK || answer.Data.UserID != "DEMO1" {
				t.Fatalf("first: %d %+v", status, answer)
			}
			if allowOrigin != "https://example.com" {
				t.Errorf("Access-Control-Allow-Origin %q", allowOrigin)
			}
			src := ftables.DBSource(d.db, "", d.dbType)
			user := gtables.NewUser(src)
			if !user.Get(types.NewCode("DEMO1")) {
				t.Fatal("DEMO1 not stored")
			}
			if !tables.UserCanWork(user) || user.Language.String() != "NB-NO" {
				t.Errorf("DEMO1: can work %v, language %s", tables.UserCanWork(user), user.Language)
			}
			left := time.Until(user.Expires_at.Time)
			if left < 23*time.Hour || left > 24*time.Hour+time.Minute {
				t.Errorf("DEMO1 expires in %v", left)
			}
			if user.Password_hash.String() == "" || strings.Contains(user.Password_hash.String(), answer.Data.Password) {
				t.Error("the password is not stored as a hash")
			}
			member := gtables.NewUserMember(src)
			member.SetRange("user_id", types.NewCode("DEMO1"))
			roles := map[string]string{}
			for found := member.FindSet(); found; found = member.Next() {
				roles[member.Role_id.String()] = member.Company.String()
			}
			if len(roles) != 2 || roles["VISITOR"] != "" || roles["VIEWER"] != "alpha" {
				t.Errorf("DEMO1's roles: %v", roles)
			}

			// the demo itself (no Origin) from the same address: DEMO2, then the address is done
			status, answer, _ = demoSignupRequest(t, app, "", "198.51.100.1")
			if status != fiber.StatusOK || answer.Data.UserID != "DEMO2" {
				t.Fatalf("second: %d %+v", status, answer)
			}
			status, _, _ = demoSignupRequest(t, app, "https://example.com", "198.51.100.1")
			if status != fiber.StatusTooManyRequests {
				t.Errorf("third from one address: %d", status)
			}
			status, answer, _ = demoSignupRequest(t, app, "https://example.com", "198.51.100.2")
			if status != fiber.StatusOK || answer.Data.UserID != "DEMO3" {
				t.Errorf("another address: %d %+v", status, answer)
			}

			// another web site
			status, _, allowOrigin = demoSignupRequest(t, app, "https://elsewhere.example", "198.51.100.3")
			if status != fiber.StatusForbidden || allowOrigin != "" {
				t.Errorf("another web site: %d, allow origin %q", status, allowOrigin)
			}

			// a template that is SUPER, or none: nobody is made
			for _, template := range []string{"ADMIN", "NOBODY"} {
				config.TemplateUser = template
				status, answer, _ = demoSignupRequest(t, demoSignupApp(d.db, d.dbType, config), "", "198.51.100.4")
				if status != fiber.StatusServiceUnavailable || answer.Data.UserID != "" {
					t.Errorf("template %s: %d %+v", template, status, answer)
				}
			}

			// off
			config.Enabled = false
			status, _, _ = demoSignupRequest(t, demoSignupApp(d.db, d.dbType, config), "", "198.51.100.5")
			if status != fiber.StatusNotFound {
				t.Errorf("off: %d", status)
			}
		})
	}
}

// The limit of all addresses holds too
func TestDemoSignupLimitForAll(t *testing.T) {
	h := NewDemoSignupHandler(nil, database.DBTypeSQLite, DemoSignupConfig{PerAddress: 5, PerHour: 2})
	now := time.Now()
	h.now = func() time.Time { return now }
	if !h.take("a") || !h.take("b") {
		t.Fatal("the first two were refused")
	}
	if h.take("c") {
		t.Error("a third in the hour was allowed")
	}
	now = now.Add(time.Hour + time.Second)
	if !h.take("c") {
		t.Error("refused after the hour")
	}
}
