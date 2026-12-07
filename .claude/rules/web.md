---
paths:
  - "web/**"
---

# Web conventions

## Checks
- `npm run typecheck` and `npm run lint:changed -- HEAD` in `web/` (Node version in `web/.nvmrc`).
- CI and `web-reviewer` lint only the changed lines, so existing violations are fixed on the lines someone changes, never in a sweep. `npm run lint` lists them all.

## Enforced by ESLint
The control-flow, typing, i18n, import-order and React hooks rules live in `web/eslint.config.js`; each message gives the alternative. The sections below cover only what the lint cannot see.

## Types and values
- `readonly` on every type and array (`readonly string[]`, `Readonly<Props>`).
- Name types used in JSX too (`useState<ProductSheetState>`, not an inline object type); the lint only checks parameters.
- No magic numbers: a value with a meaning in the domain gets a name (`const OTP_CODE_LENGTH = 6`). Arithmetic and formatting constants (`/ 100` for cents, `padStart(2, "0")`) stay inline.
- Reusable lists use `as const` with a derived type: `const ITEMS = ["a", "b"] as const; type Item = typeof ITEMS[number]`.

## Component placement
- Used by one page only → that page's directory: `app/routes/<page>/_components/`.
- Used by more than one page → `app/components/`.
- Generic UI primitive without domain logic → `app/components/ui/`, built from the existing primitives (`Button`, `Sheet`, ...). Never put domain components there.
- Known debt: `app/components/subscription/` and `app/components/storefront/` are used only by the storefront page and should move to `app/routes/storefront/_components/`. Do not add new files there.

## i18n
- Every user-visible string goes through i18n, attributes included (`placeholder`, `aria-label`, `alt`, `title`): the lint only sees JSX text.
- Format placeholders (`(11) 99999-9999`, `00000-000`) are component constants, not translation keys.
- Server locale comes from the `i18nextMiddleware` registered in `root.tsx`: in loaders/actions use `getLocale(context)` / `getInstance(context)` from `~/i18n.server`. Never create an i18next instance or read the locale from the request.

## Authentication
- Tokens never reach the browser: access and refresh tokens live only in `HttpOnly` cookies, and `authMiddleware` (`~/lib/session.server`) refreshes the access token on the server before any loader/action.
- In loaders/actions use `getAccessToken(context)` — never read the cookie, accept a token in a body, or return a token to the client.
- Start/end a session with `createSessionHeaders(tokens)` / `destroySessionHeaders()`. The client only knows `isLoggedIn: boolean` from the loader.
- No `localStorage`/`sessionStorage` for anything session-related.
