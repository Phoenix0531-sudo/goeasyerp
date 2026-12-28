package codeunits

import (
	"strconv"
	"time"

	"github.com/hansjlachmann/goeasyerp/backend/business-logic/tables"
	fcodeunits "github.com/hansjlachmann/goeasyerp/backend/foundation/codeunits"
	"github.com/hansjlachmann/goeasyerp/backend/foundation/database"
	apperrors "github.com/hansjlachmann/goeasyerp/backend/foundation/errors"
	"github.com/hansjlachmann/goeasyerp/backend/foundation/i18n"
	ftables "github.com/hansjlachmann/goeasyerp/backend/foundation/tables"
	"github.com/hansjlachmann/goeasyerp/backend/foundation/types"
	gtables "github.com/hansjlachmann/goeasyerp/backend/generated/tables"
)

// DeleteExpiredUsers - Routine 914: Delete Expired Users. Deletes the users whose Expires At has
// come — the temporary users of a demo installation (POST /api/demo/users) — with their roles,
// API tokens, preferences and personalization (the User's OnDelete). The data they entered stays.
// An expired user can no longer log in anyway; this keeps the user list short. Run by the Job
// Queue (e.g. every hour) as a user who is SUPER in all companies.
const DeleteExpiredUsersID = 914
const DeleteExpiredUsersName = "delete-expired-users"

func init() {
	Register(DeleteExpiredUsersID, DeleteExpiredUsersName, NewDeleteExpiredUsers)
}

type DeleteExpiredUsers struct {
	db      database.Executor
	company string
	dbType  database.DBType
}

// NewDeleteExpiredUsers creates a new instance of the routine
func NewDeleteExpiredUsers(db database.Executor, company string, dbType database.DBType) fcodeunits.Codeunit {
	return &DeleteExpiredUsers{db: db, company: company, dbType: dbType}
}

func (c *DeleteExpiredUsers) ID() int             { return DeleteExpiredUsersID }
func (c *DeleteExpiredUsers) Name() string        { return DeleteExpiredUsersName }
func (c *DeleteExpiredUsers) SourceTable() string { return gtables.JobQueueTableName }
func (c *DeleteExpiredUsers) UsesProgress() bool  { return false }

// Run deletes the expired users, each in a transaction of its own
func (c *DeleteExpiredUsers) Run(record interface{}) (fcodeunits.Result, error) {
	ts := i18n.GetInstance()
	lang := fcodeunits.CurrentLanguage()
	start := types.Now()
	src := ftables.DBSource(c.db, "", c.dbType) // users are shared by all companies
	if !tables.SuperInAllCompanies(src) {
		return fcodeunits.Result{}, apperrors.RolesSuperOnly()
	}

	now := time.Now()
	var expired []string
	user := gtables.NewUser(src)
	for found := user.FindSet(); found; found = user.Next() {
		if tables.UserExpired(user, now) {
			expired = append(expired, user.User_id.String())
		}
	}
	for _, userID := range expired {
		err := c.deleteUser(userID)
		if err != nil {
			return fcodeunits.Result{}, err
		}
	}

	jobQueue, fromJobQueue := record.(*gtables.JobQueue)
	if fromJobQueue {
		err := CreateJobQueueEntry(c.db, c.company, c.dbType, jobQueue, gtables.JobQueueEntry_Status.Success, "", start)
		if err != nil {
			return fcodeunits.Result{}, err
		}
	}
	return fcodeunits.Message(ts.MessageWithParams("EXPIRED_USERS_DELETED", lang, strconv.Itoa(len(expired)))), nil
}

// deleteUser deletes one user with its triggers (roles, tokens, preferences) in one transaction
func (c *DeleteExpiredUsers) deleteUser(userID string) error {
	tx, err := ftables.BeginTransaction(c.db)
	if err != nil {
		return err
	}
	user := gtables.NewUser(ftables.DBSource(tx, "", c.dbType))
	if !user.Get(types.NewCode(userID)) {
		_ = ftables.Rollback(tx)
		return nil // deleted meanwhile
	}
	err = user.DeleteOrError(true)
	if err != nil {
		_ = ftables.Rollback(tx)
		return err
	}
	return ftables.Commit(tx)
}
