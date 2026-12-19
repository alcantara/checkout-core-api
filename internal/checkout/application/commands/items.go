package commands

import (
	"checkout-core-api/internal/checkout/domain"
	"context"
	"errors"
)

type AddCheckoutItem struct{ repo ItemCommandRepository }

func NewAddCheckoutItem(r ItemCommandRepository) *AddCheckoutItem { return &AddCheckoutItem{repo: r} }
func (h *AddCheckoutItem) Handle(ctx context.Context, checkoutID, productID, description string, price int64, quantity int) (domain.Item, error) {
	item, err := domain.NewItem(productID, description, price, quantity)
	if err != nil {
		return domain.Item{}, err
	}
	if err = h.repo.AddItem(ctx, checkoutID, item); err != nil {
		return domain.Item{}, err
	}
	return item, nil
}

type UpdateCheckoutItem struct{ repo ItemCommandRepository }

func NewUpdateCheckoutItem(r ItemCommandRepository) *UpdateCheckoutItem {
	return &UpdateCheckoutItem{repo: r}
}
func (h *UpdateCheckoutItem) Handle(ctx context.Context, checkoutID, itemID string, quantity int) error {
	if quantity < 1 || quantity > 1000 {
		return errors.New("quantity must be between 1 and 1000")
	}
	return h.repo.UpdateItem(ctx, checkoutID, itemID, quantity)
}

type RemoveCheckoutItem struct{ repo ItemCommandRepository }

func NewRemoveCheckoutItem(r ItemCommandRepository) *RemoveCheckoutItem {
	return &RemoveCheckoutItem{repo: r}
}
func (h *RemoveCheckoutItem) Handle(ctx context.Context, checkoutID, itemID string) error {
	return h.repo.RemoveItem(ctx, checkoutID, itemID)
}

type ChangeCheckoutStatus struct{ repo ItemCommandRepository }

func NewChangeCheckoutStatus(r ItemCommandRepository) *ChangeCheckoutStatus {
	return &ChangeCheckoutStatus{repo: r}
}
func (h *ChangeCheckoutStatus) Handle(ctx context.Context, checkoutID, action, key string) error {
	if keyed, ok := h.repo.(interface {
		ChangeStatusWithKey(context.Context, string, string, string) error
	}); ok {
		return keyed.ChangeStatusWithKey(ctx, checkoutID, action, key)
	}
	return h.repo.ChangeStatus(ctx, checkoutID, action)
}
