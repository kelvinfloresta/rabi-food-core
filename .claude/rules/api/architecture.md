---
paths:
  - "api/**"
---

# API architecture

Modular monolith by feature: `api/features/<feature>/{controller,gateway,routes,usecases}`. Follow the layout and naming of an existing feature (e.g. `features/category`).

One file per method, named after it: `gateway/pgx_<method>.go` (`pgx_get_by_checkout_key.go`), `usecases/<method>.go`, `controller/fiber_<method>.go`. Types shared by a layer go in its `interface.go`; never group several methods in one file (no `pgx_subscriptions.go`).

## Method names
- The bare verb is for the feature's main entity (`Create`, `GetByID`, `Paginate`, `Patch`). A method on something subordinate to it carries that concept as a suffix: `GetConfig`, `UpsertConfig`.
- A required criterion goes in the name, so the signature shows what the call cannot do without: `GetByID`, `GetByCheckoutKey`. Never one filter where "the ID or the key" is required and only a runtime error says so.
- An optional criterion is a filter field, never part of the name: `List(ctx, ListFilter{HasDeliveryDays: true})`, not `ListSchedulable`.
- A method of its own only when the filter would get too complex, or would force the generic method to support much more than it does; a comment on it says why it is not a filter.
- A method named after a read (`find`, `get`, `list`) only reads: it returns what it found, or not found. What the state means (pay it, answer it as already done, refuse it) is decided by the caller, where the reader expects the decision.
- A repeated request for an operation that already finished gets the answer of the first one, not an error (a double click, a retry after the webhook): the response describes the state, so it does not claim the work was redone.

## Variable names
- A name carries as much as the reader needs to follow the code where it is used. Where the context already says what a value is, a short name is enough; where following the method takes effort (several results side by side, a value used far from where it was read, a filtered subset), the name says what it holds: `id` for what `Create` returns, `products` for a list of products, `pricing` for the price breakdown, the filter in the name (`premiumCustomers`).
- A review applies this to existing code too: it gives a descriptive name where one is needed, and never swaps a descriptive name for a generic one such as `output` or `result`.
- `Create` returns the ID it created (`(string, error)`), and its handler answers it as plain text. Returning more needs a reason written next to it.

## Checks
- `task test` (from the repository root, needs Docker) runs every test; `task lint` runs golangci-lint.
- Business rules (pricing, cutoff, billing, tenant isolation) are specified by the integration tests: a rule change comes with a test that fails without it.

## Boundaries
- Business logic lives only in use cases, never in controllers or gateways.
- Imports between features go one way. A wrong-looking direction means wrong modeling: do not hide it behind an interface. `payment` imports `subscription`, never the reverse: the Stripe webhook lives in `payment` and passes a confirmed payment to the subscription.
- Items that must succeed or fail together are one use case whose gateway writes them in one transaction, never a use case called in a loop (each call commits on its own).
- Import another feature's use case as a concrete type; a local interface only when isolated testability is an explicit requirement.
- Register services in `libs/di/new.go` with `do.Provide`. Adapters copy `config` values when built, so the injector is built only after config is final (tests override it in `fixtures/environment.go`).

