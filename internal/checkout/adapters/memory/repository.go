package memory

import (
	"checkout-core-api/internal/checkout/application/queries"
	"checkout-core-api/internal/checkout/domain"
	"context"
	"errors"
	"sync"
)

type Repository struct {
	mu   sync.RWMutex
	rows map[string]domain.Checkout
}

func NewRepository() *Repository { return &Repository{rows: make(map[string]domain.Checkout)} }
func (r *Repository) Create(_ context.Context, c domain.Checkout) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rows[c.ID] = c
	return nil
}
func (r *Repository) AddItem(_ context.Context, checkoutID string, item domain.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.rows[checkoutID]
	if !ok {
		return queries.ErrNotFound
	}
	if err := c.AddItem(item); err != nil {
		return err
	}
	r.rows[checkoutID] = c
	return nil
}
func (r *Repository) UpdateItem(_ context.Context, checkoutID, itemID string, quantity int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.rows[checkoutID]
	if !ok {
		return queries.ErrNotFound
	}
	if c.Status != "pending" {
		return errors.New("checkout is not editable")
	}
	for n := range c.Items {
		if c.Items[n].ID == itemID {
			if quantity < 1 || quantity > 1000 {
				return errors.New("invalid quantity")
			}
			c.Items[n].Quantity = quantity
			r.rows[checkoutID] = c
			return nil
		}
	}
	return errors.New("item not found")
}
func (r *Repository) RemoveItem(_ context.Context, checkoutID, itemID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.rows[checkoutID]
	if !ok {
		return queries.ErrNotFound
	}
	if c.Status != "pending" {
		return errors.New("checkout is not editable")
	}
	for n := range c.Items {
		if c.Items[n].ID == itemID {
			c.Items = append(c.Items[:n], c.Items[n+1:]...)
			r.rows[checkoutID] = c
			return nil
		}
	}
	return errors.New("item not found")
}
func (r *Repository) ChangeStatus(_ context.Context, id, action string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.rows[id]
	if !ok {
		return queries.ErrNotFound
	}
	var err error
	switch action {
	case "validate":
		err = c.Validate()
	case "confirm":
		err = c.Confirm()
	case "cancel":
		err = c.Cancel()
	default:
		return errors.New("unknown checkout action")
	}
	if err == nil {
		r.rows[id] = c
	}
	return err
}
func (r *Repository) Get(_ context.Context, id string) (queries.CheckoutView, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.rows[id]
	if !ok {
		return queries.CheckoutView{}, queries.ErrNotFound
	}
	return view(c), nil
}
func (r *Repository) List(_ context.Context, limit, offset int) ([]queries.CheckoutView, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]queries.CheckoutView, 0)
	for _, c := range r.rows {
		out = append(out, view(c))
	}
	if offset >= len(out) {
		return out[:0], nil
	}
	out = out[offset:]
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}
func view(c domain.Checkout) queries.CheckoutView {
	return queries.CheckoutView{ID: c.ID, Currency: c.Currency, Status: c.Status, CreatedAt: c.CreatedAt.Format("2006-01-02T15:04:05.999999999Z07:00"), Items: append([]domain.Item(nil), c.Items...), TotalMinor: c.TotalMinor()}
}
