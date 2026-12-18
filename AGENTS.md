# checkout-core-api

## 1. Project Overview

`checkout-core-api` is a production-oriented Checkout Core API built with Go.

The project uses Command Query Responsibility Segregation (CQRS) as its primary application architecture.

Its purpose is to manage checkout sessions, validate purchases, calculate totals, coordinate payment operations, and create orders.

### Engineering Objectives

- Maintainable architecture.
- Strong separation of concerns.
- Explicit business rules.
- Reliable data consistency.
- Asynchronous processing where appropriate.
- High-quality Go code.
- Comprehensive testing.
- Clear API contracts.
- Reproducible deployment.

Prioritize correctness, simplicity, and maintainability over unnecessary complexity.

## 2. Technology Stack

Use the following stack:

| Component           | Technology             |
| ------------------- | ---------------------- |
| Language            | Go                     |
| HTTP Router         | Chi                    |
| Architecture        | CQRS                   |
| Architectural Style | Hexagonal Architecture |
| Communication       | Event-Driven           |
| Workflow            | Saga Orchestration     |
| Database            | PostgreSQL             |
| Database Driver     | pgx                    |
| SQL Generation      | sqlc                   |
| Migrations          | golang-migrate         |
| API Specification   | OpenAPI 3.x            |
| API Documentation   | Swagger UI             |
| Logging             | log/slog               |
| Observability       | OpenTelemetry          |
| Testing             | Go testing             |
| Containerization    | Docker                 |
| Deployment          | Render                 |
| CI                  | GitHub Actions         |

Use the standard library whenever it provides a suitable solution.

Do not introduce dependencies without a clear technical justification.

## 3. Architectural Principles

The project must follow:

- CQRS.
- Hexagonal Architecture.
- Domain-Driven Design principles where useful.
- Event-Driven Architecture for asynchronous workflows.
- Saga Orchestration for multi-step business processes.
- Transactional Outbox for reliable event publication.
- Inbox Pattern for message deduplication.
- Dependency Inversion.
- Explicit dependency injection.

### Important Architectural Decisions

CQRS is mandatory.

Commands and Queries must have separate application handlers, responsibilities, and persistence interfaces.

The initial implementation must use one PostgreSQL database.

The write model and read model must be logically separated, not necessarily physically separated.

Do not introduce separate databases, read replicas, or message brokers without a demonstrated requirement.

Event Sourcing is explicitly excluded.

Do not confuse Domain Events with Event Sourcing.

The system must persist current business state in PostgreSQL.

## 4. CQRS Architecture

### 4.1 Command Side

The Command Side handles operations that modify business state.

Examples:

- CreateCheckout.
- AddCheckoutItem.
- UpdateCheckoutItem.
- RemoveCheckoutItem.
- ValidateCheckout.
- ConfirmCheckout.
- CancelCheckout.
- CreateOrder.
- RequestPayment.
- CancelPayment.

Each command must have a dedicated application handler.

Command handlers are responsible for:

1. Receiving the command.
2. Validating command input.
3. Loading the required domain state.
4. Applying domain rules.
5. Persisting state changes.
6. Recording relevant domain events.
7. Persisting events to the Outbox when publication is required.
8. Returning the operation result.

Command handlers must not contain HTTP-specific logic.

Commands must not be implemented as arbitrary database updates that bypass domain invariants.

### 4.2 Query Side

The Query Side retrieves application data without modifying business state.

Examples:

- GetCheckout.
- GetCheckoutDetails.
- GetCheckoutStatus.
- ListCheckouts.
- GetOrder.
- GetOrderDetails.
- GetPaymentStatus.

Each query must have a dedicated application handler.

Query handlers are responsible for:

1. Receiving the query.
2. Calling the appropriate read repository.
3. Retrieving the required data.
4. Returning an appropriate read DTO.

Query handlers must not mutate domain state.

Do not load full domain aggregates for simple read operations when a dedicated projection is sufficient.

### 4.3 Command and Query Separation

Maintain separate persistence contracts.

Examples:

- CheckoutCommandRepository.
- CheckoutQueryRepository.
- OrderCommandRepository.
- OrderQueryRepository.

Command repositories manage persistence required for state changes.

Query repositories perform read-oriented SQL operations and return DTOs.

Do not share one generic repository interface for both responsibilities.

