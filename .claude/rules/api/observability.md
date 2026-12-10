---
paths:
  - "api/**"
---

# Errors and logs

Why: `docs/decisions/009-observability-signals.md`.

## Signals and their jobs
Each signal answers its own question; never make one do another's job.
- **Wide event (log):** one line per request or cron run (`logger.WideEvent`) with the domain context, `error.type` and the cause. Logs are paid by volume: one line per request, never more lines. Only Loki labels (`service`, `env`, `level`) are indexed and need few values; every other field is parsed at query time and may have many (entity IDs find the request a person reported).
- **Spans** are not adopted: never put per-call timings or call lists in the wide event instead.
- **Metrics (Prometheus):** whatever a dashboard or alert watches. Never add a log field only to feed one.
- **Business metrics** are on hold until product defines them (decision 010, suspended): when they return, per tenant, never per person, never from logs or Prometheus.
- Field names follow the OpenTelemetry semantic conventions when one exists (`semconv`, used only in `libs/logger`); otherwise a project name.

## Error codes locate the failure
- Domain errors are `*errs.ApiError` declared in `libs/errs/<feature>_error.go` with `newErr(CODE, status)`; `errors.New` in `features/` fails the lint.
- No feature declares its own error type or sentinel, not even one that never reaches the client (a gateway's signal to its use case, such as `errs.ErrCheckoutKeyUsed`): every error has a code, so the log always shows which one. A detail the client needs goes in `fullCode` through a constructor in `libs/errs` (`errs.DuplicateProduct`); a detail only for the log goes in the wrapped cause (`fmt.Errorf("%w: %w", errs.ErrPaymentDeclined, safeError(err))`). The only exception is a gateway's wrapper that redacts a cause's text below the code (`stripeError`). No linter catches a type declaration: review does.
- The code is assigned once, where the failure is detected (a gateway wrapping a database or HTTP error, a use case rejecting a rule): `fmt.Errorf("%w: %w", errs.ErrX, err)`, code first. The first code in the chain is the response code and `error.type`. Never return `errs.ErrX` instead of wrapping `err`: the log loses the cause.
- Above that point, callers add context only as text: `fmt.Errorf("create order: %w", err)`. Wrapping with the caller's own code hides the failure point and can turn a 404 into a 500. Exception: a code that tells the client to act differently (`SIGNUP_SIGNIN_FAILED`: the account exists, sign in instead) goes first with `%w: %w`.
- Every failure point has its own code, internal ones included (e.g. `SUBSCRIPTION_CHARGE_CLAIM_FAILED`): the code is what points to the failing line. When steps of one operation share a code (begin, insert, commit) and the cause does not tell them apart, add a few words: `fmt.Errorf("%w: insert tenant: %w", errs.ErrX, err)`.
- `INTERNAL_ERROR` is only the fallback for unanticipated errors: never wrap `errs.ErrInternal` on purpose.
- Always `%w`, never `%v`, and read codes by type (`errors.Is`, `errors.As`, `errors.AsType`), never from the error text.

## The cause is read at the top
- When the wide event closes, it reads the cause from the chain: a database error sets `db.system.name` and the SQLSTATE in `db.response.status_code` (`23505` duplicate, `40P01` deadlock, `57014` timeout). Gateways only wrap. Never log the driver's detail message: it holds row values.
- Not detected, by design: `Scan` conversion errors (the gateway's code locates them) and `context.DeadlineExceeded`.

## Wide event
- Never log a line where an error happens and then return it: the middleware logs every returned error once, on the request line. Exception: the health check runs before the middlewares and logs its own failures.
- A panic becomes the request's error (`middlewares.Recover`, inside `Logging`): the line carries the stack, the client gets only `INTERNAL_ERROR`.
- Each use case writes the fields of its own domain (`SetProductID`, `TrackOrderPayment`), whoever calls it; the caller records nothing about the call.
- Set a field as soon as its value is known, before anything that can fail (input IDs at the start of the use case), so a failed line still says what it was working on.
- New fields are cleared in `reset()` (events are pooled, a missed field leaks into the next request) and covered by a test reading the emitted line (`fixtures.Logger`).
- Entity fields hold one value, last write wins: never set them in a loop; record a count and put the failing item's ID in the error (e.g. `errs.ProductNotFound(ids...)`).
- Record in the wide event only failures that never reach the response (handled, retried, degraded).
- A failure the operation recovered from goes inside its feature's context, never at the root (the root `error.*` is the request's error): `<feature>.last_non_fatal_error.{type,message}` plus `<feature>.non_fatal_error_count`, so a second one never silently overwrites the first.
