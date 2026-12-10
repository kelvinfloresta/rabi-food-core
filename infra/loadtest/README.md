# Load tests

k6 scenarios to measure the production environment's capacity: how many requests per second it sustains,
where it saturates and how long the slowest user waits.

## Scenarios

| Scenario | Load | Answers |
|---|---|---|
| `journey.js` | fixed rate (`RATE` user actions/s) mixing every operation below | capacity under realistic use, reads and writes |
| `capacity.js` | fixed rate (`RATE` req/s), 70% catalog, 30% a customer's own orders | the read rate the API sustains |
| `web.js` | fixed rate of storefront page views, each with the API calls of its server-side render | page views per second the web sustains |
| `ramp.js` | closed loop, 25 to 400 virtual users each sending as soon as answered | the failure mode and the longest wait at saturation |

`journey.js` actions, by share of iterations:

| Action | Share | Requests |
|---|---|---|
| browse | 45% | tenant by slug, categories, catalog, a product, a category |
| order | 20% | create an order, then pay it (80%) or delete it (20%), read it, list orders |
| subscribe | 10% | subscription config, create a subscription, read it, pay it, list subscriptions |
| account | 10% | own profile, own orders, refresh the token |
| sign in | 5% | e-mail and password sign-in |
| manage | 10% | as a tenant member: own tenant, create, change and delete a product and its category, save the subscription config, list the tenant's orders and subscriptions |

The summary shows each operation's latency on its own line (`http_req_duration{name:...}`) and each
operation's status checks.

### Payments are simulated

No card is charged and Stripe is not called:
- An order is paid the way the payment provider confirms it: `POST /order/:id/payments/confirm` with a
  system token, signed with `AUTH_SECRET`.
- A subscription is paid with the webhook Stripe sends, `payment_intent.succeeded`, signed with the webhook
  secret. The amount is read from `GET /subscription/:id` first: a different amount is logged as an unexpected
  charge and pays nothing.

Left out because they call third parties: charging a card and the payment profile (Stripe), and the
sign-in code by e-mail (mail provider).

## Data each run creates

Each run signs up its own customers (`CUSTOMERS`, default 10) and a tenant owner, named
`loadtest+<run>-<n>@example.com`, because orders and subscriptions must belong to users the auth service
knows. `journey.js` also creates a tenant named `Load test <run>`, orders in the order tenant and
subscriptions in the subscription tenant. Find and remove them by those names after testing production.

## Variables

| Variable | Required by | Value |
|---|---|---|
| `API_URL` | all | the API's public address (through the load balancer), e.g. `https://api.example.com` |
| `ORDER_TENANT_ID` | `journey.js`, `capacity.js`, `ramp.js` | tenant that takes orders (default: the seed's pizzeria) |
| `SUBSCRIPTION_TENANT_ID` | `journey.js` | tenant with subscriptions configured (default: the seed's fruit shop) |
| `TENANT_SLUG` | `journey.js` | slug of the order tenant (default `pizzaria`) |
| `AUTH_SECRET` | `journey.js` | the secret tokens are signed with, to confirm order payments |
| `STRIPE_WEBHOOK_SECRET` | `journey.js` | the webhook signing secret, to pay subscriptions |
| `WEB_URL` | `web.js` | a tenant's storefront address (`https://<slug>.<domain>`): the web finds the tenant by subdomain |
| `CUSTOMERS` | all but `web.js` | customers signed up per run (default 10 for `journey.js`, 5 otherwise) |
| `RATE`, `DURATION` | fixed-rate scenarios | iterations per second (default 10) and run length (default `60s`) |

## Where to run

From a temporary instance in the production region, outside the cluster, reaching the API through its
public address like a user. Not from the ECS instances: the generator would take CPU from the API it
measures. Not from a home connection either: its bandwidth and latency cap the rate before the server does.

## Running

From a checkout of this repository, with Docker:

```sh
docker run --rm -v "$PWD/infra/loadtest/k6:/scripts:ro" \
  -e API_URL -e AUTH_SECRET -e STRIPE_WEBHOOK_SECRET -e RATE=20 -e DURATION=2m \
  grafana/k6 run /scripts/journey.js
```

Raise `RATE` run by run and stop when p95 or errors pass what you accept. While it runs, watch the
platform's metrics in Grafana Cloud: request rate and latency, process CPU, the database pool's used
connections and waits.

These scenarios load production and write to it: run them before launch or at a quiet time.