Do not introduce a generic Command Bus or Query Bus by default.

Prefer explicit, strongly typed handlers and constructor-based dependency injection.

Introduce dispatch abstractions only when real complexity justifies them.

## 5. Database Strategy

Use PostgreSQL as the initial database for both Command and Query operations.

Requirements:

- Explicit SQL queries.
- pgx for database connectivity.
- sqlc for generated database code.
- Versioned SQL migrations.
- Foreign keys.
- Unique constraints.
- Appropriate indexes.
- Transaction management.
- Connection pooling.
- UTC timestamps.
- UUID identifiers.

The initial Query Side may use optimized SQL projections over the same PostgreSQL tables.

Keep read models separate from domain aggregates.

### Read Model Rules

- Use dedicated read DTOs.
- Use explicit SELECT queries.
- Select only required columns.
- Support pagination where necessary.
- Avoid unnecessary joins.
- Optimize queries based on actual access patterns.

If asynchronous projections are introduced, document their consistency guarantees and propagation behavior.

Do not assume that every read model requires its own database table.

## 6. Domain and Business Modules

Organize the business domain around explicit modules.

### Checkout Module

Responsibilities:

- Create checkout.
- Manage checkout items.
- Validate quantities.
- Calculate totals.
- Validate checkout.
- Confirm checkout.
- Cancel checkout.
- Expire checkout.

Checkout states must be explicit and transitions must be validated.

Initial states:

- pending
- validated
- processing
- completed
- cancelled
- expired

### Order Module

Responsibilities:

- Create orders.
- Preserve purchase snapshots.
- Retrieve order information.
- Track order status.

Orders must preserve the product description, unit price, quantity, currency, and totals agreed upon during purchase.

### Payment Module

Responsibilities:

- Define payment states.
- Coordinate payment requests.
- Process payment results.
- Integrate with external payment providers.

Use a small payment provider interface.

Implement a mock payment provider for the initial version.

Never store raw card numbers or CVV values.

### Workflow Module

Responsibilities:

- Coordinate checkout workflows.
- Manage Saga state.
- Process asynchronous transitions.
- Handle failures and retries.
- Define compensation operations where appropriate.

Do not place all checkout business logic inside the Saga Orchestrator.

Domain modules remain responsible for their own invariants.

## 7. Event-Driven Architecture

Use events for meaningful business transitions and asynchronous communication.

Examples:

- CheckoutCreated.
- CheckoutValidated.
- CheckoutConfirmationRequested.
- PaymentRequested.
- PaymentAuthorized.
- PaymentFailed.
- OrderCreated.
- CheckoutCompleted.
- CheckoutCancelled.

### Event Requirements

Each event must have:

- Unique event ID.
- Event type.
- Event version.
- Aggregate identifier.
- Occurrence timestamp.
- Payload.
- Correlation ID.
- Causation ID where applicable.

Events must represent facts that have already occurred.

Do not use events as an excuse to create unnecessary abstractions.

### Event Publication

Use Transactional Outbox.

Requirements:

1. Persist business state and Outbox event in the same database transaction.
2. Never publish an event before its transaction commits.
3. Implement a worker that dispatches pending events.
4. Track delivery attempts.
5. Apply retry with exponential backoff.
6. Handle poison messages.
7. Maintain observability for failed events.

The initial implementation may use PostgreSQL as the event transport.

Do not introduce Kafka, RabbitMQ, or NATS in the MVP.

### Event Consumption

Use the Inbox Pattern where durable consumer deduplication is required.

Requirements:

- Track processed event IDs.
- Enforce consumer-level uniqueness.
- Handle duplicate delivery safely.
- Preserve event correlation.
- Apply transaction boundaries around consumer processing.

Assume at-least-once delivery.

Never assume exactly-once delivery.

## 8. Saga Orchestration

Use an explicit Saga Orchestrator for workflows involving multiple operations that cannot participate in one ACID transaction.

The checkout confirmation workflow should coordinate:

1. Checkout validation.
2. Payment request.
3. Payment result.
4. Order creation.
5. Checkout completion.

Requirements:

- Persist workflow state.
- Handle asynchronous results.
- Support retries.
- Handle timeouts.
- Implement failure transitions.
- Define compensation where required.
- Preserve correlation identifiers.

Never keep a database transaction open while making an external network request.

External payment operations must be idempotent.

