---
paths:
  - "api/**/*_test.go"
  - "api/fixtures/**"
---

# API tests

## Which kind
- **Integration** (`features/<feature>/usecases/integration_test.go`, a testify suite): every endpoint, through HTTP and a real database. They are the spec for business rules.
- **Unit**: pure logic with many combinations (a calculation, a pricing or date rule), tested exhaustively without HTTP or a database, e.g. `features/subscription/usecases/build_subscription_pricing_test.go`. The endpoint that uses it still gets its integration test.

## Integration tests
- Copy the suite and request style from `features/order/usecases/integration_test.go`; reuse `fixtures/` before writing new helpers.
- Write every case inside `t.Run`: the database is cleaned only before subtests (`SetupSubTest`).
- Run one subtest with `task test:subtest T="<Method> <t.Run name>"`: the editor's run button cannot target a suite's subtest.
- Each package starts its own Postgres and GoTrue (`fixtures/environment.go`); configuration is set there, never read from `.env`.

## Fixtures
- A fixture takes every input its request accepts (body, query, filters) as a parameter, before `auth`. Keep a parameter even when every caller passes `nil`: it is where the next test plugs in.
- Inputs are pointers; `nil` means valid defaults.

## Cases per endpoint
- Happy path: read the persisted result back, not only the status.
- Management route, another tenant's resource → 404, never 403, so its existence stays hidden; lists just omit it.
- Customer route: data is scoped to the `X-Tenant-ID` tenant, also for a user with no membership (`fixtures.Auth.UserAuth(t, tenantID, "")`).
- Insufficient role → 403 `FORBIDDEN`.
- Missing required field → 400 `VALIDATION_ERROR`; malformed body → 400 `INVALID_BODY`.
- Missing resource → 404.
- Domain conflict (duplicate, state transition) → the domain code (`errs.ErrX.Code`), not only the status.
- Token failures are covered once, in `Test_AuthIntegration_ProtectedRouteToken`; not per endpoint.
- Fixtures sign owner/staff tokens directly, so membership is tested only in auth: `/auth/tenant/switch` is covered, `refresh-scoped` is not yet.

## Time
- Compare instants with `.Equal()`, never `==`.
- Tests run in UTC on any machine (`fixtures/environment.go` sets `time.Local`). A timezone-dependent rule receives its zone explicitly, and its test uses a non-UTC one.
