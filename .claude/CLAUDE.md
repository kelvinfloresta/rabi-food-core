# rabi-food-core

Multi-tenant subscription food ordering platform.

**Not live yet.** No real users. The AWS environment called "production" (workflows, resource names) is a rehearsal for deploys, migrations and load tests, and holds only test data: its data can be dropped, and schema changes still edit the `create` migrations (`.claude/rules/api/database.md`). Update this paragraph at go-live.

- `api/` — Go backend.
- `web/` — React Router SSR frontend.
- `infra/` — local dev environment (`task db`) and Terraform.
- `docs/product-context.md` — customer profiles, positioning and the index of product decisions (`docs/decisions/`). Read it and the relevant decisions before any UX or product rule change, and flag conflicts with them explicitly.

## Language
Code, comments, technical documentation (READMEs, `.claude/`) and commit messages are in English. Product documents in `docs/` (product context, market analysis, decisions) are in Portuguese (pt-BR), so the product owner can read them without translating.

## Comments
Comments carry the context of the code they sit on, for people and AI reading it.
- Comment only the why the code cannot show: an unusual business rule, a workaround, a hidden dependency, what breaks if it is removed. Skip what the code already shows, including a comment that restates the name.
- Write it to stay true as long as the code does: leave out the surroundings or today's state (who calls it, where it lives, what is missing). Keep a concrete detail (a header, a status code, an external service) only when the reason depends on it.
- When changing code, update or remove its comment: a stale comment misleads more than none.
- Never invent a reason: if it is unclear, ask before writing the comment.
- Context about one piece of code goes in its comment; conventions that span many files go in `.claude/rules/`, and neither repeats the other.

## How we work
- **Features:** plan first (plan mode), iterate on one plan, then implement. No spec/plan/tasks document hierarchy. In plan mode, ask only questions whose answer changes the plan; list the remaining assumptions explicitly in the plan instead of asking.
- **Small changes and bugfixes:** implement directly.
- **Product and architecture decisions** with lasting consequences (product rules and their reasons, feature boundaries, new infrastructure, cross-cutting patterns): record a short decision in `docs/decisions/` — see the template there.
- **Before committing:** run the checks of the affected subproject (listed in its rules) and ask `api-reviewer` and `observability-reviewer` (for `api/`) or `web-reviewer` (for `web/`) for a review.

## Where instructions live
- `.claude/rules/` — conventions, scoped with `paths:` so they load only for matching files.
- `.claude/agents/` — reviewers with isolated context. `.claude/skills/` — on-demand workflows (`/product`).
- `.claude/settings.json` — hooks for what must be enforced; each hook reports what it blocked and where its rules live.

## Maintaining these files
- This file loads in every session, whatever the subproject: keep here only what applies to the whole repository. What is specific to `api/`, `web/` or `infra/` goes in a rule under `.claude/rules/`, scoped with `paths:` to that subproject.
- Only write what cannot be inferred by reading the code: intent, invariants, past mistakes, non-obvious constraints. Existing code is the reference for structure and naming.
- Add a rule when Claude makes the same mistake twice, not preemptively.
- When a change makes a rule wrong, fix the rule in the same change. A stale rule is worse than no rule.
- If something must always happen, make it a hook, lint rule or test instead of prose.
