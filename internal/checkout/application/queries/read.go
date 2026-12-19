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

type OrderView struct {
	ID         string        `json:"id"`
	CheckoutID string        `json:"checkout_id"`
	Currency   string        `json:"currency"`
	TotalMinor int64         `json:"total_minor"`
	CreatedAt  string        `json:"created_at"`
	Items      []domain.Item `json:"items"`
}

type PaymentView struct {
	ID          string  `json:"id"`
	CheckoutID  string  `json:"checkout_id"`
	OrderID     *string `json:"order_id,omitempty"`
	AmountMinor int64   `json:"amount_minor"`
	Currency    string  `json:"currency"`
	Status      string  `json:"status"`
	CreatedAt   string  `json:"created_at"`
}

type WorkflowView struct {
	CheckoutID    string `json:"checkout_id"`
	Status        string `json:"status"`
	CorrelationID string `json:"correlation_id"`
	Attempts      int    `json:"attempts"`
	UpdatedAt     string `json:"updated_at"`
}

type CommerceQueryRepository interface {
	GetOrder(context.Context, string) (OrderView, error)
	GetPayment(context.Context, string) (PaymentView, error)
	GetWorkflow(context.Context, string) (WorkflowView, error)
}

type GetOrder struct{ repo CommerceQueryRepository }

func NewGetOrder(r CommerceQueryRepository) *GetOrder { return &GetOrder{repo: r} }
func (h *GetOrder) Handle(ctx context.Context, id string) (OrderView, error) {
	return h.repo.GetOrder(ctx, id)
}

type GetPayment struct{ repo CommerceQueryRepository }

func NewGetPayment(r CommerceQueryRepository) *GetPayment { return &GetPayment{repo: r} }
func (h *GetPayment) Handle(ctx context.Context, id string) (PaymentView, error) {
	return h.repo.GetPayment(ctx, id)
}

type GetWorkflow struct{ repo CommerceQueryRepository }

func NewGetWorkflow(r CommerceQueryRepository) *GetWorkflow { return &GetWorkflow{repo: r} }
func (h *GetWorkflow) Handle(ctx context.Context, id string) (WorkflowView, error) {
	return h.repo.GetWorkflow(ctx, id)
}
