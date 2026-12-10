---
paths:
  - "api/features/*/gateway/**"
  - "api/libs/database/**"
---

# Database access

## Timeouts
- Global: the request deadline (`middlewares.Deadline`) and the pool's `statement_timeout`, both from `config`. A query that needs longer raises `statement_timeout` for itself (`SET LOCAL` in a transaction) and says why in a comment.

## Reading
- Scan straight into the gateway's output (`pgx.RowToStructByName[Output]`, `database.Paginate[Output]`), as in `features/order/gateway`: no intermediate row struct copied field by field.
- A column that can be NULL is a pointer in the output (`*string`, `*time.Time`); never `COALESCE` it to a zero value.
- Each method writes its own query. No helper or interface shared between the pool and a transaction to reuse one.
- Pagination and get-by-ID read only the entity's own row: never join or load related entities (a subscription's deliveries, an order's history). The client asks for them through their own endpoint, only when it needs them.

## Filters and patches
- Filter fields are never pointers: the zero value means "no filter". Optional booleans use `filter.Bool` (`libs/database/filter`).
- `PatchValues` fields are pointers: `nil` means "do not update". Nowhere else are pointers used for optionality.

## Transactions
- Build every query before `Begin`: a query that fails to build then costs no connection and no transaction. Only a query that needs a value an earlier one returns is built after it, with a comment saying so.
- Nothing outside the database runs inside a transaction (no Stripe call, no HTTP).

## Time
- Date columns are `TIMESTAMPTZ`; gateways write `time.Now().UTC()` and read UTC (codec registered in `PgxAdapter`). Never change `time.Local`: it is process-global.
- Timezone-dependent rules (delivery date, cutoff, cron) convert explicitly with `time.LoadLocation` + `.In(loc)`.

## Migrations
- goose files in `libs/database/migrations/`, run by the `migrate` binary (`cmd/migrate`), never by the API. Locally `task migrate`; on AWS see `.claude/rules/infra.md`.
- Every migration has a working down step: the AWS rollback uses it, and `libs/database/migrate` tests roll every migration back and forth.
- Until go-live, a schema change edits the table's `create` migration, with no `add_x_to_y` files. Then recreate the databases: locally `task db-down && task db && task migrate && task seed`; on AWS, only when an environment is up (usually there is none, so there is nothing to roll back): roll back to version 0 with `db-rollback.yml` while the old release still runs, release, and reseed with `task seed:prod` if needed.
- After go-live, never edit an applied migration: every change is a new one.
- A SQL error when tests start means the migration chain is broken: tests apply every migration on a fresh database.
