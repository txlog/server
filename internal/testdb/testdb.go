// Package testdb prepares the txlog_test database. Each package with
// database-backed tests calls EnsureSchema from TestMain.
package testdb

import (
	"database/sql"
	"fmt"
	"os"
	"testing"

	_ "github.com/lib/pq"
	"github.com/txlog/server/database"
)

// ConnString is the connection the test suite expects. See tests/README.md for
// how to provide it.
const ConnString = "host=localhost port=5432 user=postgres password=postgres dbname=txlog_test sslmode=disable"

// RequireDBEnv names the variable that turns an unreachable database from a
// reason to skip into a failure. make test and CI set it, so a database that
// failed to start is reported instead of skipping most of the suite.
const RequireDBEnv = "TXLOG_TEST_REQUIRE_DB"

// EnsureSchema applies every migration to the test database.
//
// It reports no error when PostgreSQL is unreachable, unless RequireDBEnv is
// set: the tests themselves skip in that case, and failing here would turn a
// missing local database into a suite-wide failure. It always reports an error
// when the database is reachable but the migrations do not apply.
func EnsureSchema() error {
	required := os.Getenv(RequireDBEnv) != ""

	db, err := sql.Open("postgres", ConnString)
	if err != nil {
		if required {
			return fmt.Errorf("%s is set but the connection could not be opened: %w", RequireDBEnv, err)
		}
		return nil
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		if required {
			return fmt.Errorf("%s is set but PostgreSQL is unreachable: %w", RequireDBEnv, err)
		}
		return nil
	}

	return database.Migrate(db)
}

// Open connects to the test database and skips the test when PostgreSQL is
// unreachable.
func Open(t testing.TB) *sql.DB {
	db, err := sql.Open("postgres", ConnString)
	if err == nil {
		err = db.Ping()
	}
	if err != nil {
		t.Skip("PostgreSQL not available: " + err.Error())
	}
	return db
}
