package postgres

import (
	"bytes"
	"checkout-core-api/internal/checkout/application/queries"
	"checkout-core-api/internal/checkout/domain"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"time"
)

type Repository struct {
	DB     *sql.DB
	Driver string
}

func NewRepository(db *sql.DB, driver string) *Repository { return &Repository{DB: db, Driver: driver} }
func (r *Repository) placeholder(n int) string {
	if r.Driver == "pgx" {
		return fmt.Sprintf("$%d", n)
	}
	return "?"
}
func (r *Repository) Create(ctx context.Context, c domain.Checkout) error {
	q := fmt.Sprintf("INSERT INTO checkouts(id,currency,status,created_at) VALUES(%s,%s,%s,%s)", r.placeholder(1), r.placeholder(2), r.placeholder(3), r.placeholder(4))
	_, err := r.DB.ExecContext(ctx, q, c.ID, c.Currency, c.Status, c.CreatedAt)
	return err
}
func (r *Repository) Get(ctx context.Context, id string) (queries.CheckoutView, error) {
	q := fmt.Sprintf("SELECT id,currency,status,created_at FROM checkouts WHERE id=%s", r.placeholder(1))
	var v queries.CheckoutView
	var created time.Time
	if err := r.DB.QueryRowContext(ctx, q, id).Scan(&v.ID, &v.Currency, &v.Status, &created); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return v, queries.ErrNotFound
		}
		return v, err
	}
	v.CreatedAt = created.UTC().Format(time.RFC3339Nano)
	items, err := r.getItems(ctx, id)
	if err != nil {
		return v, err
	}
	v.Items = items
	for _, i := range v.Items {
		v.TotalMinor += i.UnitPrice * int64(i.Quantity)
	}
	return v, nil
}
func (r *Repository) getItems(ctx context.Context, id string) ([]domain.Item, error) {
	q := fmt.Sprintf("SELECT id,product_id,description,unit_price_minor,quantity FROM checkout_items WHERE checkout_id=%s ORDER BY rowid", r.placeholder(1))
	if r.Driver == "pgx" {
		q = fmt.Sprintf("SELECT id,product_id,description,unit_price_minor,quantity FROM checkout_items WHERE checkout_id=%s ORDER BY id", r.placeholder(1))
	}
	rows, err := r.DB.QueryContext(ctx, q, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Item{}
	for rows.Next() {
		var x domain.Item
		if err := rows.Scan(&x.ID, &x.ProductID, &x.Description, &x.UnitPrice, &x.Quantity); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}
func (r *Repository) List(ctx context.Context, limit, offset int) ([]queries.CheckoutView, error) {
	q := fmt.Sprintf("SELECT id,currency,status,created_at FROM checkouts ORDER BY created_at DESC LIMIT %s OFFSET %s", r.placeholder(1), r.placeholder(2))
	rows, err := r.DB.QueryContext(ctx, q, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []queries.CheckoutView{}
	for rows.Next() {
		var v queries.CheckoutView
		var created time.Time
		if err := rows.Scan(&v.ID, &v.Currency, &v.Status, &created); err != nil {
			return nil, err
		}
		v.CreatedAt = created.UTC().Format(time.RFC3339Nano)
		out = append(out, v)
	}
	return out, rows.Err()
}

func (r *Repository) GetOrder(ctx context.Context, id string) (queries.OrderView, error) {
	var v queries.OrderView
	var created time.Time
	q := fmt.Sprintf("SELECT id,checkout_id,currency,total_minor,created_at FROM orders WHERE id=%s", r.placeholder(1))
	if err := r.DB.QueryRowContext(ctx, q, id).Scan(&v.ID, &v.CheckoutID, &v.Currency, &v.TotalMinor, &created); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return v, queries.ErrNotFound
		}
		return v, err
	}
	v.CreatedAt = created.UTC().Format(time.RFC3339Nano)
	q = fmt.Sprintf("SELECT id,product_id,description,unit_price_minor,quantity FROM order_items WHERE order_id=%s ORDER BY id", r.placeholder(1))
	rows, err := r.DB.QueryContext(ctx, q, id)
	if err != nil {
		return v, err
	}
	defer rows.Close()
	v.Items = []domain.Item{}
	for rows.Next() {
		var item domain.Item
		if err := rows.Scan(&item.ID, &item.ProductID, &item.Description, &item.UnitPrice, &item.Quantity); err != nil {
			return v, err
		}
		v.Items = append(v.Items, item)
	}
	return v, rows.Err()
}

func (r *Repository) GetPayment(ctx context.Context, id string) (queries.PaymentView, error) {
	var v queries.PaymentView
	var created time.Time
	q := fmt.Sprintf("SELECT id,checkout_id,order_id,amount_minor,currency,status,created_at FROM payments WHERE id=%s", r.placeholder(1))
	err := r.DB.QueryRowContext(ctx, q, id).Scan(&v.ID, &v.CheckoutID, &v.OrderID, &v.AmountMinor, &v.Currency, &v.Status, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return v, queries.ErrNotFound
	}
	if err != nil {
		return v, err
	}
	v.CreatedAt = created.UTC().Format(time.RFC3339Nano)
	return v, nil
}

func (r *Repository) GetWorkflow(ctx context.Context, id string) (queries.WorkflowView, error) {
	var v queries.WorkflowView
	var updated time.Time
	q := fmt.Sprintf("SELECT checkout_id,status,correlation_id,attempts,updated_at FROM checkout_workflows WHERE checkout_id=%s", r.placeholder(1))
	err := r.DB.QueryRowContext(ctx, q, id).Scan(&v.CheckoutID, &v.Status, &v.CorrelationID, &v.Attempts, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return v, queries.ErrNotFound
	}
	if err != nil {
		return v, err
	}
	v.UpdatedAt = updated.UTC().Format(time.RFC3339Nano)
	return v, nil
}

func (r *Repository) AddItem(ctx context.Context, checkout string, item domain.Item) error {
	q := fmt.Sprintf("INSERT INTO checkout_items(id,checkout_id,product_id,description,unit_price_minor,quantity) SELECT %s,%s,%s,%s,%s,%s WHERE EXISTS(SELECT 1 FROM checkouts WHERE id=%s AND status='pending')", r.placeholder(1), r.placeholder(2), r.placeholder(3), r.placeholder(4), r.placeholder(5), r.placeholder(6), r.placeholder(7))
	res, err := r.DB.ExecContext(ctx, q, item.ID, checkout, item.ProductID, item.Description, item.UnitPrice, item.Quantity, checkout)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("checkout not found or not editable")
	}
	return nil
}
func (r *Repository) UpdateItem(ctx context.Context, checkout, item string, qty int) error {
	if qty < 1 || qty > 1000 {
		return errors.New("quantity must be between 1 and 1000")
	}
	q := fmt.Sprintf("UPDATE checkout_items SET quantity=%s WHERE id=%s AND checkout_id=%s AND EXISTS(SELECT 1 FROM checkouts WHERE id=%s AND status='pending')", r.placeholder(1), r.placeholder(2), r.placeholder(3), r.placeholder(4))
	res, err := r.DB.ExecContext(ctx, q, qty, item, checkout, checkout)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("item not found or checkout not editable")
	}
	return nil
}
func (r *Repository) RemoveItem(ctx context.Context, checkout, item string) error {
	q := fmt.Sprintf("DELETE FROM checkout_items WHERE id=%s AND checkout_id=%s AND EXISTS(SELECT 1 FROM checkouts WHERE id=%s AND status='pending')", r.placeholder(1), r.placeholder(2), r.placeholder(3))
	res, err := r.DB.ExecContext(ctx, q, item, checkout, checkout)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("item not found or checkout not editable")
	}
	return nil
}
func (r *Repository) ChangeStatus(ctx context.Context, id, action string) error {
	from, to := "", ""
	switch action {
	case "validate":
		from, to = "pending", "validated"
	case "confirm":
		from, to = "validated", "processing"
	case "cancel":
		to = "cancelled"
	default:
		return errors.New("unknown checkout action")
	}
	var q string
	if action == "validate" {
		tx, err := r.DB.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()
		var count int
		itemQ := fmt.Sprintf("SELECT COUNT(*) FROM checkout_items WHERE checkout_id=%s", r.placeholder(1))
		if err := tx.QueryRowContext(ctx, itemQ, id).Scan(&count); err != nil {
			return err
		}
		if count == 0 {
			return errors.New("checkout must contain at least one item")
		}
		updateQ := fmt.Sprintf("UPDATE checkouts SET status=%s WHERE id=%s AND status=%s", r.placeholder(1), r.placeholder(2), r.placeholder(3))
		res, err := tx.ExecContext(ctx, updateQ, to, id, from)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			return errors.New("checkout not found or invalid state")
		}
		return tx.Commit()
	}
	if action == "confirm" {
		return r.requestConfirmation(ctx, id, from, to, "")
	}
	if action == "cancel" {
		q = fmt.Sprintf("UPDATE checkouts SET status=%s WHERE id=%s AND status NOT IN ('completed','cancelled','expired')", r.placeholder(1), r.placeholder(2))
	} else {
		q = fmt.Sprintf("UPDATE checkouts SET status=%s WHERE id=%s AND status=%s", r.placeholder(1), r.placeholder(2), r.placeholder(3))
	}
	var args []any
	if action == "cancel" {
		args = []any{to, id}
	} else {
		args = []any{to, id, from}
	}
	res, err := r.DB.ExecContext(ctx, q, args...)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("checkout not found or invalid state")
	}
	return nil
}

