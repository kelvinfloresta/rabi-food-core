// Shared by the scenarios: targets, test users, simulated payment providers and the load shape.
import http from 'k6/http';
import crypto from 'k6/crypto';
import encoding from 'k6/encoding';
import { check, fail } from 'k6';

function required(name) {
  const value = __ENV[name];
  if (!value) {
    throw new Error(`${name} is required (see README.md)`);
  }

  return value;
}

export const API_URL = required('API_URL');
export const WEB_URL = __ENV.WEB_URL;
// Defaults are the seed's tenants: the pizzeria takes one-off orders, the fruit shop has subscriptions.
export const ORDER_TENANT_ID = __ENV.ORDER_TENANT_ID || '00000000-0000-0000-0000-000000000001';
export const SUBSCRIPTION_TENANT_ID = __ENV.SUBSCRIPTION_TENANT_ID || '00000000-0000-0000-0000-000000000003';

export const SUMMARY_STATS = ['p(50)', 'p(95)', 'p(99)', 'p(99.9)', 'max'];

export const json = { 'Content-Type': 'application/json' };

export function bearer(token, extra = {}) {
  return { Authorization: `Bearer ${token}`, ...extra };
}

export function ok(res, name, status = 200) {
  return check(res, { [`${name} ${status}`]: (r) => r.status === status });
}

// Real users: orders and subscriptions belong to users the auth service knows. Each run signs up its own,
// named loadtest+<run>-<n>@example.com so they can be found and removed afterwards.
export function signUpCustomers(count, runId) {
  const customers = [];
  for (let i = 0; i < count; i++) {
    const email = `loadtest+${runId}-${i}@example.com`;
    const password = `Load-${runId}-${i}-test`;
    const signUp = http.post(`${API_URL}/auth/signup`, JSON.stringify({
      email,
      password,
      name: `Load test ${i}`,
      phone: '11999999999',
      taxId: '12345678901',
    }), { headers: json, tags: { name: 'signup' } });
    if (signUp.status !== 201) {
      fail(`sign up ${email}: ${signUp.status} ${signUp.body}`);
    }

    const tokens = signIn(email, password);
    customers.push({ id: signUp.json('id'), email, password, ...tokens });
  }

  return customers;
}

export function signIn(email, password) {
  const res = http.post(`${API_URL}/auth/signin`, JSON.stringify({ email, password }),
    { headers: json, tags: { name: 'signin' } });
  if (res.status !== 200) {
    fail(`sign in ${email}: ${res.status} ${res.body}`);
  }

  return { token: res.json('accessToken'), refreshToken: res.json('refreshToken') };
}

// Active product ids of a tenant, from its catalog: the scenarios work with the seed or any tenant.
export function catalogProductIds(tenantId) {
  const res = http.get(`${API_URL}/product/catalog`, { headers: { 'X-Tenant-ID': tenantId }, tags: { name: 'catalog' } });
  if (res.status !== 200) {
    fail(`catalog of ${tenantId}: ${res.status} ${res.body}`);
  }

  const ids = (res.json('products') || []).map((product) => product.id);
  if (ids.length === 0) {
    fail(`catalog of ${tenantId} has no products`);
  }

  return ids;
}

function base64url(text) {
  return encoding.b64encode(text, 'rawurl');
}

// Stands in for the payment provider confirming an order: the API accepts it from a system token, which is
// signed with AUTH_SECRET like every token the API trusts.
export function systemToken() {
  const now = Math.floor(Date.now() / 1000);
  const header = base64url(JSON.stringify({ alg: 'HS256', typ: 'JWT' }));
  const payload = base64url(JSON.stringify({
    sub: 'loadtest-system',
    email: 'system@example.com',
    iat: now,
    exp: now + 3 * 3600,
    app_metadata: { role: 'system' },
    user_metadata: { name: 'Load test' },
  }));
  const signature = crypto.hmac('sha256', required('AUTH_SECRET'), `${header}.${payload}`, 'base64rawurl');

  return `${header}.${payload}.${signature}`;
}

// A Stripe payment_intent.succeeded webhook, signed with the webhook secret the way Stripe signs it. The
// amount must be the subscription's: a mismatch is only logged as an unexpected charge.
export function stripePaymentSucceeded(subscriptionId, amountCents) {
  const body = JSON.stringify({
    id: `evt_loadtest_${Date.now()}_${Math.random().toString(36).slice(2)}`,
    object: 'event',
    created: Math.floor(Date.now() / 1000),
    api_version: __ENV.STRIPE_API_VERSION || '2025-08-27.basil',
    type: 'payment_intent.succeeded',
    data: {
      object: {
        id: `pi_loadtest_${subscriptionId.split('-').join('')}`,
        object: 'payment_intent',
        amount: amountCents,
        metadata: { subscription_id: subscriptionId },
      },
    },
  });
  const timestamp = Math.floor(Date.now() / 1000);
  const signature = crypto.hmac('sha256', __ENV.STRIPE_WEBHOOK_SECRET || '', `${timestamp}.${body}`, 'hex');

  return { body, headers: { ...json, 'Stripe-Signature': `t=${timestamp},v1=${signature}` } };
}

// The API only accepts checkout keys of this version, created around now.
export function uuidv7() {
  const time = Date.now().toString(16).padStart(12, '0');

  return `${time.slice(0, 8)}-${time.slice(8)}-7${globalThis.crypto.randomUUID().slice(15)}`;
}

export function pick(list) {
  return list[Math.floor(Math.random() * list.length)];
}

// Fixed rate: iterations start whether or not earlier ones finished, as real users arrive.
export function fixedRate() {
  return {
    executor: 'constant-arrival-rate',
    rate: Number(__ENV.RATE || 10),
    timeUnit: '1s',
    duration: __ENV.DURATION || '60s',
    preAllocatedVUs: 100,
    maxVUs: 2000,
  };
}