If payment succeeds but order creation fails, implement a recoverable workflow and the appropriate compensation or reconciliation mechanism.

Do not claim distributed atomicity.

## 9. Idempotency and Concurrency

Idempotency is mandatory for critical operations.

Especially:

- Checkout confirmation.
- Payment requests.
- Order creation.
- Event consumption.

Use database constraints as the final protection against duplicate operations.

Requirements:

- Persist idempotency keys.
- Associate keys with operation scope.
- Validate request identity.
- Prevent duplicate orders.
- Handle concurrent confirmation.
- Use appropriate locking or optimistic concurrency control.
- Return consistent results for repeated requests.

A reused idempotency key with a different request payload must be rejected.

## 10. Hexagonal Architecture

Separate business rules from external technical details.

### Domain

Contains:

- Entities.
- Value objects.
- Domain services where appropriate.
- Domain events.
- Business invariants.

Must not depend on HTTP, PostgreSQL, external providers, or generated sqlc code.

### Application

Contains:

- Command handlers.
- Query handlers.
- Use cases.
- Application ports.
- Transaction orchestration.
- Workflow coordination.

### Adapters

Contains:

- HTTP handlers.
- PostgreSQL implementations.
- Payment provider implementations.
- Outbox and Inbox implementations.
- External integration adapters.

### Dependency Rules

- Domain must remain independent.
- Application depends on domain abstractions.
- Infrastructure implements application ports.
- HTTP adapters invoke application handlers.
- Generated persistence code must not leak into domain models.

Avoid unnecessary interfaces and abstractions.

## 11. Project Structure

Use this initial structure:

```text
checkout-core-api/
│
├── cmd/
│   ├── api/
│   │   └── main.go
│   └── worker/
│       └── main.go
│
├── internal/
│   ├── checkout/
│   │   ├── domain/
│   │   ├── application/
│   │   │   ├── commands/
│   │   │   └── queries/
│   │   └── adapters/
│   │       ├── http/
│   │       └── postgres/
│   │
│   ├── order/
│   │   ├── domain/
│   │   ├── application/
│   │   │   ├── commands/
│   │   │   └── queries/
│   │   └── adapters/
│   │       └── postgres/
│   │
│   ├── payment/
│   │   ├── domain/
│   │   ├── application/
│   │   │   ├── commands/
│   │   │   └── queries/
│   │   └── adapters/
│   │
│   ├── workflow/
│   │   └── checkout/
│   │
│   ├── messaging/
│   │   ├── events/
│   │   ├── outbox/
│   │   ├── inbox/
│   │   └── dispatcher/
│   │
│   └── platform/
│       ├── config/
│       ├── database/
│       ├── http/
│       ├── logger/
│       └── observability/
│
├── migrations/
├── queries/
├── api/
│   └── openapi.yaml
│
├── tests/
│   └── integration/
│
├── .github/
│   └── workflows/
│
├── Dockerfile
├── docker-compose.yml
├── Makefile
├── sqlc.yaml
├── .env.example
├── AGENTS.md
├── CHANGELOG.md
├── README.md
└── go.mod
```

Adapt the structure as the project evolves.

Do not create packages without meaningful responsibilities.

Avoid oversized files and excessive fragmentation.

## 12. Go Coding Standards

- Follow idiomatic Go.
- Prefer the standard library.
- Use explicit error handling.
- Keep functions focused.
- Use meaningful names.
- Avoid unnecessary global state.
- Use constructor-based dependency injection.
- Propagate context.Context across I/O boundaries.
- Avoid hidden side effects.
- Keep exported APIs minimal.
- Document exported identifiers where appropriate.
- Avoid premature optimization.
- Avoid unnecessary reflection and generics.

Never silently ignore errors.

Never use panic for ordinary business errors.

Never use floating-point arithmetic for money.

Use integer minor currency units or an exact decimal representation, with explicit currency.

## 13. REST API

Use `/api/v1`.

Initial endpoints:

| Method | Endpoint                         |
| ------ | -------------------------------- |
| POST   | `/checkouts`                     |
| GET    | `/checkouts/{id}`                |
| GET    | `/checkouts`                     |
| POST   | `/checkouts/{id}/items`          |
| PATCH  | `/checkouts/{id}/items/{itemId}` |
| DELETE | `/checkouts/{id}/items/{itemId}` |
| POST   | `/checkouts/{id}/validate`       |
| POST   | `/checkouts/{id}/confirm`        |
| POST   | `/checkouts/{id}/cancel`         |
| GET    | `/orders/{id}`                   |
| GET    | `/payments/{id}`                 |
| GET    | `/health`                        |
| GET    | `/ready`                         |

