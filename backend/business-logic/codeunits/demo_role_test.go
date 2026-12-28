package codeunits

import (
	"database/sql"
	"errors"
	"testing"

	fcodeunits "github.com/hansjlachmann/goeasyerp/backend/foundation/codeunits"
	"github.com/hansjlachmann/goeasyerp/backend/foundation/database"
	apperrors "github.com/hansjlachmann/goeasyerp/backend/foundation/errors"
	"github.com/hansjlachmann/goeasyerp/backend/foundation/session"
	ftables "github.com/hansjlachmann/goeasyerp/backend/foundation/tables"
	"github.com/hansjlachmann/goeasyerp/backend/foundation/types"
	gtables "github.com/hansjlachmann/goeasyerp/backend/generated/tables"
)

// Routine 913 gives the demo role every company table that is not protected, Read on the shared
// tables users need, nothing on the protected tables, and Execute on the reports and routines
// except those it leaves out; a second run changes nothing, and rows added by hand go
func TestDemoRole(t *testing.T) {
	db, err := sql.Open("sqlite3", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	dbType := database.DBTypeSQLite
	for _, table := range []interface {
		CreateTableWithDBType(database.Executor, string, database.DBType) error
	}{&gtables.UserRole{}, &gtables.Permission{}, &gtables.UserMember{}} {
		err = table.CreateTableWithDBType(db, "", dbType)
		if err != nil {
			t.Fatal(err)
		}
	}
	_, err = db.Exec(`INSERT INTO "User_Member" (user_id, role_id, company) VALUES ('ADMIN', 'SUPER', '')`)
	if err != nil {
		t.Fatal(err)
	}

	// not SUPER in all companies: refused
	fcodeunits.SetCurrentContext("CLERK", "CLERK", "", "en-US")
	fcodeunits.SetCurrentAccess(&session.Session{UserID: "CLERK", HasRoles: true})
	defer fcodeunits.ClearCurrentContext()
	cu := NewDemoRole(db, "", dbType)
	_, err = cu.Run(nil)
	var appErr *apperrors.AppError
	if !errors.As(err, &appErr) || appErr.Code != apperrors.ErrRolesSuperOnly {
		t.Fatalf("a user who is not SUPER: got %v", err)
	}

	fcodeunits.SetCurrentContext("ADMIN", "ADMIN", "", "en-US")
	fcodeunits.SetCurrentAccess(&session.Session{UserID: "ADMIN", HasRoles: true, IsSuper: true})
	for _, parameter := range []string{"SUPER", "super", "DEMO SALES"} {
		_, err = demoRoleCode(parameter)
		if !errors.As(err, &appErr) || appErr.Code != apperrors.ErrDemoRoleParameter {
			t.Fatalf("parameter %q: got %v", parameter, err)
		}
	}

	_, err = cu.Run(nil)
	if err != nil {
		t.Fatal(err)
	}
	src := ftables.DBSource(db, "", dbType)
	userRole := gtables.NewUserRole(src)
	if !userRole.Get("DEMO") {
		t.Fatal("role DEMO not made")
	}
	permissions := map[string]gtables.Permission{}
	permission := gtables.NewPermission(src)
	permission.SetRange("role_id", types.NewCode("DEMO"))
	for found := permission.FindSet(); found; found = permission.Next() {
		permissions[permission.Table_name.String()] = *permission
	}
	if len(permissions) != len(demoRolePermissions()) {
		t.Fatalf("%d permissions written, %d decided", len(permissions), len(demoRolePermissions()))
	}
	type want struct{ read, insert, modify, delete, execute, present bool }
	checks := map[string]want{
		"CUSTOMER":           {read: true, insert: true, modify: true, delete: true, present: true},
		"GEN_JOURNAL_LINE":   {read: true, insert: true, modify: true, delete: true, present: true},
		"LANGUAGE":           {read: true, present: true},
		"JOB_QUEUE_ENTRY":    {read: true, present: true},
		"USER":               {},
		"PERMISSION":         {},
		"COMPANY":            {},
		"JOB_QUEUE":          {},
		"SMTP_SETUP":         {},
		"USER_PREFERENCES":   {},
		"CODE_COVERAGE_LINE": {},
		"CODEUNIT 231":       {execute: true, present: true},
		"CODEUNIT 901":       {},
		"CODEUNIT 910":       {},
		"CODEUNIT 913":       {},
	}
	for key, w := range checks {
		p, found := permissions[key]
		if found != w.present {
			t.Errorf("%s: present %v, want %v", key, found, w.present)
			continue
		}
		if found && (p.Can_read != w.read || p.Can_insert != w.insert || p.Can_modify != w.modify ||
			p.Can_delete != w.delete || p.Can_execute != w.execute) {
			t.Errorf("%s: got R%v I%v M%v D%v X%v", key, p.Can_read, p.Can_insert, p.Can_modify, p.Can_delete, p.Can_execute)
		}
	}
	reportsGranted := 0
	for key := range permissions {
		if len(key) > 7 && key[:7] == "REPORT " {
			reportsGranted++
		}
	}
	if reportsGranted == 0 {
		t.Error("no report may be run")
	}
	for id := range demoRoleDeniedRoutines {
		_, found := permissions[session.ObjectKey(session.ObjectCodeunit, id)]
		if found {
			t.Errorf("routine %d may be run", id)
		}
	}

	// a row added by hand and a row changed by hand: the next run puts the role back
	extra := gtables.NewPermission(src)
	extra.Role_id = types.NewCode("DEMO")
	extra.Table_name = types.NewCode("USER")
	extra.Can_read = true
	err = extra.InsertOrError(false)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`UPDATE "Permission" SET can_delete = 0 WHERE role_id = 'DEMO' AND table_name = 'CUSTOMER'`)
	if err != nil {
		t.Fatal(err)
	}
	wanted := demoRolePermissions()
	changes, err := cu.(*DemoRole).writeRole("DEMO", "", wanted)
	if err != nil {
		t.Fatal(err)
	}
	if changes != (demoRoleChanges{changed: 1, removed: 1}) {
		t.Fatalf("second run: %+v", changes)
	}
	changes, err = cu.(*DemoRole).writeRole("DEMO", "", wanted)
	if err != nil {
		t.Fatal(err)
	}
	if changes != (demoRoleChanges{}) {
		t.Fatalf("third run changed %+v", changes)
	}
}
