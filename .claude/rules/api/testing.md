---
paths:
  - "api/**/*_test.go"
  - "api/fixtures/**"
---

# API tests

## Which kind
- **Integration** (`features/<feature>/usecases/integration_test.go`, a testify suite): every endpoint, through HTTP and a real database. They are the spec for business rules.
- **Unit**: pure logic with many combinations (a calculation, a pricing or date rule), tested exhaustively without HTTP or a database, e.g. `features/subscription/usecases/build_subscription_pricing_test.go`. The endpoint that uses it still gets its integration test.

## Test names
- A name states one behavior: `should <expected result> when <condition>`, in the words of the business. No function, method or field names: the parent test (`Test_ScheduleDeliveries`) already says which unit is tested, and the name stays true after a refactor.
- Clarity over length: a long name is fine. Before keeping a name, ask whether it could also describe another behavior; if it could, rewrite it until it cannot.
  - Ambiguous: `should schedule one delivery when one cycle is left` (one, or at least one?).
  - Clear: `should schedule only one delivery when only one cycle is left`.
- Conditions that add up to the scenario are joined with `and`. The condition that would make the reader expect another result comes after `, even when`: it says which edge case the test protects, e.g. `should schedule only one delivery when only one cycle is left, even when two days are due in the same run`.
- A name that needs several results (`should create … and send …`) usually covers more than one behavior: split the test.

## Integration tests
- Copy the suite and request style from `features/order/usecases/integration_test.go`; reuse `fixtures/` before writing new helpers.
- Helpers that build test scenarios live in `fixtures/`, as methods of the entity's fixture (`fixtures.Subscription.NewPurchase`), never in a feature's `_test.go` file: other features' tests reuse them.
- Write every case inside `t.Run`: the database is cleaned only before subtests (`SetupSubTest`).
- Each package starts its own Postgres and GoTrue (`fixtures/environment.go`); configuration is set there, never read from `.env`.
- Requests go through a client per user, `fixtures.HTTP.NewClient(t, auth)`, named after the role (`customerClient`, `ownerClient`, `visitorClient`); `DefaultClient` only for anonymous requests and tests about the headers themselves.
- On management routes, build the owner's client with the token alone (`fixtures.RequestContext{Token: tenantAuth.Token}`): with `X-Tenant-ID` set to the same tenant, a handler that reads the tenant from the header instead of the session would still pass.

## Fixtures
- A call that acts (sends a request, runs a job, writes) gets its own line, with its result in a named variable, and the assertion comes after: nested inside `require`, the action reads as a check and is missed. Read-only calls in an assertion are fine.
- A fixture changes data only through the endpoints, never by writing to the database: a direct write skips the business rules and builds states the application cannot reach. If no endpoint does it yet, the feature is missing; build it instead of writing around it. Only `fixtures.CleanDatabase` writes directly.
- A fixture takes every input its request accepts (body, query, filters) as a parameter, before `auth`. Keep a parameter even when every caller passes `nil`: it is where the next test plugs in.
- Inputs are pointers; `nil` means valid defaults.

## Cases per endpoint
- Happy path: read the persisted result back, not only the status.
- Missing required field → 400 `VALIDATION_ERROR`; malformed body → 400 `INVALID_BODY`.
- Missing resource → 404.
- Domain conflict (duplicate, state transition) → its code (`errs.ErrX.Code`), not only the status.
- Management route: insufficient role (e.g. a customer) → 403 `FORBIDDEN`; another tenant's resource → 404, never 403, so its existence stays hidden; lists omit it.
- Customer route: only the session user's data in the `X-Tenant-ID` tenant; another customer's never comes back, even with the same header. It works for a user with no membership (`fixtures.Auth.UserAuth(t, tenantID, "")`).
- Route serving owners and customers: test both branches.

## Covered once, not per endpoint
- Token failures: `Test_AuthIntegration_ProtectedRouteToken`.
- Membership: fixtures sign owner/staff tokens directly, so it is tested in auth (`Test_AuthIntegration_SwitchTenant`, `Test_AuthIntegration_RefreshScoped`).
- Missing `X-Tenant-ID` → 400 `MISSING_TENANT_ID`: `Test_AuthIntegration_SelectedTenant`.

## Time
- Compare instants with `.Equal()`, never `==`.
- Tests run in UTC on any machine (`fixtures/environment.go` sets `time.Local`). A timezone-dependent rule receives its zone explicitly, and its test uses a non-UTC one.
