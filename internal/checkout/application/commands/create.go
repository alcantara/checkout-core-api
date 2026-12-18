package commands

import (
	"checkout-core-api/internal/checkout/domain"
	"context"
)

type CheckoutCommandRepository interface {
	Create(context.Context, domain.Checkout) error
}
type ItemCommandRepository interface {
	AddItem(context.Context, string, domain.Item) error
	UpdateItem(context.Context, string, string, int) error
	RemoveItem(context.Context, string, string) error
	ChangeStatus(context.Context, string, string) error
}
type CreateCheckout struct{ repository CheckoutCommandRepository }

func (h *CreateCheckout) Repository() CheckoutCommandRepository { return h.repository }

func NewCreateCheckout(r CheckoutCommandRepository) *CreateCheckout {
	return &CreateCheckout{repository: r}
}
func (h *CreateCheckout) Handle(ctx context.Context, currency string) (domain.Checkout, error) {
	c, err := domain.NewCheckout(currency)
	if err != nil {
		return domain.Checkout{}, err
	}
	if err := h.repository.Create(ctx, c); err != nil {
		return domain.Checkout{}, err
	}
	return c, nil
}
