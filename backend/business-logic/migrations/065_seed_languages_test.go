package migrations

import (
	"database/sql"
	"testing"

	_ "github.com/mattn/go-sqlite3"

	"github.com/hansjlachmann/goeasyerp/backend/foundation/database"
	"github.com/hansjlachmann/goeasyerp/backend/foundation/i18n"
	fmigrations "github.com/hansjlachmann/goeasyerp/backend/foundation/migrations"
)

// Every application language gets a Language record; one entered before keeps its own name
func TestSeedLanguages(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec(`CREATE TABLE "Language" (code VARCHAR(10) PRIMARY KEY, name VARCHAR(50) NOT NULL DEFAULT '', translation_key VARCHAR(5) NOT NULL DEFAULT '')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO "Language" (code, name, translation_key) VALUES ('NB-NO', 'Norwegian', 'nb-NO')`); err != nil {
		t.Fatal(err)
	}
	for run := 0; run < 2; run++ {
		tx, err := db.Begin()
		if err != nil {
			t.Fatal(err)
		}
		ctx := &fmigrations.Context{DB: db, DBType: database.DBTypeSQLite}
		ctx.SetTx(tx)
		if err := (&Migration065SeedLanguages{}).Up(ctx); err != nil {
			t.Fatal(err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}
	want := map[string][2]string{
		"EN-US": {"English (US)", "en-US"},
		"DA-DK": {"Dansk", "da-DK"},
		"NB-NO": {"Norwegian", "nb-NO"},
		"DE-DE": {"Deutsch", "de-DE"},
		"SV-SE": {"Svenska", "sv-SE"},
	}
	if len(i18n.Languages()) != len(want) {
		t.Fatalf("%d application languages, the test knows %d", len(i18n.Languages()), len(want))
	}
	rows, err := db.Query(`SELECT code, name, translation_key FROM "Language"`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	got := map[string][2]string{}
	for rows.Next() {
		var code, name, key string
		if err := rows.Scan(&code, &name, &key); err != nil {
			t.Fatal(err)
		}
		got[code] = [2]string{name, key}
	}
	if len(got) != len(want) {
		t.Errorf("%d records, want %d: %v", len(got), len(want), got)
	}
	for code, w := range want {
		if got[code] != w {
			t.Errorf("%s: %v, want %v", code, got[code], w)
		}
	}
}
