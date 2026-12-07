---
paths:
  - "api/features/*/gateway/**"
  - "api/libs/database/**"
---

# Database access

## Timeouts
- Global: the request deadline (`middlewares.Deadline`) and the pool's `statement_timeout`, both from `config`. A query that needs longer raises `statement_timeout` for itself (`SET LOCAL` in a transaction) and says why in a comment.

## Filters and patches
- Filter fields are never pointers: the zero value means "no filter". Optional booleans use `filter.Bool` (`libs/database/filter`).
- `PatchValues` fields are pointers: `nil` means "do not update". Nowhere else are pointers used for optionality.

## Time
- Date columns are `TIMESTAMPTZ`; gateways write `time.Now().UTC()` and read UTC (codec registered in `PgxAdapter`). Never change `time.Local`: it is process-global.
- Timezone-dependent rules (delivery date, cutoff, cron) convert explicitly with `time.LoadLocation` + `.In(loc)`.

## Migrations
- goose files in `libs/database/migrations/`, run by the `migrate` binary (`cmd/migrate`), never by the API. Locally `task migrate`; on AWS see `.claude/rules/infra.md`.
- Every migration has a working down step: the AWS rollback uses it, and `libs/database/migrate` tests roll every migration back and forth.
- Until go-live, a schema change edits the table's `create` migration, with no `add_x_to_y` files. Then recreate the databases: locally `task db-down && task db && task migrate && task seed`; on AWS, which only holds test data, roll back to version 0 with `db-rollback.yml`, release, and reseed with `task seed:prod` if needed.
- After go-live, never edit an applied migration: every change is a new one.
- A SQL error when tests start means the migration chain is broken: tests apply every migration on a fresh database.

## Analytics views
- `analytics.*` views are the dashboards' contract (`infra/terraform/dashboards/`): keep their column names; the analytics integration test runs every dashboard query.
- They output aggregates per tenant, never a person's data (decision 010). A view carrying `user_id` stays internal: `analytics_reader` gets `SELECT` only on the aggregate views, by name.
