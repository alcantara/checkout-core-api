-- name: CreateCheckout :exec
INSERT INTO checkouts (id, currency, status, created_at) VALUES ($1, $2, $3, $4);

-- name: GetCheckout :one
SELECT id, currency, status, created_at FROM checkouts WHERE id = $1;

-- name: ListCheckouts :many
SELECT id, currency, status, created_at FROM checkouts ORDER BY created_at DESC, id LIMIT $1 OFFSET $2;
