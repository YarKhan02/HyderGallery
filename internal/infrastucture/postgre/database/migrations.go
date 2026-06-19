package database

import (
	"fmt"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)
func RunMigrations(sourceURL string, databaseURL string) error {
	databaseURL = normalizedMigrateDatabaseURL(databaseURL)

	m, err := migrate.New(sourceURL, databaseURL)
	if err != nil {
		return fmt.Errorf("failed to initialzed migration: %w", err)
	}
	defer func () {
		_, _ = m.Close()
	}()

	err = m.Up()

	if err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("failed to apply migrations: %w", err)
	}

	return nil
}

func normalizedMigrateDatabaseURL(databaseURL string) string {
	if strings.HasPrefix(databaseURL, "postgres://") {
		return "pgx://" + strings.TrimPrefix(databaseURL, "postgres://")
	}
	if strings.HasPrefix(databaseURL, "postgresql://") {
		return "pgx://" + strings.TrimPrefix(databaseURL, "postgresql://")
	}
	return databaseURL
}