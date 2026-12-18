package http

import (
	"checkout-core-api/internal/checkout/application/commands"
	"checkout-core-api/internal/checkout/application/queries"
	"checkout-core-api/internal/checkout/domain"
	"encoding/json"
	"errors"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"net/http"
	"strconv"
	"strings"
)

type Server struct {
	create *commands.CreateCheckout
	get    *queries.GetCheckout
	list   *queries.ListCheckouts
	items  commands.ItemCommandRepository
	router http.Handler
}

func NewServer(c *commands.CreateCheckout, g *queries.GetCheckout, l *queries.ListCheckouts) *Server {
	itemRepo, _ := c.Repository().(commands.ItemCommandRepository)
	s := &Server{create: c, get: g, list: l, items: itemRepo}
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Handle("/*", http.HandlerFunc(s.serveHTTP))
	s.router = r
	return s
}
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.router.ServeHTTP(w, r) }
func (s *Server) serveHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.URL.Path == "/health" && r.Method == http.MethodGet {
		write(w, 200, map[string]string{"status": "ok"})
		return
	}
	if r.URL.Path == "/ready" && r.Method == http.MethodGet {
		write(w, 200, map[string]string{"status": "ready"})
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
		write(w, 201, c)
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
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
			item, e := domain.NewItem(b.ProductID, b.Description, b.UnitPrice, b.Quantity)
			if e == nil {
				e = s.items.AddItem(r.Context(), id, item)
			}
			if e != nil {
				write(w, 400, map[string]string{"error": e.Error()})
			} else {
				write(w, 201, item)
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
				if e := s.items.UpdateItem(r.Context(), id, parts[5], b.Quantity); e != nil {
					write(w, 400, map[string]string{"error": e.Error()})
				} else {
					write(w, 200, map[string]string{"status": "updated"})
				}
				return
			}
			if r.Method == http.MethodDelete {
				if e := s.items.RemoveItem(r.Context(), id, parts[5]); e != nil {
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
				if e := s.items.ChangeStatus(r.Context(), id, action); e != nil {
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
						write(w, status, v)
					}
				}
				return
			}
		}
	}
	if r.URL.Path == "/api/v1/checkouts" && r.Method == http.MethodGet {
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		if limit == 0 {
			limit = 20
		}
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		rows, e := s.list.Handle(r.Context(), limit, offset)
		if e != nil {
			write(w, 400, map[string]string{"error": e.Error()})
			return
		}
		write(w, 200, rows)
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
				write(w, 200, v)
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
