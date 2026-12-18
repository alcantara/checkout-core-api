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

The API requires `DB_URL`. It creates the current schema on startup. `GET /health` checks process health and `GET /ready` currently reports process readiness. API routes use `/api/v1`.

## Verify

```powershell
go test ./...
go vet ./...
go build ./...
```

## Current scope

Checkout persistence supports SQLite and PostgreSQL through `database/sql`. Checkout confirmation is accepted asynchronously. The worker uses a mock authorization result and creates an order from the checkout item snapshot. Delivery uses a PostgreSQL-backed outbox/inbox schema and at-least-once processing.

Order and payment read endpoints, a complete workflow status projection, compensation/reconciliation for external payment providers, full OpenAPI coverage and a working Swagger UI remain to be implemented. The payment provider is a mock and this is not production payment processing.
