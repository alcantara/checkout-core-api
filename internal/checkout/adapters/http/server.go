package http

import (
	openapi "checkout-core-api/api"
	"checkout-core-api/internal/checkout/application/commands"
	"checkout-core-api/internal/checkout/application/queries"
	"context"
	"encoding/json"
	"errors"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"io"
	"net/http"
	"strconv"
	"strings"
)

type Server struct {
	create       *commands.CreateCheckout
	get          *queries.GetCheckout
	list         *queries.ListCheckouts
	items        commands.ItemCommandRepository
	addItem      *commands.AddCheckoutItem
	updateItem   *commands.UpdateCheckoutItem
	removeItem   *commands.RemoveCheckoutItem
	changeStatus *commands.ChangeCheckoutStatus
	commerce     queries.CommerceQueryRepository
	ready        func(context.Context) error
	router       http.Handler
}

type resourceLink struct {
	Href   string `json:"href"`
	Method string `json:"method"`
}

type linkedResource map[string]resourceLink

func checkoutLinks(id, status string) linkedResource {
	base := "/api/v1/checkouts/" + id
	links := linkedResource{
		"self":       {Href: base, Method: http.MethodGet},
		"collection": {Href: "/api/v1/checkouts", Method: http.MethodGet},
	}
	switch status {
	case "pending":
		links["items"] = resourceLink{Href: base + "/items", Method: http.MethodPost}
		links["validate"] = resourceLink{Href: base + "/validate", Method: http.MethodPost}
		links["cancel"] = resourceLink{Href: base + "/cancel", Method: http.MethodPost}
	case "validated":
		links["confirm"] = resourceLink{Href: base + "/confirm", Method: http.MethodPost}
		links["cancel"] = resourceLink{Href: base + "/cancel", Method: http.MethodPost}
	case "processing":
		links["status"] = resourceLink{Href: base + "/status", Method: http.MethodGet}
		links["cancel"] = resourceLink{Href: base + "/cancel", Method: http.MethodPost}
	}
	return links
}

func withLinks(v any, links linkedResource) (map[string]json.RawMessage, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var resource map[string]json.RawMessage
	if err := json.Unmarshal(b, &resource); err != nil {
		return nil, err
	}
	if resource == nil {
		return nil, errors.New("linked resource must be a JSON object")
	}
	encodedLinks, err := json.Marshal(links)
	if err != nil {
		return nil, err
	}
	resource["_links"] = encodedLinks
	return resource, nil
}

func writeLinked(w http.ResponseWriter, status int, v any, links linkedResource) {
	resource, err := withLinks(v, links)
	if err != nil {
		write(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}
	write(w, status, resource)
}

func NewServer(c *commands.CreateCheckout, g *queries.GetCheckout, l *queries.ListCheckouts, commerce ...queries.CommerceQueryRepository) *Server {
	itemRepo, _ := c.Repository().(commands.ItemCommandRepository)
	s := &Server{create: c, get: g, list: l, items: itemRepo}
	if itemRepo != nil {
		s.addItem = commands.NewAddCheckoutItem(itemRepo)
		s.updateItem = commands.NewUpdateCheckoutItem(itemRepo)
		s.removeItem = commands.NewRemoveCheckoutItem(itemRepo)
		s.changeStatus = commands.NewChangeCheckoutStatus(itemRepo)
	}
	if len(commerce) > 0 {
		s.commerce = commerce[0]
	}
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Handle("/*", http.HandlerFunc(s.serveHTTP))
	s.router = r
	return s
}
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.router.ServeHTTP(w, r) }

