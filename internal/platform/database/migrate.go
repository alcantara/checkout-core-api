package database

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"checkout-core-api/migrations"
)

// Migrate applies embedded PostgreSQL migrations in version order. SQLite uses
// EnsureSchema because the local development schema has a separate dialect.
func Migrate(ctx context.Context, db *sql.DB, driver string) error {
	if driver != "pgx" {
		return EnsureSchema(ctx, db, driver)
	}
	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (version integer PRIMARY KEY, applied_at timestamptz NOT NULL)`); err != nil {
		return err
	}
	var version int
	if err := db.QueryRowContext(ctx, `SELECT COALESCE(MAX(version),0) FROM schema_migrations`).Scan(&version); err != nil {
		return err
	}
	if version >= 1 {
		return nil
	}
	// Databases created by earlier builds used startup DDL. Treat that complete
	// baseline as applied, while fresh databases run the checked-in migration.
	var legacySchema bool
	if err := db.QueryRowContext(ctx, `SELECT to_regclass('public.checkouts') IS NOT NULL`).Scan(&legacySchema); err != nil {
		return err
	}
	if legacySchema {
		_, err := db.ExecContext(ctx, `INSERT INTO schema_migrations(version,applied_at) VALUES(1,$1)`, time.Now().UTC())
		return err
	}
	script, err := migrations.Files.ReadFile("000001_initial.up.sql")
	if err != nil {
		return fmt.Errorf("read migration 1: %w", err)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, statement := range strings.Split(string(script), ";") {
		statement = strings.TrimSpace(statement)
		if statement == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("apply migration 1: %w", err)
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO schema_migrations(version,applied_at) VALUES(1,$1)`, time.Now().UTC()); err != nil {
		return err
	}
	return tx.Commit()
}
