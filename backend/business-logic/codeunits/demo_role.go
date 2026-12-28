package codeunits

import (
	"sort"
	"strconv"
	"strings"

	"github.com/hansjlachmann/goeasyerp/backend/business-logic/reports"
	"github.com/hansjlachmann/goeasyerp/backend/business-logic/tables"
	fcodeunits "github.com/hansjlachmann/goeasyerp/backend/foundation/codeunits"
	"github.com/hansjlachmann/goeasyerp/backend/foundation/database"
	apperrors "github.com/hansjlachmann/goeasyerp/backend/foundation/errors"
	"github.com/hansjlachmann/goeasyerp/backend/foundation/i18n"
	"github.com/hansjlachmann/goeasyerp/backend/foundation/session"
	ftables "github.com/hansjlachmann/goeasyerp/backend/foundation/tables"
	"github.com/hansjlachmann/goeasyerp/backend/foundation/types"
	gtables "github.com/hansjlachmann/goeasyerp/backend/generated/tables"
)

// DemoRole - Routine 913: Create Demo Role. Writes the permissions of a role for the visitors of
// a demo installation, so they can try every function without being SUPER: Read, Insert, Modify
// and Delete on every company table that is not protected, Read on the shared tables every user
// needs, nothing on the protected tables (users, roles, permissions, companies, tokens, apps,
// Job Queue, SMTP, AI, change log, security events), and Execute on every report and routine
// except those that are heavy, delete entries for good or concern administration.
//
// It is not in the main menu: a user who is SUPER in all companies adds a Job Queue entry for it
// when needed (Parameter: the role's code, blank = DEMO) and runs it; after an upgrade it is run
// again and picks up the new tables and objects. The role is the routine's: its permissions are
// made to match what the routine decides — rows added, changed and removed — so changes made to
// the role by hand do not survive the next run.
const DemoRoleID = 913
const DemoRoleName = "demo-role"

// demoRoleDefault is the role written when the parameter is blank
const demoRoleDefault = "DEMO"

// demoRoleReadOnlyTables: tables the role reads but never writes — the shared tables every user
// needs (languages, menus, objects and their captions, themes, printer selections) and the logs
// of company tables. The per-user shared tables (preferences, personalization, a user's themes)
// are written through their own endpoints and need no permission.
var demoRoleReadOnlyTables = map[int]bool{
	gtables.LanguageTableID:          true,
	gtables.PrinterSelectionTableID:  true,
	gtables.ObjectTranslationTableID: true,
	gtables.MenuTableID:              true,
	gtables.ThemeTableID:             true,
	gtables.ThemeAssetTableID:        true,
	gtables.ObjectTableID:            true,
	gtables.JobQueueEntryTableID:     true,
	gtables.RefusedPostingTableID:    true,
}

// demoRoleDeniedRoutines: routines a visitor never runs — demo data, the checks that read every
// entry, the outside report runner, e-mail, security, API tokens, AI agents and this routine
var demoRoleDeniedRoutines = map[int]bool{
	JobQueueSendTestMailID: true,
	DemoDataCreateID:       true,
	SIFTVerifyID:           true,
	NavReportRunnerID:      true,
	GLBalanceCheckID:       true,
	SecurityEventAlertsID:  true,
	APITokensID:            true,
	AIAgentRunID:           true,
	AIAgentRunCleanupID:    true,
	DemoRoleID:             true,
	DeleteExpiredUsersID:   true,
}

func init() {
	Register(DemoRoleID, DemoRoleName, NewDemoRole)
}

type DemoRole struct {
	db      database.Executor
	company string
	dbType  database.DBType
}

// NewDemoRole creates a new instance of the routine
func NewDemoRole(db database.Executor, company string, dbType database.DBType) fcodeunits.Codeunit {
	return &DemoRole{db: db, company: company, dbType: dbType}
}

