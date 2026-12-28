package tables

import (
	"crypto/rand"
	"database/sql"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/hansjlachmann/goeasyerp/backend/foundation/database"
	apperrors "github.com/hansjlachmann/goeasyerp/backend/foundation/errors"
	"github.com/hansjlachmann/goeasyerp/backend/foundation/session"
	ftables "github.com/hansjlachmann/goeasyerp/backend/foundation/tables"
	"github.com/hansjlachmann/goeasyerp/backend/foundation/types"
	gtables "github.com/hansjlachmann/goeasyerp/backend/generated/tables"
	"github.com/hansjlachmann/goeasyerp/internal/trusted"
)

// Temporary demo users: on a demo installation (DEMO_SIGNUP) a visitor makes a user of their own
// — the template user's ID with the next number (DEMO1, DEMO2 …), a random password, the
// template user's roles in the same companies — that expires after a while (Expires At) and is
// then deleted by routine 914 Delete Expired Users. The data a visitor entered stays until the
// demo is reset.

// DemoUser is a demo user just made: its password is shown to the visitor once, never stored
type DemoUser struct {
	UserID    string
	Password  string
	ExpiresAt time.Time
}

// demoUserSequence numbers the demo users on PostgreSQL: a number is never handed out twice,
// also after its user was deleted
const demoUserSequence = "Demo_User_No"

// demoPasswordLength and demoPasswordCharacters: the random password (no characters that look
// alike: 0/O, 1/l/I)
const demoPasswordLength = 16
const demoPasswordCharacters = "abcdefghijkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"

// demoUserMaxTries: numbers skipped because a user with that ID exists already (made by hand)
const demoUserMaxTries = 100

// CreateDemoUser makes a demo user from the template user, valid for validFor. The template must
// exist, have roles and never be SUPER: a visitor gets exactly its rights.
func CreateDemoUser(db *sql.DB, dbType database.DBType, templateID string, validFor time.Duration) (DemoUser, error) {
	var demoUser DemoUser
	templateID = strings.ToUpper(strings.TrimSpace(templateID))
	if templateID == "" {
		return demoUser, apperrors.DemoSignupUnavailable("no template user")
	}
	tx, err := ftables.BeginTransaction(db)
	if err != nil {
		return demoUser, err
	}
	src := ftables.DBSource(tx, "", dbType) // users and their roles are shared by all companies

	template := gtables.NewUser(src)
	if !template.Get(types.NewCode(templateID)) {
		_ = ftables.Rollback(tx)
		return demoUser, apperrors.DemoSignupUnavailable("template user " + templateID + " not found")
	}
	var templateMembers []gtables.UserMember
	userMember := gtables.NewUserMember(src)
	userMember.SetRange("user_id", template.User_id)
	for found := userMember.FindSet(); found; found = userMember.Next() {
		if strings.EqualFold(userMember.Role_id.String(), session.SuperRole) {
			_ = ftables.Rollback(tx)
			return demoUser, apperrors.DemoSignupUnavailable("template user " + templateID + " has the role SUPER")
		}
		templateMembers = append(templateMembers, *userMember)
	}
	if len(templateMembers) == 0 {
		_ = ftables.Rollback(tx)
		return demoUser, apperrors.DemoSignupUnavailable("template user " + templateID + " has no roles")
	}

	// one demo user at a time gets its number (on PostgreSQL across servers)
	user := gtables.NewUser(src)
	user.LockTable()
	userID, err := nextDemoUserID(tx, dbType, src, templateID)
	if err != nil {
		_ = ftables.Rollback(tx)
		return demoUser, err
	}
	password, err := demoPassword()
	if err != nil {
		_ = ftables.Rollback(tx)
		return demoUser, err
	}
	now := time.Now()
	expiresAt := now.Add(validFor).Truncate(time.Second)

	user.Init()
	user.User_id = types.NewCode(userID)
	user.User_name = types.NewText(userID)
	user.Language = template.Language
	user.Menu = template.Menu
	user.Kind = gtables.User_Kind.Person
	user.Active = true
	user.Created_at = types.NewDateTimeFromTime(now)
	user.Last_login = types.NewDateTimeFromTime(now) // as a new user elsewhere: no NULL
	user.Expires_at = types.NewDateTimeFromTime(expiresAt)
	err = SetPassword(user, password)
	if err != nil {
		_ = ftables.Rollback(tx)
		return demoUser, err
	}
	// the server's own write: nobody is logged in, DEMO_SIGNUP gave the right
	err = trusted.Run(func() error { return user.InsertOrError(true) })
	if err != nil {
		_ = ftables.Rollback(tx)
		return demoUser, err
	}
	for _, templateMember := range templateMembers {
		member := gtables.NewUserMember(src)
		member.User_id = user.User_id
		member.Role_id = templateMember.Role_id
		member.Company = templateMember.Company
		err = trusted.Run(func() error { return member.InsertOrError(true) })
		if err != nil {
			_ = ftables.Rollback(tx)
			return demoUser, err
		}
	}
	err = ftables.Commit(tx)
	if err != nil {
		return demoUser, err
	}
	demoUser = DemoUser{UserID: userID, Password: password, ExpiresAt: expiresAt}
	return demoUser, nil
}

// nextDemoUserID is the template's ID with the next number not taken: from a sequence on
// PostgreSQL (never handed out twice), else one more than the highest demo user's
func nextDemoUserID(tx *sql.Tx, dbType database.DBType, src ftables.Source, prefix string) (string, error) {
	number := 0
	if dbType == database.DBTypePostgres {
		_, err := tx.Exec(`CREATE SEQUENCE IF NOT EXISTS "` + demoUserSequence + `"`)
		if err != nil {
			return "", err
		}
	} else {
		number = highestDemoUserNo(src, prefix)
	}
	for range demoUserMaxTries {
		if dbType == database.DBTypePostgres {
			err := tx.QueryRow(`SELECT nextval('"` + demoUserSequence + `"')`).Scan(&number)
			if err != nil {
				return "", err
			}
		} else {
			number++
		}
		userID := prefix + strconv.Itoa(number)
		existing := gtables.NewUser(src)
		if !existing.Get(types.NewCode(userID)) {
			return userID, nil
		}
	}
	return "", apperrors.DemoSignupUnavailable("no free user ID after " + strconv.Itoa(demoUserMaxTries) + " tries")
}

// highestDemoUserNo is the highest number of a user whose ID is prefix followed by digits
func highestDemoUserNo(src ftables.Source, prefix string) int {
	highest := 0
	user := gtables.NewUser(src)
	user.SetFilter("user_id", prefix+"*")
	for found := user.FindSet(); found; found = user.Next() {
		digits := strings.TrimPrefix(user.User_id.String(), prefix)
		number, err := strconv.Atoi(digits)
		if err == nil && number > highest {
			highest = number
		}
	}
	return highest
}

// demoPassword is a random password the password rules accept
func demoPassword() (string, error) {
	var password strings.Builder
	limit := big.NewInt(int64(len(demoPasswordCharacters)))
	for range demoPasswordLength {
		index, err := rand.Int(rand.Reader, limit)
		if err != nil {
			return "", err
		}
		password.WriteByte(demoPasswordCharacters[index.Int64()])
	}
	return password.String(), nil
}
