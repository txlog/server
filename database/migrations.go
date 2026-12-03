package database

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

//go:embed migrations/*
var migrationsFS embed.FS

// Migration is one embedded migration file.
type Migration struct {
	Version     int
	Filename    string
	Description string
}

// MigrationStatus splits the embedded migrations by whether the database has
// applied them.
type MigrationStatus struct {
	CurrentVersion int
	IsDirty        bool
	Applied        []Migration
	Pending        []Migration
}

// newMigrator works on one connection taken from db. Closing the migrator
// returns that connection; a driver made WithInstance would close db itself.
func newMigrator(db *sql.DB) (*migrate.Migrate, error) {
	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get a database connection: %w", err)
	}
	driver, err := postgres.WithConnection(ctx, conn, &postgres.Config{})
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to create database driver: %w", err)
	}
	source, err := iofs.New(migrationsFS, "migrations")
	if err != nil {
		_ = driver.Close()
		return nil, fmt.Errorf("failed to create migration source: %w", err)
	}
	m, err := migrate.NewWithInstance("iofs", source, "postgres", driver)
	if err != nil {
		_ = driver.Close()
		return nil, fmt.Errorf("failed to create migration instance: %w", err)
	}
	return m, nil
}

// Migrate applies every pending migration. A database left dirty by a failed
// migration is first forced back to the version before it, so that migration
// runs again: PostgreSQL rolled back the failed file as a whole.
func Migrate(db *sql.DB) error {
	m, err := newMigrator(db)
	if err != nil {
		return err
	}
	defer m.Close()

	version, dirty, err := m.Version()
	if err != nil && !errors.Is(err, migrate.ErrNilVersion) {
		return fmt.Errorf("failed to get migration version: %w", err)
	}
	if dirty {
		all, err := availableMigrations()
		if err != nil {
			return err
		}
		previous := -1 // golang-migrate's "no migration applied"
		for _, mig := range all {
			if mig.Version < int(version) {
				previous = mig.Version
			}
		}
		if err := m.Force(previous); err != nil {
			return fmt.Errorf("failed to force migration version %d: %w", previous, err)
		}
	}

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("failed to apply migrations: %w", err)
	}
	return nil
}

// Status reports the database's migration version and which embedded
// migrations it has applied.
func Status(db *sql.DB) (*MigrationStatus, error) {
	m, err := newMigrator(db)
	if err != nil {
		return nil, err
	}
	defer m.Close()

	status := &MigrationStatus{}
	version, dirty, err := m.Version()
	if err != nil && !errors.Is(err, migrate.ErrNilVersion) {
		return nil, fmt.Errorf("failed to get migration version: %w", err)
	}
	status.CurrentVersion, status.IsDirty = int(version), dirty

	all, err := availableMigrations()
	if err != nil {
		return nil, err
	}
	for _, mig := range all {
		if mig.Version <= status.CurrentVersion {
			status.Applied = append(status.Applied, mig)
		} else {
			status.Pending = append(status.Pending, mig)
		}
	}
	return status, nil
}

// availableMigrations lists the embedded .up.sql files, named
// <version>_<description>.up.sql, in version order.
func availableMigrations() ([]Migration, error) {
	entries, err := migrationsFS.ReadDir("migrations")
	if err != nil {
		return nil, fmt.Errorf("failed to read migrations directory: %w", err)
	}

	var migrations []Migration
	for _, entry := range entries {
		name := entry.Name()
		rest, ok := strings.CutSuffix(name, ".up.sql")
		if !ok {
			continue
		}
		versionStr, desc, ok := strings.Cut(rest, "_")
		if !ok {
			continue
		}
		version, err := strconv.Atoi(versionStr)
		if err != nil {
			continue
		}
		migrations = append(migrations, Migration{
			Version:     version,
			Filename:    name,
			Description: toTitle(strings.ReplaceAll(desc, "_", " ")),
		})
	}
	slices.SortFunc(migrations, func(a, b Migration) int { return a.Version - b.Version })
	return migrations, nil
}

func toTitle(s string) string {
	words := strings.Fields(strings.ToLower(s))
	for i, word := range words {
		words[i] = strings.ToUpper(word[:1]) + word[1:]
	}
	return strings.Join(words, " ")
}