func (c *DemoRole) ID() int             { return DemoRoleID }
func (c *DemoRole) Name() string        { return DemoRoleName }
func (c *DemoRole) SourceTable() string { return gtables.JobQueueTableName }
func (c *DemoRole) UsesProgress() bool  { return false }

// demoPermission is one permission row the role gets
type demoPermission struct {
	key        string // Permission's Object Name: the table's registry name, or "REPORT 93" / "CODEUNIT 6"
	objectType gtables.PermissionObject_type
	objectID   int
	read       bool
	insert     bool
	modify     bool
	delete     bool
	execute    bool
}

// demoRoleChanges counts what a run changed
type demoRoleChanges struct {
	added, changed, removed int
}

// Run writes the role named by the Job Queue entry's parameter (blank: DEMO)
func (c *DemoRole) Run(record interface{}) (fcodeunits.Result, error) {
	ts := i18n.GetInstance()
	lang := fcodeunits.CurrentLanguage()
	start := types.Now()
	jobQueue, fromJobQueue := record.(*gtables.JobQueue)
	parameter := ""
	if fromJobQueue {
		parameter = jobQueue.Parameter.String()
	}
	roleCode, err := demoRoleCode(parameter)
	if err != nil {
		return fcodeunits.Result{}, err
	}
	if !tables.SuperInAllCompanies(ftables.DBSource(c.db, "", c.dbType)) {
		return fcodeunits.Result{}, apperrors.RolesSuperOnly()
	}

	wanted := demoRolePermissions()
	changes, err := c.writeRole(roleCode, ts.Message("DEMO_ROLE_DESCRIPTION", lang), wanted)
	if err != nil {
		return fcodeunits.Result{}, err
	}

	if fromJobQueue {
		err = CreateJobQueueEntry(c.db, c.company, c.dbType, jobQueue, gtables.JobQueueEntry_Status.Success, "", start)
		if err != nil {
			return fcodeunits.Result{}, err
		}
	}
	return fcodeunits.Message(ts.MessageWithParams("DEMO_ROLE_DONE", lang, roleCode, strconv.Itoa(len(wanted)),
		strconv.Itoa(changes.added), strconv.Itoa(changes.changed), strconv.Itoa(changes.removed))), nil
}

// demoRoleCode reads the role's code from the parameter: blank is DEMO, SUPER is refused
func demoRoleCode(parameter string) (string, error) {
	roleCode := strings.ToUpper(strings.TrimSpace(parameter))
	if roleCode == "" {
		roleCode = demoRoleDefault
	}
	if roleCode == "SUPER" || strings.ContainsAny(roleCode, " ;,=") {
		return "", apperrors.DemoRoleParameter(parameter)
	}
	return roleCode, nil
}

// demoRolePermissions decides the role's permissions from the registered tables, reports and
// routines, sorted by key
func demoRolePermissions() []demoPermission {
	var wanted []demoPermission
	protected := gtables.ProtectedTables()
	for _, name := range gtables.ListTableNames() {
		tableID, ok := gtables.TableIDByName(name)
		if !ok {
			continue
		}
		_, isProtected := protected[tableID]
		if isProtected {
			continue
		}
		registryName, ok := gtables.RegistryNameByID(tableID)
		if !ok || registryName != name {
			continue // a table listed under a second name
		}
		permission := demoPermission{key: strings.ToUpper(registryName), objectType: gtables.Permission_Object_type.TableData,
			objectID: tableID, read: true}
		if demoRoleReadOnlyTables[tableID] {
			wanted = append(wanted, permission)
			continue
		}
		if demoRoleSharedTable(tableID) {
			continue // a shared table not on the read list: per-user or development data
		}
		permission.insert = true
		permission.modify = true
		permission.delete = true
		wanted = append(wanted, permission)
	}
	for id := range reports.List() {
		if reports.DeletesEntries(id) {
			continue
		}
		wanted = append(wanted, demoPermission{key: session.ObjectKey(session.ObjectReport, id),
			objectType: gtables.Permission_Object_type.Report, objectID: id, execute: true})
	}
	for id := range List() {
		if demoRoleDeniedRoutines[id] {
			continue
		}
		wanted = append(wanted, demoPermission{key: session.ObjectKey(session.ObjectCodeunit, id),
			objectType: gtables.Permission_Object_type.Codeunit, objectID: id, execute: true})
	}
	sort.Slice(wanted, func(i, j int) bool { return wanted[i].key < wanted[j].key })
	return wanted
}

