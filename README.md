# Checkout Core API

Go checkout API organized around command and query responsibilities. The current implementation supports checkout creation, item management, validation, confirmation, cancellation, and an asynchronous mock payment/order worker.

## Run locally

Copy `.env.example` to `.env`, choose one of the following `DB_URL` values, then run the API and worker in separate terminals:

```text
DB_URL=sqlite://checkout.db
DB_URL=postgres://checkout:checkout@localhost:5432/checkout?sslmode=disable
```

```powershell
go run ./cmd/api
go run ./cmd/worker
```

The API and worker require `DB_URL`. PostgreSQL schema changes are applied from the embedded versioned migrations at startup; SQLite uses the local development schema initializer. `GET /health` checks process health and `GET /ready` checks database connectivity. API routes use `/api/v1`.

Swagger UI is available at `/swagger`; its OpenAPI 3 specification is served at `/api/openapi.yaml`. Checkout confirmation accepts an optional `Idempotency-Key` header. Reusing the key with a different checkout request is rejected. Confirmation is asynchronous; clients can poll `/api/v1/checkouts/{id}/status` and retrieve resulting orders and payments from their respective read endpoints.

## Verify

```powershell
go test ./...
go vet ./...
go build ./...
```

## Current scope

Checkout persistence supports SQLite for local development and PostgreSQL for deployment through `database/sql` with the pgx driver. Checkout confirmation is accepted asynchronously. The worker persists an authorization result from the mock payment flow and creates an order from the checkout item snapshot. Delivery uses a database-backed outbox/inbox schema and at-least-once processing. Order, payment, and workflow status queries use dedicated read DTOs. The mock payment flow does not contact a real provider and does not represent production payment processing.
