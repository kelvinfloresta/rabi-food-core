// Read capacity at a fixed rate (RATE req/s): 70% catalog, 30% a customer's own orders.
import http from 'k6/http';
import { API_URL, ORDER_TENANT_ID, SUMMARY_STATS, bearer, ok, pick, fixedRate, signUpCustomers } from './lib.js';

export const options = {
  scenarios: { capacity: fixedRate() },
  summaryTrendStats: SUMMARY_STATS,
};

export function setup() {
  return { customers: signUpCustomers(Number(__ENV.CUSTOMERS || 5), `${Date.now()}`) };
}

export default function ({ customers }) {
  const headers = { 'X-Tenant-ID': ORDER_TENANT_ID };
  if (Math.random() < 0.3) {
    ok(http.get(`${API_URL}/order`, { headers: bearer(pick(customers).token, headers), tags: { name: 'orders' } }), 'orders');
    return;
  }
  ok(http.get(`${API_URL}/product/catalog`, { headers, tags: { name: 'catalog' } }), 'catalog');
}
