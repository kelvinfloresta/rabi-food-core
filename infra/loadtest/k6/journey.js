// Every operation the platform serves without a third party, mixed like real use: customers browse,
// order, subscribe and pay; an owner manages a tenant. RATE is iterations per second, each one user action
// of one or more requests. Payments are simulated: orders are confirmed with a system token, subscriptions
// with a signed Stripe webhook. Charging a card and sending sign-in e-mails are left out: they call Stripe
// and the mail provider.
import http from 'k6/http';
import { group } from 'k6';
import {
  API_URL, ORDER_TENANT_ID, SUBSCRIPTION_TENANT_ID, SUMMARY_STATS, json, bearer, ok, pick, fixedRate,
  signUpCustomers, signIn, catalogProductIds, systemToken, stripePaymentSucceeded, uuidv7,
} from './lib.js';

// Share of iterations per action. They add up to 1.
const MIX = [
  ['browse', 0.45],
  ['order', 0.2],
  ['subscribe', 0.1],
  ['account', 0.1],
  ['signIn', 0.05],
  ['manage', 0.1],
];

const OPERATIONS = [
  'tenant-by-slug', 'categories', 'catalog', 'product', 'category',
  'create-order', 'confirm-order-payment', 'delete-order', 'order', 'orders',
  'subscription-config', 'create-subscription', 'subscription', 'subscription-payment-webhook', 'subscriptions',
  'me', 'refresh', 'signin',
  'tenant-me', 'create-category', 'create-product', 'patch-product', 'delete-product', 'delete-category',
  'upsert-subscription-config', 'tenant-orders', 'tenant-subscriptions',
];

export const options = {
  scenarios: { journey: fixedRate() },
  summaryTrendStats: SUMMARY_STATS,
  // Thresholds that never fail, so the summary shows each operation's latency on its own line.
  thresholds: Object.fromEntries(OPERATIONS.map((name) => [`http_req_duration{name:${name}}`, ['max>=0']])),
};

export function setup() {
  const runId = `${Date.now()}`;
  const customers = signUpCustomers(Number(__ENV.CUSTOMERS || 10), runId);

  // The owner signs up, creates a tenant of its own (no seed tenant has members) and acts for it.
  const [owner] = signUpCustomers(1, `${runId}-owner`);
  const tenant = http.post(`${API_URL}/tenant`, JSON.stringify({ name: `Load test ${runId}` }),
    { headers: bearer(owner.token, json), tags: { name: 'create-tenant' } });
  const switched = http.post(`${API_URL}/auth/tenant/switch`, JSON.stringify({ tenantId: tenant.body }),
    { headers: bearer(owner.token, json), tags: { name: 'switch-tenant' } });

  return {
    customers,
    member: { tenantId: tenant.body, token: switched.json('accessToken') },
    orderProducts: catalogProductIds(ORDER_TENANT_ID),
    subscriptionProducts: catalogProductIds(SUBSCRIPTION_TENANT_ID),
    system: systemToken(),
    tenantSlug: http.get(`${API_URL}/tenant/slug/${__ENV.TENANT_SLUG || 'pizzaria'}`).status === 200
      ? (__ENV.TENANT_SLUG || 'pizzaria') : null,
  };
}

function chooseAction() {
  let r = Math.random();
  for (const [action, share] of MIX) {
    if (r < share) {
      return action;
    }
    r -= share;
  }

  return MIX[0][0];
}