func (s *Server) SetReadinessCheck(check func(context.Context) error) { s.ready = check }
func (s *Server) serveHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.URL.Path == "/" && r.Method == http.MethodGet {
		writeLinked(w, http.StatusOK, map[string]string{"service": "Checkout Core API"}, linkedResource{
			"self":            {Href: "/", Method: http.MethodGet},
			"checkouts":       {Href: "/api/v1/checkouts", Method: http.MethodGet},
			"create-checkout": {Href: "/api/v1/checkouts", Method: http.MethodPost},
			"health":          {Href: "/health", Method: http.MethodGet},
			"readiness":       {Href: "/ready", Method: http.MethodGet},
			"openapi":         {Href: "/api/openapi.yaml", Method: http.MethodGet},
			"docs":            {Href: "/docs", Method: http.MethodGet},
		})
		return
	}
	if r.URL.Path == "/health" && r.Method == http.MethodGet {
		write(w, 200, map[string]string{"status": "ok"})
		return
	}
	if r.URL.Path == "/ready" && r.Method == http.MethodGet {
		if s.ready != nil {
			if err := s.ready(r.Context()); err != nil {
				write(w, http.StatusServiceUnavailable, map[string]string{"status": "not ready"})
				return
			}
		}
		write(w, 200, map[string]string{"status": "ready"})
		return
	}
	if r.URL.Path == "/docs" || r.URL.Path == "/docs/" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<!doctype html><html><head><title>Checkout Core API</title><link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css"></head><body><div id="swagger-ui"></div><script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script><script>SwaggerUIBundle({url:'/api/openapi.yaml',dom_id:'#swagger-ui'});</script></body></html>`))
		return
	}
	if r.URL.Path == "/api/openapi.yaml" && r.Method == http.MethodGet {
		f, err := openapi.OpenAPISpec()
		if err != nil {
			write(w, 500, map[string]string{"error": "spec unavailable"})
			return
		}
		defer f.Close()
		w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
		_, _ = io.Copy(w, f)
		return
	}
	if r.URL.Path == "/api/v1/checkouts" && r.Method == http.MethodPost {
		var body struct {
			Currency string `json:"currency"`
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body) != nil {
			write(w, 400, map[string]string{"error": "invalid JSON"})
			return
		}
		c, e := s.create.Handle(r.Context(), body.Currency)
		if e != nil {
			write(w, 400, map[string]string{"error": e.Error()})
			return
		}
		writeLinked(w, 201, c, checkoutLinks(c.ID, c.Status))
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if s.commerce != nil && r.Method == http.MethodGet {
		if len(parts) == 3 && parts[0] == "api" && parts[1] == "v1" && parts[2] == "orders" {
			write(w, 400, map[string]string{"error": "order id is required"})
			return
		}
		if len(parts) == 4 && parts[0] == "api" && parts[1] == "v1" && parts[2] == "orders" {
			v, e := queries.NewGetOrder(s.commerce).Handle(r.Context(), parts[3])
			if errors.Is(e, queries.ErrNotFound) {
				write(w, 404, map[string]string{"error": "not found"})
			} else if e != nil {
				write(w, 500, map[string]string{"error": "internal error"})
			} else {
				writeLinked(w, 200, v, linkedResource{"self": {Href: "/api/v1/orders/" + v.ID, Method: http.MethodGet}, "checkout": {Href: "/api/v1/checkouts/" + v.CheckoutID, Method: http.MethodGet}})
			}
			return
		}
		if len(parts) == 4 && parts[0] == "api" && parts[1] == "v1" && parts[2] == "payments" {
			v, e := queries.NewGetPayment(s.commerce).Handle(r.Context(), parts[3])
			if errors.Is(e, queries.ErrNotFound) {
				write(w, 404, map[string]string{"error": "not found"})
			} else if e != nil {
				write(w, 500, map[string]string{"error": "internal error"})
			} else {
				links := linkedResource{"self": {Href: "/api/v1/payments/" + v.ID, Method: http.MethodGet}, "checkout": {Href: "/api/v1/checkouts/" + v.CheckoutID, Method: http.MethodGet}}
				if v.OrderID != nil {
					links["order"] = resourceLink{Href: "/api/v1/orders/" + *v.OrderID, Method: http.MethodGet}
				}
				writeLinked(w, 200, v, links)
			}
			return
		}
		if len(parts) == 5 && parts[0] == "api" && parts[1] == "v1" && parts[2] == "checkouts" && parts[4] == "status" {
			v, e := queries.NewGetWorkflow(s.commerce).Handle(r.Context(), parts[3])
			if errors.Is(e, queries.ErrNotFound) {
				write(w, 404, map[string]string{"error": "not found"})
			} else if e != nil {
				write(w, 500, map[string]string{"error": "internal error"})
			} else {
				writeLinked(w, 200, v, linkedResource{"self": {Href: "/api/v1/checkouts/" + v.CheckoutID + "/status", Method: http.MethodGet}, "checkout": {Href: "/api/v1/checkouts/" + v.CheckoutID, Method: http.MethodGet}})
			}
			return
		}
	}
	if len(parts) >= 4 && parts[0] == "api" && parts[1] == "v1" && parts[2] == "checkouts" && s.items != nil {
		id := parts[3]
		if len(parts) == 5 && parts[4] == "items" && r.Method == http.MethodPost {
			var b struct {
				ProductID   string `json:"product_id"`
				Description string `json:"description"`
				UnitPrice   int64  `json:"unit_price_minor"`
				Quantity    int    `json:"quantity"`
			}
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&b) != nil {
				write(w, 400, map[string]string{"error": "invalid JSON"})
				return
			}
			item, e := s.addItem.Handle(r.Context(), id, b.ProductID, b.Description, b.UnitPrice, b.Quantity)
			if e != nil {
				write(w, 400, map[string]string{"error": e.Error()})
			} else {
				writeLinked(w, 201, item, linkedResource{
					"checkout": {Href: "/api/v1/checkouts/" + id, Method: http.MethodGet},
					"update":   {Href: "/api/v1/checkouts/" + id + "/items/" + item.ID, Method: http.MethodPatch},
					"delete":   {Href: "/api/v1/checkouts/" + id + "/items/" + item.ID, Method: http.MethodDelete},
				})
			}
			return
		}
		if len(parts) == 6 && parts[4] == "items" {
			if r.Method == http.MethodPatch {
				var b struct {
					Quantity int `json:"quantity"`
				}
				if json.NewDecoder(r.Body).Decode(&b) != nil {
					write(w, 400, map[string]string{"error": "invalid JSON"})
					return
				}
				if e := s.updateItem.Handle(r.Context(), id, parts[5], b.Quantity); e != nil {
					write(w, 400, map[string]string{"error": e.Error()})
				} else {
					writeLinked(w, 200, map[string]string{"status": "updated"}, linkedResource{
						"checkout": {Href: "/api/v1/checkouts/" + id, Method: http.MethodGet},
						"update":   {Href: "/api/v1/checkouts/" + id + "/items/" + parts[5], Method: http.MethodPatch},
						"delete":   {Href: "/api/v1/checkouts/" + id + "/items/" + parts[5], Method: http.MethodDelete},
					})
				}
				return
			}
			if r.Method == http.MethodDelete {
				if e := s.removeItem.Handle(r.Context(), id, parts[5]); e != nil {
					write(w, 400, map[string]string{"error": e.Error()})
				} else {
					w.WriteHeader(204)
				}
				return
			}
		}
		if len(parts) == 5 {
			action := strings.TrimSuffix(parts[4], "")
			if r.Method == http.MethodPost && (action == "validate" || action == "confirm" || action == "cancel") {
				var e error
				if action == "confirm" {
					key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
					if len(key) > 255 {
						write(w, 400, map[string]string{"error": "Idempotency-Key must be at most 255 characters"})
						return
					}
					e = s.changeStatus.Handle(r.Context(), id, action, key)
				} else {
					e = s.changeStatus.Handle(r.Context(), id, action, "")
				}
				if e != nil {
					write(w, 409, map[string]string{"error": e.Error()})
				} else {
					v, e := s.get.Handle(r.Context(), id)
					if e != nil {
						write(w, 500, map[string]string{"error": "internal error"})
					} else {
						status := 202
						if action != "confirm" {
							status = 200
						}
						writeLinked(w, status, v, checkoutLinks(v.ID, v.Status))
					}
				}
				return
			}
		}
	}
	if r.URL.Path == "/api/v1/checkouts" && r.Method == http.MethodGet {
		limit := 20
		if raw := r.URL.Query().Get("limit"); raw != "" {
			parsed, err := strconv.Atoi(raw)
			if err != nil {
				write(w, http.StatusBadRequest, map[string]string{"error": "limit must be an integer"})
				return
			}
			limit = parsed
		}
		offset := 0
		if raw := r.URL.Query().Get("offset"); raw != "" {
			parsed, err := strconv.Atoi(raw)
			if err != nil {
				write(w, http.StatusBadRequest, map[string]string{"error": "offset must be an integer"})
				return
			}
			offset = parsed
		}
		rows, e := s.list.Handle(r.Context(), limit, offset)
		if e != nil {
			write(w, 400, map[string]string{"error": e.Error()})
			return
		}
		linkedRows := make([]any, 0, len(rows))
		for _, row := range rows {
			resource, err := withLinks(row, checkoutLinks(row.ID, row.Status))
			if err != nil {
				write(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
				return
			}
			linkedRows = append(linkedRows, resource)
		}
		write(w, 200, linkedRows)
		return
	}
	const prefix = "/api/v1/checkouts/"
	if r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, prefix) {
		id := strings.TrimPrefix(r.URL.Path, prefix)
		if id != "" && !strings.Contains(id, "/") {
			v, e := s.get.Handle(r.Context(), id)
			if errors.Is(e, queries.ErrNotFound) {
				write(w, 404, map[string]string{"error": "not found"})
			} else if e != nil {
				write(w, 500, map[string]string{"error": "internal error"})
			} else {
				writeLinked(w, 200, v, checkoutLinks(v.ID, v.Status))
			}
			return
		}
	}
	write(w, 404, map[string]string{"error": "not found"})
}
func write(w http.ResponseWriter, status int, v any) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