### API Rules

- HTTP handlers must remain thin.
- Commands invoke Command Handlers.
- Queries invoke Query Handlers.
- Use consistent JSON responses.
- Use correct HTTP status codes.
- Validate untrusted input.
- Centralize HTTP error mapping.
- Propagate request context.
- Implement request IDs.
- Configure reasonable timeouts.
- Use pagination when required.

For asynchronous checkout confirmation, return HTTP 202 when processing has been accepted but not completed.

Provide an operation or checkout identifier that clients can use to retrieve the current status.

Do not report a checkout as completed before the workflow actually completes.

## 14. OpenAPI and Swagger

Use OpenAPI 3.x as the single source of truth for the public API contract.

Maintain:

`api/openapi.yaml`

Requirements:

- Document all public endpoints.
- Define request schemas.
- Define response schemas.
- Document error responses.
- Document HTTP status codes.
- Define reusable schemas.
- Document asynchronous operation status.
- Validate the OpenAPI specification in CI.
- Serve Swagger UI at `/swagger`.

Keep API documentation synchronized with implementation.

Do not maintain competing API specifications.

Do not generate a Swagger 2.0 specification when the project contract is OpenAPI 3.x.

## 15. Database and Transaction Management

Initial PostgreSQL tables may include:

- checkouts
- checkout_items
- orders
- order_items
- payments
- idempotency_keys
- outbox_events
- inbox_messages
- checkout_workflows

Create only the tables required by implemented functionality.

Requirements:

- Explicit SQL.
- sqlc-generated code.
- Versioned migrations.
- Database constraints.
- Proper transaction boundaries.
- Connection pooling.
- Safe rollback.
- Appropriate indexes.

The Command Side owns state mutations.

The Query Side owns read-oriented SQL and DTO mapping.

Keep generated sqlc files untouched manually.

Regenerate them from source queries and configuration.

## 16. Testing Strategy

Write tests alongside implementation.

### Unit Tests

Test:

- Domain invariants.
- Checkout state transitions.
- Monetary calculations.
- Command handlers.
- Query handlers.
- Saga transitions.
- Event handlers.
- Idempotency behavior.

### Integration Tests

Test:

- PostgreSQL repositories.
- Database constraints.
- Transaction rollback.
- Outbox persistence.
- Inbox deduplication.
- Concurrent confirmation.
- Workflow recovery.
- Retry behavior.

Use a real PostgreSQL instance for database integration tests.

### HTTP Tests

Test:

- Routes.
- Input validation.
- Response contracts.
- HTTP status codes.
- Error handling.
- Middleware.

### Reliability Tests

Test:

- Duplicate commands.
- Duplicate events.
- Payment failures.
- Worker interruption.
- Event redelivery.
- Concurrent operations.
- Partial workflow failure.

Do not claim a test passes unless it has actually been executed successfully.

## 17. Observability

Use structured logging with log/slog.

Include relevant identifiers:

- request_id
- correlation_id
- causation_id
- checkout_id
- order_id
- payment_id
- event_id

Do not log sensitive payment information or credentials.

Introduce OpenTelemetry for traces and metrics where it provides operational value.

Ensure asynchronous operations can be traced across API and worker processes.

## 18. Docker and Render

Deployment platform: Render.

Requirements:

- Docker-compatible API.
- Docker-compatible worker.
- PostgreSQL connection through DATABASE_URL.
- HTTP port through PORT.
- Bind HTTP server to 0.0.0.0.
- Graceful shutdown.
- Explicit migration workflow.
- Safe environment configuration.
- Health checks.
- Readiness checks.
- Production logging.

Do not deploy or modify production resources without explicit authorization.

Never commit secrets.

## 19. Configuration

Maintain `.env.example`.

Centralize configuration.

Validate required values during startup.

Use environment variables for:

- Application environment.
- HTTP port.
- Database connection.
- Log level.
- Database pool settings.
- Worker settings.
- Retry configuration.
- External provider settings when applicable.

Fail fast on invalid configuration.

