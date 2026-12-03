package database_test

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/txlog/server/database"
	"github.com/txlog/server/internal/testdb"
)

// TestMigrate_RerunsFailedMigration covers a migration that failed and left
// the database dirty: PostgreSQL rolled the file back, so the next Migrate has
// to run it again instead of marking it applied. It works on a scratch
// database, since it undoes a migration that other packages' tests rely on.
func TestMigrate_RerunsFailedMigration(t *testing.T) {
	admin := testdb.Open(t)
	defer admin.Close()
	const name = "txlog_test_migrate"
	if _, err := admin.Exec(`DROP DATABASE IF EXISTS ` + name); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(`CREATE DATABASE ` + name); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := admin.Exec(`DROP DATABASE IF EXISTS ` + name + ` WITH (FORCE)`); err != nil {
			t.Error(err)
		}
	}()

	db, err := sql.Open("postgres", strings.Replace(testdb.ConnString, "dbname=txlog_test", "dbname="+name, 1))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if err := database.Migrate(db); err != nil {
		t.Fatal(err)
	}
	want := schema(t, db)

	// Undo the latest migration and record it as failed, as golang-migrate
	// does when a migration file errors.
	var version int
	if err := db.QueryRow(`SELECT version FROM schema_migrations`).Scan(&version); err != nil {
		t.Fatal(err)
	}
	down, err := filepath.Glob(filepath.Join("migrations", fmt.Sprintf("%d_*.down.sql", version)))
	if err != nil || len(down) != 1 {
		t.Fatalf("down migration for %d: %v %v", version, down, err)
	}
	sqlText, err := os.ReadFile(down[0])
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(string(sqlText)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE schema_migrations SET dirty = TRUE`); err != nil {
		t.Fatal(err)
	}

	if err := database.Migrate(db); err != nil {
		t.Fatal(err)
	}
	if got := schema(t, db); got != want {
		t.Errorf("schema after retrying the failed migration differs:\ngot  %s\nwant %s", got, want)
	}
}

// schema lists the tables, views and columns of the public schema.
func schema(t *testing.T, db *sql.DB) string {
	t.Helper()
	var s string
	err := db.QueryRow(`
		SELECT string_agg(c.relname || '.' || COALESCE(a.attname, ''), ',' ORDER BY c.relname, a.attname)
		FROM pg_class c
		JOIN pg_namespace n ON n.oid = c.relnamespace AND n.nspname = 'public'
		LEFT JOIN pg_attribute a ON a.attrelid = c.oid AND a.attnum > 0 AND NOT a.attisdropped
		WHERE c.relkind IN ('r', 'v', 'm')`).Scan(&s)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
