package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"checkout-core-api/internal/platform/config"
	database "checkout-core-api/internal/platform/database"
	"github.com/google/uuid"
)

type event struct {
	ID, Type, AggregateID, CorrelationID, Payload string
	Attempts                                      int
}

func main() {
	if err := config.LoadDotEnv(".env"); err != nil && !os.IsNotExist(err) {
		slog.Error("load .env", "error", err)
		os.Exit(1)
	}
	cfg, err := config.DatabaseFromURL(os.Getenv("DB_URL"))
	if err != nil {
		slog.Error("DB_URL", "error", err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	db, err := database.Open(ctx, cfg)
	if err != nil {
		slog.Error("database", "error", err)
		os.Exit(1)
	}
	defer db.Close()
	if err := database.EnsureSchema(ctx, db, cfg.Driver); err != nil {
		slog.Error("schema", "error", err)
		os.Exit(1)
	}
	t := time.NewTicker(time.Second)
	defer t.Stop()
	slog.Info("outbox worker started", "driver", cfg.Driver)
	for {
		if err := dispatchOne(ctx, db, cfg.Driver); err != nil && !errors.Is(err, errNoEvent) {
			slog.Error("event dispatch failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

var errNoEvent = errors.New("no pending event")

func ph(driver string, n int) string {
	if driver == "pgx" {
		return "$" + string(rune('0'+n))
	}
	return "?"
}
func dispatchOne(ctx context.Context, db *sql.DB, driver string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	query := "SELECT id,event_type,aggregate_id,correlation_id,payload,attempts FROM outbox_events WHERE delivered_at IS NULL AND available_at <= " + ph(driver, 1) + " ORDER BY occurred_at LIMIT 1"
	var e event
	if err := tx.QueryRowContext(ctx, query, time.Now().UTC()).Scan(&e.ID, &e.Type, &e.AggregateID, &e.CorrelationID, &e.Payload, &e.Attempts); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return errNoEvent
		}
		return err
	}
	in := `INSERT INTO inbox_messages(consumer,event_id,processed_at) VALUES(` + ph(driver, 1) + `,` + ph(driver, 2) + `,` + ph(driver, 3) + `) ON CONFLICT DO NOTHING`
	res, err := tx.ExecContext(ctx, in, "checkout-workflow", e.ID, time.Now().UTC())
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n > 0 {
		if err := process(ctx, tx, driver, e); err != nil {
			_ = tx.Rollback()
			return retry(ctx, db, driver, e, err)
		}
	}
	update := `UPDATE outbox_events SET delivered_at=` + ph(driver, 1) + `,attempts=attempts+1 WHERE id=` + ph(driver, 2)
	if _, err := tx.ExecContext(ctx, update, time.Now().UTC(), e.ID); err != nil {
		return err
	}
	return tx.Commit()
}
func process(ctx context.Context, tx *sql.Tx, driver string, e event) error {
	if e.Type != "CheckoutConfirmationRequested" {
		return nil
	}
	var p struct {
		CheckoutID string `json:"checkout_id"`
		Currency   string `json:"currency"`
		TotalMinor int64  `json:"total_minor"`
	}
	if err := json.Unmarshal([]byte(e.Payload), &p); err != nil {
		return err
	}
	var created time.Time
	var currency, status string
	q := "SELECT currency,status,created_at FROM checkouts WHERE id=" + ph(driver, 1)
	if err := tx.QueryRowContext(ctx, q, p.CheckoutID).Scan(&currency, &status, &created); err != nil {
		return err
	}
	if status == "completed" {
		return nil
	}
	if status != "processing" {
		return errors.New("checkout is not processing")
	}
	paid := "INSERT INTO payments(id,checkout_id,amount_minor,currency,status,created_at) VALUES(" + ph(driver, 1) + "," + ph(driver, 2) + "," + ph(driver, 3) + "," + ph(driver, 4) + ",'authorized'," + ph(driver, 5) + ") ON CONFLICT(checkout_id) DO NOTHING"
	paymentID := uuid.NewString()
	now := time.Now().UTC()
	if _, err := tx.ExecContext(ctx, paid, paymentID, p.CheckoutID, p.TotalMinor, currency, now); err != nil {
		return err
	}
	orderID := uuid.NewString()
	orderQ := "INSERT INTO orders(id,checkout_id,currency,total_minor,created_at) VALUES(" + ph(driver, 1) + "," + ph(driver, 2) + "," + ph(driver, 3) + "," + ph(driver, 4) + "," + ph(driver, 5) + ") ON CONFLICT(checkout_id) DO NOTHING"
	if _, err := tx.ExecContext(ctx, orderQ, orderID, p.CheckoutID, currency, p.TotalMinor, now); err != nil {
		return err
	}
	copyQ := "INSERT INTO order_items(id,order_id,product_id,description,unit_price_minor,quantity) SELECT " + ph(driver, 1) + ", " + ph(driver, 2) + ",product_id,description,unit_price_minor,quantity FROM checkout_items WHERE checkout_id=" + ph(driver, 3)
	if _, err := tx.ExecContext(ctx, copyQ, uuid.NewString(), orderID, p.CheckoutID); err != nil {
		return err
	}
	finish := "UPDATE checkouts SET status='completed' WHERE id=" + ph(driver, 1)
	if _, err := tx.ExecContext(ctx, finish, p.CheckoutID); err != nil {
		return err
	}
	wf := "UPDATE checkout_workflows SET status='completed',updated_at=" + ph(driver, 1) + " WHERE checkout_id=" + ph(driver, 2)
	if _, err := tx.ExecContext(ctx, wf, now, p.CheckoutID); err != nil {
		return err
	}
	return nil
}
func retry(ctx context.Context, db *sql.DB, driver string, e event, processingErr error) error {
	attempt := e.Attempts + 1
	delay := time.Second * time.Duration(1<<min(attempt, 8))
	q := "UPDATE outbox_events SET attempts=" + ph(driver, 1) + ",available_at=" + ph(driver, 2) + ",last_error=" + ph(driver, 3) + " WHERE id=" + ph(driver, 4)
	_, err := db.ExecContext(ctx, q, attempt, time.Now().Add(delay).UTC(), processingErr.Error(), e.ID)
	return err
}
