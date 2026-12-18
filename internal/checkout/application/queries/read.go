package queries

import (
	"checkout-core-api/internal/checkout/domain"
	"context"
	"errors"
)

var ErrNotFound = errors.New("checkout not found")
var ErrInvalidPagination = errors.New("invalid pagination")

type CheckoutView struct {
	ID         string        `json:"id"`
	Currency   string        `json:"currency"`
	Status     string        `json:"status"`
	CreatedAt  string        `json:"created_at"`
	Items      []domain.Item `json:"items,omitempty"`
	TotalMinor int64         `json:"total_minor"`
}
type CheckoutQueryRepository interface {
	Get(context.Context, string) (CheckoutView, error)
	List(context.Context, int, int) ([]CheckoutView, error)
}
type GetCheckout struct{ repo CheckoutQueryRepository }

func NewGetCheckout(r CheckoutQueryRepository) *GetCheckout { return &GetCheckout{repo: r} }
func (h *GetCheckout) Handle(ctx context.Context, id string) (CheckoutView, error) {
	return h.repo.Get(ctx, id)
}

type ListCheckouts struct{ repo CheckoutQueryRepository }

func NewListCheckouts(r CheckoutQueryRepository) *ListCheckouts { return &ListCheckouts{repo: r} }
func (h *ListCheckouts) Handle(ctx context.Context, limit, offset int) ([]CheckoutView, error) {
	if limit < 1 || limit > 100 {
		return nil, ErrInvalidPagination
	}
	if offset < 0 {
		return nil, ErrInvalidPagination
	}
	return h.repo.List(ctx, limit, offset)
}
