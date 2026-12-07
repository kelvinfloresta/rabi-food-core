---
paths:
  - "api/features/*/gateway/**"
  - "api/libs/database/**"
---

# Database access

## Context
- `context.Context` is the first parameter of every gateway method; pass `ctx` as is to every query, reads and writes.
- Time limits are global, never per query: the request deadline (`middlewares.Deadline`) and the pool's `statement_timeout`, both from `config`. Never detach a query with `context.WithoutCancel`: it drops the deadline too. A canceled write leaves nothing half-done, since one statement or one transaction is atomic.

## Filters and patches
- Filter struct fields never use pointers: the zero value means "no filter" (`""`, `time.Time{}`). Optional booleans use `filter.Bool` from `libs/database/filter`.
- `PatchValues` fields are pointers: `nil` means "do not update". This is the only place pointers are used for optionality.

## Time
- Date columns are `TIMESTAMPTZ`; gateways write `time.Now().UTC()`.
- `PgxAdapter` registers a `TimestamptzCodec{ScanLocation: time.UTC}` in `AfterConnect`, so everything read comes back in UTC regardless of the server timezone. Never change `time.Local` — it is process-global state.
- Timezone-dependent business rules (delivery dates, cutoff, cron) use `time.LoadLocation` + `.In(loc)` explicitly.

## Migrations
- Files in `libs/database/migrations/` with goose annotations, embedded in the `migrate` binary (`cmd/migrate`); the API server never runs them. Locally `task migrate`; how they run and roll back on AWS is in `.claude/rules/infra.md`.
- Every migration needs a working down step: the AWS rollback uses them, and `libs/database/migrate` tests roll every migration back and forth.
- **Pre-production (current — no real users yet, see `.claude/CLAUDE.md`):** schema changes go straight into the table's `create` migration — no incremental `add_x_to_y` files. Recreate the local DB afterwards: `task db-down && task db && task migrate && task seed`. The AWS database already applied the old version, and `migrate up` never reruns an edited migration: roll it back to version 0 with `db-rollback.yml` (it only holds test data), release, and reseed with `task seed:prod` if needed.
- **After go-live:** never edit an applied migration; every change is a new migration.
- Integration tests apply every migration on a fresh database: a SQL error at test startup means the migration chain is broken for any new environment.

## Analytics views
- `analytics.*` views are the platform dashboards' contract (`infra/terraform/dashboards/`): keep their column names; the analytics integration test runs every dashboard query.
- Output columns are aggregates per tenant, never a person's data (decision 010). A view that carries `user_id` or similar stays internal: `analytics_reader` gets `SELECT` only on the aggregate views, granted by name.
