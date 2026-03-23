import http from 'k6/http';
import { Trend } from 'k6/metrics';
import { check, sleep } from 'k6';

const sleepMs = Number(__ENV.SLEEP_MS || 0);

export const options = {
  vus: Number(__ENV.VUS || 20),
  duration: __ENV.DURATION || '30s',
  thresholds: {
    http_req_failed: ['rate<0.01'],
    http_req_duration: ['p(95)<120'],
    backend_search_ms: ['p(95)<50'],
  },
};

const baseUrl = __ENV.BASE_URL || 'http://localhost:8080';
const category = __ENV.CATEGORY || 'electronics';
const limit = __ENV.LIMIT || '1000';
const includeProducts = __ENV.INCLUDE_PRODUCTS || 'false';
const backendSearch = new Trend('backend_search_ms');

export function setup() {
  const warm = http.get(
    `${baseUrl}/products/search/cached?category=${category}&limit=${limit}&include_products=${includeProducts}`
  );
  check(warm, {
    'warm-up status is 200': (res) => res.status === 200,
  });
}

export default function () {
  const response = http.get(
    `${baseUrl}/products/search/cached?category=${category}&limit=${limit}&include_products=${includeProducts}`
  );
  const serverTiming = response.headers['Server-Timing'];
  if (serverTiming) {
    const match = serverTiming.match(/dur=([0-9.]+)/);
    if (match) {
      backendSearch.add(Number(match[1]));
    }
  }

  check(response, {
    'cached status is 200': (res) => res.status === 200,
    'cached source is cache or db': (res) => {
      const payload = JSON.parse(res.body);
      return payload.source === 'cache' || payload.source === 'db';
    },
  });

  if (sleepMs > 0) {
    sleep(sleepMs / 1000);
  }
}
