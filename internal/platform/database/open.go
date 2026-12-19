package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"checkout-core-api/internal/platform/config"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"
)

func Open(ctx context.Context, cfg config.Database) (*sql.DB, error) {
	db, err := sql.Open(cfg.Driver, cfg.URL)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect %s database: %w", cfg.Driver, err)
	}
	if cfg.Driver == "sqlite" {
		if _, err := db.ExecContext(ctx, "PRAGMA journal_mode = WAL"); err != nil {
			db.Close()
			return nil, err
		}
		if _, err := db.ExecContext(ctx, "PRAGMA foreign_keys = ON"); err != nil {
			db.Close()
			return nil, err
		}
	}
	return db, nil
}

func EnsureSchema(ctx context.Context, db *sql.DB, driver string) error {
	idType := "TEXT"
	hashType := "BLOB"
	jsonType := "TEXT"
	timeType := "TIMESTAMP"
	if driver == "pgx" {
		idType = "UUID"
		hashType = "BYTEA"
		jsonType = "JSONB"
		timeType = "TIMESTAMPTZ"
	}
	statements := []string{
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS checkouts (id %s PRIMARY KEY, currency CHAR(3) NOT NULL, status TEXT NOT NULL, created_at %s NOT NULL)`, idType, timeType),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS checkout_items (id %s PRIMARY KEY, checkout_id %s NOT NULL REFERENCES checkouts(id) ON DELETE CASCADE, product_id TEXT NOT NULL, description TEXT NOT NULL, unit_price_minor BIGINT NOT NULL CHECK(unit_price_minor >= 0), quantity INTEGER NOT NULL CHECK(quantity BETWEEN 1 AND 1000))`, idType, idType),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS orders (id %s PRIMARY KEY, checkout_id %s NOT NULL UNIQUE REFERENCES checkouts(id), currency CHAR(3) NOT NULL, total_minor BIGINT NOT NULL, created_at %s NOT NULL)`, idType, idType, timeType),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS order_items (id %s PRIMARY KEY, order_id %s NOT NULL REFERENCES orders(id) ON DELETE CASCADE, product_id TEXT NOT NULL, description TEXT NOT NULL, unit_price_minor BIGINT NOT NULL, quantity INTEGER NOT NULL CHECK(quantity BETWEEN 1 AND 1000))`, idType, idType),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS payments (id %s PRIMARY KEY, checkout_id %s NOT NULL UNIQUE REFERENCES checkouts(id), order_id %s, amount_minor BIGINT NOT NULL, currency CHAR(3) NOT NULL, status TEXT NOT NULL, created_at %s NOT NULL)`, idType, idType, idType, timeType),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS checkout_workflows (checkout_id %s PRIMARY KEY REFERENCES checkouts(id), status TEXT NOT NULL, correlation_id %s NOT NULL, attempts INTEGER NOT NULL DEFAULT 0, updated_at %s NOT NULL)`, idType, idType, timeType),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS outbox_events (id %s PRIMARY KEY, event_type TEXT NOT NULL, event_version INTEGER NOT NULL, aggregate_id %s NOT NULL, occurred_at %s NOT NULL, payload %s NOT NULL, correlation_id %s NOT NULL, causation_id %s, attempts INTEGER NOT NULL DEFAULT 0, available_at %s NOT NULL, delivered_at %s, last_error TEXT)`, idType, idType, timeType, jsonType, idType, idType, timeType, timeType),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS inbox_messages (consumer TEXT NOT NULL, event_id %s NOT NULL, processed_at %s NOT NULL, PRIMARY KEY(consumer,event_id))`, idType, timeType),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS idempotency_keys (scope TEXT NOT NULL, key TEXT NOT NULL, request_hash %s NOT NULL, response %s, created_at %s NOT NULL, PRIMARY KEY(scope,key))`, hashType, jsonType, timeType),
	}
	for _, q := range statements {
		if _, err := db.ExecContext(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