func (r *Repository) ChangeStatusWithKey(ctx context.Context, id, action, key string) error {
	if action != "confirm" || key == "" {
		return r.ChangeStatus(ctx, id, action)
	}
	return r.requestConfirmation(ctx, id, "validated", "processing", key)
}

func (r *Repository) requestConfirmation(ctx context.Context, id, from, to, key string) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	requestHash := sha256.Sum256([]byte("confirm:" + id))
	if key != "" {
		var oldHash []byte
		idemQ := fmt.Sprintf("SELECT request_hash FROM idempotency_keys WHERE scope=%s AND key=%s", r.placeholder(1), r.placeholder(2))
		err := tx.QueryRowContext(ctx, idemQ, "checkout-confirm", key).Scan(&oldHash)
		if err == nil {
			if !bytes.Equal(oldHash, requestHash[:]) {
				return errors.New("idempotency key was already used for a different request")
			}
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
	}
	var currency string
	var status string
	q := fmt.Sprintf("SELECT currency,status FROM checkouts WHERE id=%s", r.placeholder(1))
	if err := tx.QueryRowContext(ctx, q, id).Scan(&currency, &status); err != nil {
		return err
	}
	if status == "processing" {
		if key != "" {
			if err := r.saveIdempotencyKey(ctx, tx, key, requestHash); err != nil {
				return err
			}
		}
		return tx.Commit()
	}
	if status != from {
		return errors.New("checkout not found or invalid state")
	}
	var total int64
	sumQ := fmt.Sprintf("SELECT COALESCE(SUM(unit_price_minor*quantity),0) FROM checkout_items WHERE checkout_id=%s", r.placeholder(1))
	if err := tx.QueryRowContext(ctx, sumQ, id).Scan(&total); err != nil {
		return err
	}
	upd := fmt.Sprintf("UPDATE checkouts SET status=%s WHERE id=%s AND status=%s", r.placeholder(1), r.placeholder(2), r.placeholder(3))
	if _, err := tx.ExecContext(ctx, upd, to, id, from); err != nil {
		return err
	}
	correlation := uuid.NewString()
	payload, _ := json.Marshal(map[string]any{"checkout_id": id, "currency": currency, "total_minor": total})
	eid := uuid.NewString()
	out := fmt.Sprintf("INSERT INTO outbox_events(id,event_type,event_version,aggregate_id,occurred_at,payload,correlation_id,causation_id,attempts,available_at) VALUES(%s,%s,%s,%s,%s,%s,%s,%s,0,%s)", r.placeholder(1), r.placeholder(2), r.placeholder(3), r.placeholder(4), r.placeholder(5), r.placeholder(6), r.placeholder(7), r.placeholder(8), r.placeholder(9))
	now := time.Now().UTC()
	if _, err := tx.ExecContext(ctx, out, eid, "CheckoutConfirmationRequested", 1, id, now, string(payload), correlation, nil, now); err != nil {
		return err
	}
	wf := fmt.Sprintf("INSERT INTO checkout_workflows(checkout_id,status,correlation_id,attempts,updated_at) VALUES(%s,%s,%s,0,%s)", r.placeholder(1), r.placeholder(2), r.placeholder(3), r.placeholder(4))
	if _, err := tx.ExecContext(ctx, wf, id, "payment_pending", correlation, now); err != nil {
		return err
	}
	if key != "" {
		if err := r.saveIdempotencyKey(ctx, tx, key, requestHash); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *Repository) saveIdempotencyKey(ctx context.Context, tx *sql.Tx, key string, hash [32]byte) error {
	q := fmt.Sprintf("INSERT INTO idempotency_keys(scope,key,request_hash,created_at) VALUES(%s,%s,%s,%s)", r.placeholder(1), r.placeholder(2), r.placeholder(3), r.placeholder(4))
	_, err := tx.ExecContext(ctx, q, "checkout-confirm", key, hash[:], time.Now().UTC())
	return err
}
