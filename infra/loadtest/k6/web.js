// Storefront page views at a fixed rate (RATE pages/s), through the web, so each page includes the API
// calls its server-side render makes.
import http from 'k6/http';
import { check } from 'k6';
import { WEB_URL, SUMMARY_STATS, fixedRate } from './lib.js';

export const options = {
  scenarios: { pages: fixedRate() },
  summaryTrendStats: SUMMARY_STATS,
};

// WEB_URL is the tenant's storefront address (e.g. https://<slug>.<domain>): the web finds the tenant by
// its subdomain.
export default function () {
  const res = http.get(`${WEB_URL}/`, { tags: { name: 'storefront' } });
  check(res, { 'status 200': (r) => r.status === 200 });
}