## Domain types
- Data crossing a layer boundary (controller ↔ use case ↔ gateway) is a plain struct without methods, as in Clean Architecture: never an entity or a database row passed through to cheat the boundary. Entities with logic stay inside the layer that applies them.
- A feature's business types (entities, statuses and their rules) live in the feature's root package, `features/<feature>` (package `subscription`), next to the layer folders: no `domain` folder, no package per concept. One file per concept: `item.go` holds `Item`, `ItemStatus` and their rules; the feature's main entity gets the file named after it (`subscription.go`).
- Names carry the concept as a prefix, like the standard library (`http.StatusOK`): `subscription.PaymentStatusPaid`, `subscription.ItemStatusActive`; the main entity's own status is plain `subscription.StatusActive`.
- A domain type exists only for real logic (`Item` validates itself, `Delivery.IsLocked`); a struct that only carries data between the database and a use case is not an entity. Gateways and use cases take and return their own types, named after the method: `<Method>Input`, `<Method>Output`, `<Method>Filter` (`GetByCheckoutKeyOutput`), and a nested one `<Method><Thing>Input`/`Output` (`CreateItemInput`). A rule about one field goes on that field's type.
- One struct serves the database, the domain and the API only while they are literally the same: the same fields, all of them shown (`db` and `json` tags together; JSONB in camelCase, like the API). A struct that needs `json:"-"` to hide a field from the API is a different struct: the API gets its own output with only what it shows, scanned straight from the database.
- The root package never imports the feature's layers (`controller`, `gateway`, `usecases`, `routes`): they import it.
- The type lives in the feature that owns it; another feature imports it from there (the import rules apply). A shared package outside features only for a concept no feature owns (e.g. money) or to break an import cycle.
- No `constants` or `utils` package: a constant goes with what it means. Part of a concept → its file in the feature's root package; detail of one layer (a Stripe timeout) → the file that uses it; fixed only for now (technical debt, e.g. the currency) → behind a function, with a TODO entry.
- Known violations, move them when touching: `api/domain/*` (`tenant`, `auth`, `payment_status`), each into the root package of the feature that owns it.

## Writes
- Change state with a conditional update: the filter carries the state the change requires (`Patch(PatchFilter{ID: id, Status: StatusPendingPayment}, ...)`). No lock, and no loading the whole state just to write a field.
- When nothing changed, read the row to say why, in a `handleNot<Verb>` function: not found, already done the same way (idempotent success, `MarkPaymentIdempotent`), or a conflict. A repeated request (a retry, a webhook sent twice) gets the same answer as the first. Examples: `order/usecases/confirm_payment.go`, `subscription/usecases/attach_external_payment.go`.
- Prefer the generic `Patch` with a filter to a method per transition: the use case owns the rule, the gateway only writes. A dedicated method only when the query cannot be generic; it says why in a comment. When a change seems to need several rows in one transaction, first ask whether the model can keep that state in one row (the subscription carries its own payment, so paying it is one `Patch`).

## Security
Tenant access model (why: `docs/decisions/001-shared-customer-accounts.md`):
- **Customers** use any tenant without membership. Customer routes (catalog, order, subscription, payment) take the tenant from the `X-Tenant-ID` header (`middlewares.RequireSelectedTenant`); the header selects the tenant and authorizes nothing, so their queries are always scoped to the session user.
- **Owners and staff** act through a scoped token: `/auth/tenant/switch` and `refresh-scoped` check membership (`GetMembership`, 403 otherwise) and put `tenant_id` and `tenant_role` in the claims. Signing in alone gives no tenant access; customers never get this token. Tell the two apart with `session.IsTenant()`, not `session.TenantID`.
- Acting as the tenant (changing its data, or reading across its customers, e.g. `GET /tenant/me`) requires `middlewares.RequireTenantMember` and takes the tenant from `app_context.GetSession(ctx)`, never from the header. Any member role passes it; telling owner from staff is a product decision to record in `docs/decisions/` first.
- A route serving both (e.g. `GET /subscription`, `GET /order`) skips `RequireTenantMember`, takes the tenant from the header and branches on `session.ActsForTenant(header)`: a member of the selected tenant reads all of it; anyone else, a member who selected another tenant included, reads only their own (header tenant plus session user). `order` still branches on `session.IsTenant()` (TODO).
- User and tenant never come from the request body. SQL uses squirrel placeholders, never string concatenation.

## Routes
- A group's middleware (`app.Group(prefix, mw)`) runs for every path under the prefix, even routes registered outside the group. When a prefix mixes rules (e.g. the subscription webhook, called without a tenant), put the middleware on each route.

## Handlers
- First set `logger.GetWideEvent(uctx).Event = "<verb>-<entity>"`, so parse and validation failures are logged under it; then parse, `validator.V.Struct(data)`, and call the use case. Some handlers set it late and most read handlers miss it: fix them when touching them.
- A body parse error becomes `fmt.Errorf("%w: %w", errs.ErrInvalidBody, err)` (400). Never `ctx.JSON(err)`: it answers an error as a success.
