---
paths:
  - "infra/**"
  - ".github/**"
---

# Infrastructure

"Production" below (workflows, resource names, `seed:prod`) is the AWS environment. It is not live yet: it exists to rehearse deploys, migrations and load tests, holds only test data and has no real users (see `.claude/CLAUDE.md`).

## Checks
- `task validate_alloy` for `infra/monitoring/config.alloy`; `terraform fmt -check` and `terraform validate` in `infra/terraform`.
- Terraform is applied by hand (`task tf:apply`), never by CI; prepare changes and let the user run `plan`/`apply`.

## Logs and metrics
- One Alloy config, `infra/monitoring/config.alloy`, runs in production (ECS sidecar) and in the local test (`task observe`). Differences go in environment variables, never in a second config: what is tested locally is what runs in production.
- Alloy reads the files where Docker keeps each container's stdout, never the Docker API: the API only lists running containers, so one that crashed between two polls was never read. The files outlive the container and buffer lines while Alloy restarts. Do not switch to pushing lines (log driver to Alloy): a stopped receiver then drops lines or blocks the API's stdout.
- Containers whose logs matter log to Docker (`json-file` with the `labels` option that carries the service name — `local.docker_log_configuration` in ECS, `logging` in compose; without it Alloy drops the line), depend on `alloy` with condition `START` (it starts first and stops last; never `HEALTHY`, which would let a broken Alloy keep the API down) and are listed in Alloy's `LOG_SERVICES`. Do not give them `awslogs`: CloudWatch is only for what Alloy cannot read (Alloy itself, the one-shot `gotrue-migration`).
- People's data never leaves for Grafana Cloud (decision 010): a service whose lines carry e-mails, user ids or IPs gets a masking `stage.match` in `loki.process`, as GoTrue has; test new patterns against sample lines with `loki.echo` first.
- Accepted overlap: while a deploy runs the old and new task side by side on one instance, both Alloys ship both tasks' lines and share `/var/lib/alloy`. Loki drops exact duplicates; the bytes are still billed. Moving Alloy to one daemon per instance would end it.
- Besides `service` and `env`, only `level` becomes a Loki label. Request fields stay in the JSON line and are parsed at query time — a new label multiplies the index.
- The ECS instances use standard CPU credits (`credit_specification` in the launch template): out of credits they drop to the baseline instead of billing the surplus. A load test or a traffic spike shows up as throttling, never as a bill.
- Keep the Alloy image version the same in `infra/terraform/ecs.tf`, `infra/monitoring/docker-compose.yaml` and `Taskfile.yml`.

## Platform dashboards
- Grafana Cloud reaches the private database through the `pdc-agent` container; never make RDS public or open its security group to reach it.
- Dashboards live in `infra/terraform/dashboards/*.json` and query the `analytics` views only, with plain SQL (no Grafana macros): the analytics integration test runs each query as `analytics_reader`.
- The `grafana_reader` login is created by `migrate up` (`libs/database/migrate`) from the `rabi-food/grafana-reader-password` secret, which the migrate task receives; no password goes in a migration. Its `CONNECTION LIMIT` and the data source's `maxOpenConns` (`grafana.tf`) move together: the pool must stay below the limit, or panels fail at random.

## Database changes in production
- CI never connects to the database: `deploy.yml` snapshots RDS (`rabi-food-pre-<tag>`), then runs `migrate up` as a one-off ECS task (`rabi-food-migrate`, `migrate.tf`) from the release's image, in the API's subnets and security group, and fails unless it exits 0. Its log is in CloudWatch (`/ecs/rabi-food-migrate`).
- Rolling back: `db-rollback.yml` (manual) runs `migrate down-to <version>`. When a down step cannot undo a change, restore the release's snapshot to a new instance and point the API at it.
- `task seed:prod` loads the demo data through the same task, for load tests only.
- A change to `migrate.tf` or its log group must be applied before the release that needs it: the task fails to start without them.
- What the CI user needs for this (today it has `AdministratorAccess`, which covers it; keep the list if that is ever narrowed): `rds:CreateDBSnapshot`, `rds:DescribeDBSnapshots`, `ecs:DescribeTaskDefinition`, `ecs:RegisterTaskDefinition`, `ecs:RunTask`, `ecs:StopTask`, `ecs:DescribeTasks`, `ecs:DescribeServices`, `iam:PassRole` on the execution role, `logs:GetLogEvents` on `/ecs/rabi-food-migrate`.
- Release snapshots are manual and never expire: delete old `rabi-food-pre-*` snapshots by hand (each one is billed storage).

## ECS task definition
- Releases register a new revision from the live one and edit `containerDefinitions[0]` (`.github/workflows/deploy.yml`): `api` must stay the first container.
- `ignore_changes = [container_definitions]`: a changed container definition only takes effect with `terraform apply -replace=aws_ecs_task_definition.api` (a change to `config.alloy` triggers it through `terraform_data.alloy_config`), and the running service only switches on the next release. Run a release right after the apply.
- Removing a log group or other resource the running revision still uses: use a `removed` block with `destroy = false`, never a plain delete — the old revision keeps running until the next release.
- A new secret in a container needs its ARN in the execution role's `secretsmanager:GetSecretValue` policy (`iam.tf`), or the task fails to start.
