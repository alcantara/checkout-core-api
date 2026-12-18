# Changelog

## Unreleased

### Added
- Go HTTP API and worker entry points with graceful API shutdown and structured logging.
- Checkout domain, command/query handlers, pagination, item management and lifecycle transitions.
- SQLite and PostgreSQL connection selection through `DB_URL`.
- Checkout, order, payment, workflow, outbox, inbox and idempotency schema initialization.
- Transactional checkout confirmation request and an inbox-deduplicated mock payment/order worker.
- Initial OpenAPI document, Docker files, CI workflow and local configuration template.

### Limitations
- Order and payment query endpoints, full Saga compensation, Swagger UI, and comprehensive API/integration tests are not complete.
