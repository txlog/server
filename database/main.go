package database

import (
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"time"

	_ "github.com/lib/pq"
)

// ConnectDatabase opens the pool described by the PGSQL_* variables, waits up
// to 30 seconds for PostgreSQL to accept connections and applies pending
// migrations. A failed migration is logged rather than fatal, so the admin
// panel stays reachable to retry it.
func ConnectDatabase() *sql.DB {
	db, err := sql.Open("postgres", fmt.Sprintf(
		"host=%s port=%s user=%s dbname=%s password=%s sslmode=%s",
		os.Getenv("PGSQL_HOST"),
		os.Getenv("PGSQL_PORT"),
		os.Getenv("PGSQL_USER"),
		os.Getenv("PGSQL_DB"),
		os.Getenv("PGSQL_PASSWORD"),
		os.Getenv("PGSQL_SSLMODE"),
	))
	if err != nil {
		slog.Error("There is an error while connecting to the database: " + err.Error())
		panic(err)
	}
	slog.Info("Database: connection established.")

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(1 * time.Minute)

	// sql.Open does not connect, and PostgreSQL may still be starting. Without
	// this wait the migrations below are skipped and the server keeps running
	// on an outdated schema.
	deadline := time.Now().Add(30 * time.Second)
	for err := db.Ping(); err != nil; err = db.Ping() {
		if time.Now().After(deadline) {
			slog.Error("Database: not ready after 30s: " + err.Error())
			break
		}
		slog.Warn("Database: waiting to be ready: " + err.Error())
		time.Sleep(time.Second)
	}

	if err := Migrate(db); err != nil {
		slog.Error("Migrations: " + err.Error())
	} else {
		slog.Info("Migrations: schema is up to date.")
	}
	return db
}
