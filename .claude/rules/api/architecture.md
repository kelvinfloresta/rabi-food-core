---
paths:
  - "api/**"
---

# API architecture

Modular monolith by feature: `api/features/<feature>/{controller,gateway,routes,usecases}`. Follow the layout and naming of an existing feature (e.g. `features/category`).

## Checks
- `task test` (from the repository root, needs Docker) runs every test; `task lint` runs golangci-lint.
- Business rules (pricing, cutoff, billing, tenant isolation) are specified by the integration tests: a rule change comes with a test that fails without it.

## Boundaries
- Business logic lives only in use cases, never in controllers or gateways.
- Imports between features go one way. A wrong-looking direction means wrong modeling: do not hide it behind an interface. Known violation, do not extend it: `payment` and `subscription` import each other.
- Items that must succeed or fail together are one use case whose gateway writes them in one transaction, never a use case called in a loop (each call commits on its own).
- Import another feature's use case as a concrete type; a local interface only when isolated testability is an explicit requirement.
- Register services in `libs/di/new.go` with `do.Provide`. Adapters copy `config` values when built, so the injector is built only after config is final (tests override it in `fixtures/environment.go`).

## Security
Tenant access model (why: `docs/decisions/001-shared-customer-accounts.md`):
- **Customers** use any tenant without membership. Customer routes (catalog, order, subscription, payment) take the tenant from the `X-Tenant-ID` header (`middlewares.RequireSelectedTenant`); the header selects the tenant and authorizes nothing, so their queries are always scoped to the session user.
- **Owners and staff** act through a scoped token: `/auth/tenant/switch` and `refresh-scoped` check membership (`GetMembership`, 403 otherwise) and put `tenant_id` and `tenant_role` in the claims. Signing in alone gives no tenant access; customers never get this token. Tell the two apart with `session.IsTenant()`, not `session.TenantID`.
- Acting as the tenant (changing its data, or reading across its customers, e.g. `GET /tenant/me`) requires `middlewares.RequireTenantMember` and takes the tenant from `app_context.GetSession(ctx)`, never from the header. Any member role passes it; telling owner from staff is a product decision to record in `docs/decisions/` first.
- A route serving both (e.g. `GET /subscription`, `GET /order`) skips `RequireTenantMember` and branches on `session.IsTenant()`: the session tenant, or the header tenant plus the session user.
- User and tenant never come from the request body. SQL uses squirrel placeholders, never string concatenation.

## Routes
- A group's middleware (`app.Group(prefix, mw)`) runs for every path under the prefix, even routes registered outside the group. When a prefix mixes rules (e.g. the subscription webhook, called without a tenant), put the middleware on each route.

## Handlers
- First set `logger.GetWideEvent(uctx).Event = "<verb>-<entity>"`, so parse and validation failures are logged under it; then parse, `validator.V.Struct(data)`, and call the use case. Some handlers set it late and most read handlers miss it: fix them when touching them.
- A body parse error becomes `fmt.Errorf("%w: %w", errs.ErrInvalidBody, err)` (400). Never `ctx.JSON(err)`: it answers an error as a success.
