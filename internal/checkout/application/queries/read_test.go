package queries

import (
	"context"
	"testing"
)

type queryRepo struct{}

func (queryRepo) Get(context.Context, string) (CheckoutView, error)      { return CheckoutView{}, nil }
func (queryRepo) List(context.Context, int, int) ([]CheckoutView, error) { return nil, nil }
func TestListRejectsInvalidPagination(t *testing.T) {
	h := NewListCheckouts(queryRepo{})
	for _, tc := range []struct{ limit, offset int }{{0, 0}, {101, 0}, {1, -1}} {
		if _, err := h.Handle(context.Background(), tc.limit, tc.offset); err != ErrInvalidPagination {
			t.Fatalf("pagination %#v: got %v", tc, err)
		}
	}
}