const actions = {
  browse(data) {
    const headers = { 'X-Tenant-ID': ORDER_TENANT_ID };
    if (data.tenantSlug) {
      ok(http.get(`${API_URL}/tenant/slug/${data.tenantSlug}`, { tags: { name: 'tenant-by-slug' } }), 'tenant-by-slug');
    }
    const categories = http.get(`${API_URL}/category`, { headers, tags: { name: 'categories' } });
    ok(categories, 'categories');
    ok(http.get(`${API_URL}/product/catalog`, { headers, tags: { name: 'catalog' } }), 'catalog');
    ok(http.get(`${API_URL}/product/${pick(data.orderProducts)}`, { headers, tags: { name: 'product' } }), 'product');
    const firstCategory = categories.status === 200 ? categories.json('data.0.id') : null;
    if (firstCategory) {
      ok(http.get(`${API_URL}/category/${firstCategory}`, { headers, tags: { name: 'category' } }), 'category');
    }
  },

  order(data, customer) {
    const headers = bearer(customer.token, { ...json, 'X-Tenant-ID': ORDER_TENANT_ID });
    const items = [{ productId: pick(data.orderProducts), quantity: 1 + Math.floor(Math.random() * 3) }];
    const created = http.post(`${API_URL}/order`, JSON.stringify({ items, notes: 'load test' }),
      { headers, tags: { name: 'create-order' } });
    if (!ok(created, 'create-order', 201)) {
      return;
    }
    const orderId = created.body;

    // Most orders are paid; some are abandoned and deleted by the customer.
    if (Math.random() < 0.8) {
      ok(http.post(`${API_URL}/order/${orderId}/payments/confirm`, JSON.stringify({
        externalPaymentId: `pi_loadtest_${orderId.split('-').join('')}`,
        provider: 'loadtest',
        paidAt: new Date().toISOString(),
      }), { headers: bearer(data.system, json), tags: { name: 'confirm-order-payment' } }), 'confirm-order-payment');
    } else {
      ok(http.del(`${API_URL}/order/${orderId}`, null, { headers, tags: { name: 'delete-order' } }), 'delete-order', 204);
      return;
    }

    ok(http.get(`${API_URL}/order/${orderId}`, { headers, tags: { name: 'order' } }), 'order');
    ok(http.get(`${API_URL}/order`, { headers, tags: { name: 'orders' } }), 'orders');
  },

  subscribe(data, customer) {
    const headers = bearer(customer.token, { ...json, 'X-Tenant-ID': SUBSCRIPTION_TENANT_ID });
    ok(http.get(`${API_URL}/subscription/config`, { headers, tags: { name: 'subscription-config' } }), 'subscription-config');

    const created = http.post(`${API_URL}/subscription`, JSON.stringify({
      checkoutKey: uuidv7(),
      items: [{ productId: pick(data.subscriptionProducts), quantity: 1 }],
      deliveryDays: [{ weekday: 1 + Math.floor(Math.random() * 5), startHour: 9, endHour: 12 }],
      totalCycles: 4,
    }), { headers, tags: { name: 'create-subscription' } });
    if (!ok(created, 'create-subscription', 201)) {
      return;
    }
    const subscriptionId = created.body;

    // The subscription carries the amount it costs.
    const subscription = http.get(`${API_URL}/subscription/${subscriptionId}`, { headers, tags: { name: 'subscription' } });
    if (!ok(subscription, 'subscription')) {
      return;
    }

    const webhook = stripePaymentSucceeded(subscriptionId, subscription.json().amount);
    ok(http.post(`${API_URL}/payment/webhook/stripe`, webhook.body,
      { headers: webhook.headers, tags: { name: 'subscription-payment-webhook' } }), 'subscription-payment-webhook');
    ok(http.get(`${API_URL}/subscription`, { headers, tags: { name: 'subscriptions' } }), 'subscriptions');
  },

  account(data, customer) {
    const headers = bearer(customer.token, { 'X-Tenant-ID': ORDER_TENANT_ID });
    ok(http.get(`${API_URL}/user/me`, { headers, tags: { name: 'me' } }), 'me');
    ok(http.get(`${API_URL}/order`, { headers, tags: { name: 'orders' } }), 'orders');
    ok(http.post(`${API_URL}/auth/refresh`, JSON.stringify({ refreshToken: customer.refreshToken }),
      { headers: json, tags: { name: 'refresh' } }), 'refresh');
  },

  signIn(data, customer) {
    signIn(customer.email, customer.password);
  },

  manage(data) {
    const headers = bearer(data.member.token, json);
    ok(http.get(`${API_URL}/tenant/me`, { headers, tags: { name: 'tenant-me' } }), 'tenant-me');

    const category = http.post(`${API_URL}/category`, JSON.stringify({ name: 'Load test category' }),
      { headers, tags: { name: 'create-category' } });
    if (ok(category, 'create-category', 201)) {
      const product = http.post(`${API_URL}/product`, JSON.stringify({
        name: 'Load test product', categoryId: category.body, unit: 'unidade', price: 1000, isActive: true,
      }), { headers, tags: { name: 'create-product' } });
      if (ok(product, 'create-product', 201)) {
        ok(http.patch(`${API_URL}/product/${product.body}`, JSON.stringify({ price: 1100 }),
          { headers, tags: { name: 'patch-product' } }), 'patch-product');
        ok(http.del(`${API_URL}/product/${product.body}`, null, { headers, tags: { name: 'delete-product' } }), 'delete-product', 204);
      }
      ok(http.del(`${API_URL}/category/${category.body}`, null, { headers, tags: { name: 'delete-category' } }), 'delete-category', 204);
    }

    ok(http.put(`${API_URL}/subscription/config`, JSON.stringify({
      maxAttemptsPerOrder: 3, discountRules: [], cutoffOffsetMinutes: 120, orderLeadMinutes: 120, isOpen: true,
    }), { headers, tags: { name: 'upsert-subscription-config' } }), 'upsert-subscription-config');
    ok(http.get(`${API_URL}/order`, { headers, tags: { name: 'tenant-orders' } }), 'tenant-orders');
    ok(http.get(`${API_URL}/subscription`, { headers: { ...headers, 'X-Tenant-ID': data.member.tenantId },
      tags: { name: 'tenant-subscriptions' } }), 'tenant-subscriptions');
  },
};

export default function (data) {
  const action = chooseAction();
  const customer = pick(data.customers);
  group(action, () => actions[action](data, customer));
}
