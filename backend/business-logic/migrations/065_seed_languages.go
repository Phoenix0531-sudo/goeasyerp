package migrations

import (
	"fmt"
	"strings"

	"github.com/hansjlachmann/goeasyerp/backend/foundation/database"
	"github.com/hansjlachmann/goeasyerp/backend/foundation/i18n"
	fmigrations "github.com/hansjlachmann/goeasyerp/backend/foundation/migrations"
)

func init() {
	Register(&Migration065SeedLanguages{})
}

// Migration065SeedLanguages fills table 8 Language (global) with the application's languages,
// so a user's, customer's or vendor's Language Code can be chosen from it: code EN-US … (a
// Code field, upper case), the language's own name, translation key en-US …. A language that
// is already there keeps its record.
type Migration065SeedLanguages struct{}

func (m *Migration065SeedLanguages) Version() int {
	return 65
}

func (m *Migration065SeedLanguages) Name() string {
	return "seed_languages"
}

func (m *Migration065SeedLanguages) Description() string {
	return "Language records for the application's languages"
}

func (m *Migration065SeedLanguages) Up(ctx *fmigrations.Context) error {
	return seedLanguages(ctx, i18n.Languages())
}

// seedLanguages inserts a Language record for each language that has none
func seedLanguages(ctx *fmigrations.Context, languages []i18n.Language) error {
	// migrations run before the table sync
	err := ctx.ExecuteSQL(`CREATE TABLE IF NOT EXISTS "Language" (
		code VARCHAR(10) NOT NULL DEFAULT '',
		name VARCHAR(50) NOT NULL DEFAULT '',
		translation_key VARCHAR(5) NOT NULL DEFAULT '',
		PRIMARY KEY (code)
	)`)
	if err != nil {
		return fmt.Errorf("failed to ensure Language table: %w", err)
	}
	err = ctx.AddColumnIfNotExists("Language", "translation_key", "VARCHAR(5) NOT NULL DEFAULT ''")
	if err != nil {
		return err
	}
	query := `INSERT OR IGNORE INTO "Language" (code, name, translation_key) VALUES (?, ?, ?)`
	if ctx.DBType == database.DBTypePostgres {
		query = `INSERT INTO "Language" (code, name, translation_key) VALUES ($1, $2, $3) ON CONFLICT (code) DO NOTHING`
	}
	for _, language := range languages {
		err = ctx.ExecuteSQL(query, strings.ToUpper(language.Code), language.Name, language.Code)
		if err != nil {
			return fmt.Errorf("failed to insert language %s: %w", language.Code, err)
		}
	}
	return nil
}
