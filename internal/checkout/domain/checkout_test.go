package domain

import "testing"

func TestNewCheckout(t *testing.T) {
	c, err := NewCheckout(" usd ")
	if err != nil {
		t.Fatal(err)
	}
	if c.Currency != "USD" || c.Status != "pending" || c.ID == "" {
		t.Fatalf("unexpected checkout: %#v", c)
	}
}

func TestNewCheckoutRejectsInvalidCurrency(t *testing.T) {
	if _, err := NewCheckout("US"); err != ErrInvalidCurrency {
		t.Fatalf("got %v, want ErrInvalidCurrency", err)
	}
}
