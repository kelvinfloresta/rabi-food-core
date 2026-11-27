// Closed-loop ramp to saturation: each virtual user sends its next request as soon as the last one is
// answered. Shows the failure mode and the longest wait, not a sustainable rate.
import http from 'k6/http';
import { API_URL, ORDER_TENANT_ID, SUMMARY_STATS, bearer, ok, pick, signUpCustomers } from './lib.js';

export const options = {
  stages: [
    { duration: '30s', target: 25 },
    { duration: '30s', target: 50 },
    { duration: '30s', target: 100 },
    { duration: '30s', target: 200 },
    { duration: '30s', target: 400 },
    { duration: '10s', target: 0 },
  ],
  summaryTrendStats: SUMMARY_STATS,
};

export function setup() {
  return { customers: signUpCustomers(Number(__ENV.CUSTOMERS || 5), `${Date.now()}`) };
}

export default function ({ customers }) {
  ok(http.get(`${API_URL}/order`, {
    headers: bearer(pick(customers).token, { 'X-Tenant-ID': ORDER_TENANT_ID }),
    tags: { name: 'orders' },
  }), 'orders');
}