// demoRoleSharedTable reports whether a table is shared by all companies (no company prefix)
func demoRoleSharedTable(tableID int) bool {
	rec, ok := gtables.NewRecordByID(tableID)
	if !ok {
		return false
	}
	shared, ok := rec.(interface{ IsGlobal() bool })
	if !ok {
		return false
	}
	return shared.IsGlobal()
}

// writeRole makes the role and its permissions match wanted, in one transaction
func (c *DemoRole) writeRole(roleCode, description string, wanted []demoPermission) (demoRoleChanges, error) {
	var changes demoRoleChanges
	tx, err := ftables.BeginTransaction(c.db)
	if err != nil {
		return changes, err
	}
	src := ftables.DBSource(tx, "", c.dbType) // roles and permissions are shared by all companies

	userRole := gtables.NewUserRole(src)
	if !userRole.Get(roleCode) {
		userRole.Init()
		userRole.Code = types.NewCode(roleCode)
		userRole.Description = types.NewText(description)
		err = userRole.InsertOrError(true)
		if err != nil {
			_ = ftables.Rollback(tx)
			return changes, err
		}
	}

	existing := map[string]gtables.Permission{}
	permission := gtables.NewPermission(src)
	permission.SetRange("role_id", types.NewCode(roleCode))
	for found := permission.FindSet(); found; found = permission.Next() {
		existing[strings.ToUpper(permission.Table_name.String())] = *permission
	}

	for _, want := range wanted {
		permission = gtables.NewPermission(src)
		old, found := existing[want.key]
		delete(existing, want.key)
		if found {
			if demoPermissionSame(&old, want) {
				continue
			}
			err = permission.GetOrError(map[string]interface{}{"role_id": roleCode, "table_name": old.Table_name.String()})
			if err == nil {
				demoPermissionSet(permission, want)
				err = permission.ModifyOrError(true)
			}
			changes.changed++
		} else {
			permission.Init()
			permission.Role_id = types.NewCode(roleCode)
			permission.Table_name = types.NewCode(want.key)
			demoPermissionSet(permission, want)
			err = permission.InsertOrError(true)
			changes.added++
		}
		if err != nil {
			_ = ftables.Rollback(tx)
			return changes, err
		}
	}

	// what the role still holds was not decided by this run: a removed object, or a row added by hand
	for _, old := range existing {
		permission = gtables.NewPermission(src)
		err = permission.GetOrError(map[string]interface{}{"role_id": roleCode, "table_name": old.Table_name.String()})
		if err == nil {
			err = permission.DeleteOrError(true)
		}
		if err != nil {
			_ = ftables.Rollback(tx)
			return changes, err
		}
		changes.removed++
	}

	err = ftables.Commit(tx)
	if err != nil {
		return changes, err
	}
	return changes, nil
}

// demoPermissionSame reports whether a stored row already gives what is wanted
func demoPermissionSame(rec *gtables.Permission, want demoPermission) bool {
	return rec.Object_type == want.objectType && rec.Object_id == want.objectID &&
		rec.Can_read == want.read && rec.Can_insert == want.insert && rec.Can_modify == want.modify &&
		rec.Can_delete == want.delete && rec.Can_execute == want.execute
}

// demoPermissionSet puts what is wanted into a row
func demoPermissionSet(rec *gtables.Permission, want demoPermission) {
	rec.Object_type = want.objectType
	rec.Object_id = want.objectID
	rec.Can_read = want.read
	rec.Can_insert = want.insert
	rec.Can_modify = want.modify
	rec.Can_delete = want.delete
	rec.Can_execute = want.execute
}