Do not hardcode production credentials.

## 20. Development Workflow

Work incrementally.

Before making changes:

1. Read AGENTS.md.
2. Read README.md.
3. Inspect the repository.
4. Understand the existing architecture.
5. Check Git status.
6. Identify the affected modules.
7. Define a minimal implementation plan.
8. Identify the necessary tests.

During implementation:

- Preserve existing functionality.
- Keep changes scoped.
- Follow architectural boundaries.
- Avoid unnecessary dependencies.
- Avoid generating large amounts of speculative code.
- Update documentation when behavior changes.

After implementation:

1. Format Go code.
2. Regenerate generated files if necessary.
3. Run static analysis.
4. Run relevant unit tests.
5. Run integration tests where possible.
6. Run the complete test suite.
7. Run the build.
8. Review the Git diff.
9. Commit the completed feature.

Never overwrite unrelated user changes.

Never stage unrelated modifications.

## 21. Git Commit Workflow

Use incremental commits similar to release milestones.

### Initial Baseline

First, implement a functional API and worker foundation.

Validate the baseline.

Create:

`chore: initialize functional project baseline`

### Feature Commits

Every completed feature must have its own commit.

Examples:

- `feat: add cqrs application structure`
- `feat: implement checkout command handlers`
- `feat: add checkout query handlers`
- `feat: implement PostgreSQL repositories`
- `feat: add transactional outbox`
- `feat: implement inbox deduplication`
- `feat: add checkout saga orchestration`
- `feat: implement payment coordination`
- `test: add checkout integration coverage`
- `docs: add OpenAPI specification`
- `ci: configure automated quality checks`

Use conventional commit prefixes:

- feat
- fix
- refactor
- test
- docs
- chore
- ci

Requirements:

- One meaningful commit per completed feature.
- Validate before committing.
- Never commit broken functionality.
- Do not combine unrelated features.
- Do not create artificial commits.
- Do not rewrite existing commits without authorization.
- Preserve unrelated pre-existing user changes.

At project completion, ensure all project changes are committed and the working tree is clean, unless unrelated pre-existing changes require user intervention.

## 22. Versioning and Release Management

Use Semantic Versioning:

`MAJOR.MINOR.PATCH`

Maintain `CHANGELOG.md`.

Before a release:

- Run the complete test suite.
- Run static analysis.
- Verify the application build.
- Validate migrations.
- Validate OpenAPI.
- Verify Docker builds.
- Review configuration.
- Verify deployment readiness.
- Ensure intended changes are committed.

Never publish an unverified release.

## 23. Explicit Architectural Restrictions

Do not introduce these technologies or patterns without demonstrated requirements:

- Microservices.
- Event Sourcing.
- CQRS with separate databases.
- Kafka.
- RabbitMQ.
- NATS JetStream.
- Redis.
- Kubernetes.
- Distributed transactions.
- Generic repository frameworks.
- Generic command/query buses.
- Complex dependency injection frameworks.
- Premature caching.
- Unnecessary background workers.

CQRS must not become an excuse for unnecessary abstractions.

Event-driven communication must be used for meaningful asynchronous workflows, not every internal method call.

## 24. Definition of Done

A feature is complete only when:

- The required behavior is implemented.
- Commands and queries preserve their responsibilities.
- Architecture boundaries are respected.
- Business invariants are enforced.
- Error handling is implemented.
- Relevant tests pass.
- Formatting passes.
- Static analysis passes.
- Build succeeds.
- Documentation is updated where needed.
- The feature has an appropriate Git commit.

The project is complete only when:

- The API and worker build.
- The test suite passes.
- Database migrations are verified.
- CQRS boundaries are maintained.
- Event processing is reliable.
- Idempotency is tested.
- OpenAPI validates.
- Swagger UI works.
- Docker builds succeed.
- Render configuration is ready.
- All intended changes are committed.

## 25. Final Engineering Principle

Build a reliable, maintainable, and explicit CQRS-based checkout system.

Prioritize:

1. Correct business behavior.
2. Command and Query separation.
3. Data integrity.
4. Transactional consistency.
5. Reliable asynchronous workflows.
6. Idempotency.
7. Idiomatic Go.
8. Testability.
9. Simplicity.
10. Maintainability.

Do not optimize for the number of packages, technologies, abstractions, or design patterns.

Optimize for engineering quality.
