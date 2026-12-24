package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"checkout-core-api/internal/checkout/application/queries"
)

type testCheckoutQueryRepository struct{}

func (testCheckoutQueryRepository) Get(context.Context, string) (queries.CheckoutView, error) {
	return queries.CheckoutView{}, nil
}

func (testCheckoutQueryRepository) List(context.Context, int, int) ([]queries.CheckoutView, error) {
	return nil, nil
}

func TestWithLinksPreservesLargeIntegerValues(t *testing.T) {
	const total int64 = 9007199254740993
	resource, err := withLinks(struct {
		TotalMinor int64 `json:"total_minor"`
	}{TotalMinor: total}, linkedResource{
		"self": {Href: "/api/v1/checkouts/example", Method: http.MethodGet},
	})
	if err != nil {
		t.Fatalf("withLinks returned an error: %v", err)
	}

	var result map[string]json.RawMessage
	encoded, err := json.Marshal(resource)
	if err != nil {
		t.Fatalf("marshal linked resource: %v", err)
	}
	if err := json.Unmarshal(encoded, &result); err != nil {
		t.Fatalf("unmarshal linked resource: %v", err)
	}
	if got := string(result["total_minor"]); got != "9007199254740993" {
		t.Fatalf("total_minor = %s, want 9007199254740993", got)
	}
	if len(result["_links"]) == 0 {
		t.Fatal("_links is missing")
	}
}

func TestCheckoutLinksFollowState(t *testing.T) {
	tests := []struct {
		status   string
		wantLink string
		noLink   string
	}{
		{status: "pending", wantLink: "validate", noLink: "confirm"},
		{status: "validated", wantLink: "confirm", noLink: "items"},
		{status: "processing", wantLink: "status", noLink: "validate"},
		{status: "completed", noLink: "confirm"},
	}
	for _, tt := range tests {
		t.Run(tt.status, func(t *testing.T) {
			links := checkoutLinks("checkout-id", tt.status)
			if tt.wantLink != "" {
				if _, ok := links[tt.wantLink]; !ok {
					t.Errorf("link %q is missing", tt.wantLink)
				}
			}
			if _, ok := links[tt.noLink]; ok {
				t.Errorf("link %q should not be present", tt.noLink)
			}
		})
	}
}

func TestListCheckoutsRejectsNonIntegerPagination(t *testing.T) {
	for _, query := range []string{"limit=nope", "offset=nope"} {
		t.Run(query, func(t *testing.T) {
			server := &Server{list: queries.NewListCheckouts(testCheckoutQueryRepository{})}
			request := httptest.NewRequest(http.MethodGet, "/api/v1/checkouts?"+query, nil)
			response := httptest.NewRecorder()
			server.serveHTTP(response, request)

			if response.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
			}
			if !strings.Contains(response.Body.String(), "must be an integer") {
				t.Fatalf("unexpected error response: %s", response.Body.String())
			}
		})
	}
}
