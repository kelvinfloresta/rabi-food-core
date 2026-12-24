# Rabi Food Core

Multi-tenant food delivery platform built around **recurring subscriptions**: a Go modular monolith, a React storefront and the AWS infrastructure to run them.

Customers subscribe to products from local businesses, choose the weekly delivery days and prepay a number of cycles. The API prices the plan, tracks payments and schedules the deliveries.

[![Go Version](https://img.shields.io/badge/Go-1.26-blue.svg)](https://golang.org/)

> **Status:** in active development. The external payment provider integration is not implemented yet; orders are confirmed through an internal endpoint.

## Engineering Highlights

- **Idempotent payment confirmation.** The status change is a conditional update (`pending` → `paid`), so a retry with the same external payment ID succeeds without side effects, and a different ID returns a conflict. A unique constraint backs it at the database level. See [`confirm_payment.go`](api/features/order/usecases/confirm_payment.go).
- **Safe-to-rerun delivery scheduling.** A daily cron job creates the next day's deliveries in batches, using `ON CONFLICT DO NOTHING` over a unique `(subscription_id, scheduled_date)`. See [`pgx_create_delivery.go`](api/features/subscription/gateway/pgx_create_delivery.go).
- **Weekday bitmask.** Delivery days are stored as a bitmask, so finding the subscriptions due on a given day is a single filter. See [`weekday_bit.go`](api/features/subscription/gateway/weekday_bit.go).
- **Volume and commitment discounts.** Pricing is a pure function that combines quantity and cycle discounts, covered by unit tests. See [`build_subscription_pricing.go`](api/features/subscription/usecases/build_subscription_pricing.go).
- **Wide events.** Each request or cron run emits one structured log line with its business context (tenant, order, payment, latency, error code), using pooled objects. See [`wide_event.go`](api/libs/logger/wide_event.go).
- **Integration tests on real Postgres.** Every feature is tested through its use cases or HTTP API with `testify` and `httpexpect`.

## Stack

- **Runtime**: Go 1.26
- **HTTP**: Fiber v2
- **Database**: PostgreSQL via pgx/v5
- **Auth**: GoTrue (Supabase)
- **DI**: samber/do
- **Logs**: zerolog (Wide Event pattern)
- **Validation**: go-playground/validator
- **Jobs**: robfig/cron
- **Tests**: testify suite + httpexpect
- **Web**: React 19, React Router 7 (SSR), TypeScript, Tailwind CSS
- **Infrastructure**: Terraform, AWS (ECS, RDS, ECR), GitHub Actions
- **Observability**: Prometheus + Grafana + Loki + Alloy

## Architecture

Feature-based Modular Monolith. Each domain is self-contained with its own controller, gateway, use cases, and routes. Dependencies between features are unidirectional and intentional — never circular.

## Project Structure

```
rabi-food-core/
├── api/                        # Go application
│   ├── config/
│   ├── app_context/            # Session (UserSession)
│   ├── domain/                 # Shared types (auth/role, payment_status)
│   ├── features/               # Business modules (auth, category, order, product, subscription, tenant)
│   │   └── [feature]/
│   │       ├── controller/     # HTTP handlers (fiber_*.go)
│   │       ├── gateway/        # Data access (interface.go + pgx_*.go)
│   │       ├── model/
│   │       ├── routes/
│   │       └── usecases/       # Business logic + integration_test.go
│   ├── fixtures/               # Integration test helpers
│   └── libs/
│       ├── cron/               # Scheduled jobs
│       ├── database/           # PgxAdapter, migrations, pagination
│       ├── di/                 # Dependency injection wiring
│       ├── errs/               # Domain errors per feature
│       ├── http/               # FiberAdapter + middlewares
│       ├── logger/             # Wide Event pattern
│       └── validator/
├── web/                        # React storefront
├── docs/                       # Product context
├── infra/
│   ├── api/                    # Docker Compose for API + GoTrue
│   ├── monitoring/             # Grafana, Prometheus, Loki, Alloy
│   └── terraform/              # AWS infrastructure (ECS, RDS, ECR)
└── Taskfile.yml
```

## Getting Started

### Prerequisites

- [Go](https://go.dev/dl/) 1.26+
- [Docker](https://docs.docker.com/get-docker/) + Docker Compose
- [Node.js](https://nodejs.org/) 22+ (web only)

Install the development tools (Task, golangci-lint, gotestsum, mockery, swag):

```bash
go run setup.go
```

### Running locally

```bash
# Starts Postgres + GoTrue, runs migrations and seed, generates the docs and starts the API
task api

# In another terminal, start the storefront
cd web && npm install && cd ..
task web
```

Both commands load the local settings from `.env.test`.

### Running tests

```bash
task test
```

## Local services

| Service | URL |
|---------|-----|
| API | http://localhost:3000 |
| API Docs (Swagger) | http://localhost:3000/docs |
| GoTrue (auth) | http://localhost:9999 |
| pgAdmin | http://localhost:5050 |
| Metrics (Prometheus) | http://localhost:3000/metrics |
| Web | http://app.localhost:5173 |

## Commands

| Command | Description |
|---------|-------------|
| `task api` | Start the API with database, migrations, seed and docs |
| `task web` | Start web development server |
| `task db` | Start Postgres + GoTrue + pgAdmin (Docker) |
| `task db-down` | Stop and remove containers |
| `task test` | Run integration tests in Docker |
| `task seed` | Run migrations and apply seed data |
| `task migrate` | Run pending migrations |
| `task migrate-status` | Show migration status |
| `task migrate-down` | Rollback last migration |
| `task lint` | Run golangci-lint |
| `task docs` | Generate Swagger docs |
| `task mockgen` | Generate mocks |
| `task logs` | Tail API container logs |
| `task clean_docker` | Prune all Docker resources |

## Deployment

Deployed to AWS ECS via GitHub Actions on every GitHub Release. The pipeline runs tests, builds and pushes a Docker image to ECR, runs database migrations, then updates the ECS service.

Pull requests run the test suite, `golangci-lint` and `gosec`.
