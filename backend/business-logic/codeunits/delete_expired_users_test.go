package codeunits

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	fcodeunits "github.com/hansjlachmann/goeasyerp/backend/foundation/codeunits"
	"github.com/hansjlachmann/goeasyerp/backend/foundation/database"
	apperrors "github.com/hansjlachmann/goeasyerp/backend/foundation/errors"
	"github.com/hansjlachmann/goeasyerp/backend/foundation/session"
	ftables "github.com/hansjlachmann/goeasyerp/backend/foundation/tables"
	"github.com/hansjlachmann/goeasyerp/backend/foundation/types"
	gtables "github.com/hansjlachmann/goeasyerp/backend/generated/tables"
)

// Routine 914 deletes the users whose Expires At has come, with their roles; users without an
// expiry and those expiring later stay
func TestDeleteExpiredUsers(t *testing.T) {
	db, err := sql.Open("sqlite3", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	dbType := database.DBTypeSQLite
	for _, table := range []interface {
		CreateTableWithDBType(database.Executor, string, database.DBType) error
	}{&gtables.User{}, &gtables.UserMember{}, &gtables.APIToken{}, &gtables.AIAgent{},
		&gtables.UserPreferences{}, &gtables.UserPersonalization{}, &gtables.UserTheme{}} {
		err = table.CreateTableWithDBType(db, "", dbType)
		if err != nil {
			t.Fatal(err)
		}
	}
	src := ftables.DBSource(db, "", dbType)
	now := time.Now()
	users := map[string]time.Time{"ADMIN": {}, "DEMO": {}, "DEMO1": now.Add(-time.Minute), "DEMO2": now.Add(time.Hour)}
	for id, expires := range users {
		user := gtables.NewUser(src)
		user.User_id = types.NewCode(id)
		user.Active = true
		if !expires.IsZero() {
			user.Expires_at = types.NewDateTimeFromTime(expires)
		}
		err = user.InsertOrError(false)
		if err != nil {
			t.Fatal(err)
		}
		member := gtables.NewUserMember(src)
		member.User_id = types.NewCode(id)
		member.Role_id = types.NewCode("VISITOR")
		if id == "ADMIN" {
			member.Role_id = types.NewCode("SUPER")
		}
		err = member.InsertOrError(false)
		if err != nil {
			t.Fatal(err)
		}
	}
	defer fcodeunits.ClearCurrentContext()

	fcodeunits.SetCurrentContext("DEMO", "DEMO", "", "en-US")
	fcodeunits.SetCurrentAccess(&session.Session{UserID: "DEMO", HasRoles: true})
	cu := NewDeleteExpiredUsers(db, "", dbType)
	_, err = cu.Run(nil)
	var appErr *apperrors.AppError
	if !errors.As(err, &appErr) || appErr.Code != apperrors.ErrRolesSuperOnly {
		t.Fatalf("a user who is not SUPER: got %v", err)
	}

	fcodeunits.SetCurrentContext("ADMIN", "ADMIN", "", "en-US")
	fcodeunits.SetCurrentAccess(&session.Session{UserID: "ADMIN", HasRoles: true, IsSuper: true})
	_, err = cu.Run(nil)
	if err != nil {
		t.Fatal(err)
	}
	for id := range users {
		user := gtables.NewUser(src)
		found := user.Get(types.NewCode(id))
		if found == (id == "DEMO1") {
			t.Errorf("%s: stored %v", id, found)
		}
	}
	member := gtables.NewUserMember(src)
	member.SetRange("user_id", types.NewCode("DEMO1"))
	if member.FindFirst() {
		t.Error("DEMO1's role was kept")
	}
}
