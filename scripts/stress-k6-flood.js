// k6 flood: distributed GET-heavy load across tenant/hospital rows (100k total iterations by default).
//
// Prereq: brew install k6
// Run: ./scripts/run-stress-k6.sh
// Or:
//   STRESS_BASE=http://127.0.0.1:8000 STRESS_SEED_FILE=scripts/stress-k6-seed.generated.json \
//   STRESS_FLOOD_VUS=400 STRESS_FLOOD_ITERATIONS=100000 \
//   k6 run scripts/stress-k6-flood.js
//
// Env:
//   STRESS_BASE              platform URL (Kong :8000 or direct :8080)
//   STRESS_AUTH_BASE         login host (default: same as STRESS_BASE on :8000; else :8081 if platform is :8080)
//   STRESS_PASSWORD          demo password (default DemoHospital123!)
//   STRESS_SEED_FILE         optional JSON from gen-stress-k6-seed.sh; if missing, setup() discovers demo tenant
//   TENANT_SLUG              fallback tenant when seed has no rows (default demo)
//   STRESS_FLOOD_VUS         concurrent workers (default 400). Do not use K6_VUS — k6 applies it to every script.
//   STRESS_FLOOD_ITERATIONS  total iterations (default 100000). Board-scale e.g. 10000000 (~10M).
//   STRESS_FLOOD_MAX_DURATION cap on flood length (default 24h) — raise if you need >24h at low RPS.
//   STRESS_AUTH_CHURN_PCT    0–100: % of iterations that also POST /v1/auth/login (hits auth + Redis rate limiter).
//   STRESS_JWT_REFRESH_MS    re-login each role before this many ms (default 840000 = 14m; access JWT TTL is 15m).
//
// Prod parity note: platform GET flood does not touch Kafka. In this repo Kafka is only used by auth on
// user.registered (POST /v1/auth/register). Redis backs auth IP rate limiting — quiet until you add churn
// or run many logins/registers through auth.
//
// Note: 10M iterations at ~3k/s is ~1h on a fast laptop; tail latency or DB size can slow you down.

import http from 'k6/http';
import { check } from 'k6';
import { randomIntBetween } from 'https://jslib.k6.io/k6-utils/1.4.0/index.js';

const demoPassword = __ENV.STRESS_PASSWORD || 'DemoHospital123!';

function platformBase() {
  return __ENV.STRESS_BASE || 'http://127.0.0.1:8080';
}

function authBase() {
  const explicit = __ENV.STRESS_AUTH_BASE;
  if (explicit) {
    return explicit;
  }
  const p = platformBase();
  if (p.includes(':8000')) {
    return p;
  }
  if (p.includes(':8080')) {
    return p.replace(':8080', ':8081');
  }
  return p;
}

const roleEmails = {
  admin: 'admin@demo.local',
  staff: 'staff@demo.local',
  billing: 'billing@demo.local',
  lab: 'lab@demo.local',
  doctor: 'doctor@demo.local',
  nurse: 'nurse@demo.local',
  pharmacy: 'pharmacy@demo.local',
  board: 'board@demo.local',
};

function login(base, email, password) {
  const res = http.post(
    `${base}/v1/auth/login`,
    JSON.stringify({ email, password }),
    { headers: { 'Content-Type': 'application/json' } },
  );
  if (res.status !== 200) {
    return '';
  }
  try {
    return JSON.parse(res.body).access_token || '';
  } catch {
    return '';
  }
}

// Auth Redis rate limit is keyed by client IP (or X-Forwarded-For). Flood refreshes must not share one bucket.
const roleIndex = { admin: 1, staff: 2, billing: 3, lab: 4, doctor: 5, nurse: 6, pharmacy: 7, board: 8 };

function syntheticClientIP(roleKey) {
  const ri = roleIndex[roleKey] || 0;
  return `10.${(__VU % 200) + 1}.${ri}.${(__VU % 253) + 1}`;
}

function loginWithForwardedFor(base, email, password, xff) {
  const res = http.post(
    `${base}/v1/auth/login`,
    JSON.stringify({ email, password }),
    {
      headers: {
        'Content-Type': 'application/json',
        'X-Forwarded-For': xff,
      },
    },
  );
  if (res.status !== 200) {
    return '';
  }
  try {
    return JSON.parse(res.body).access_token || '';
  } catch {
    return '';
  }
}

// Per-VU cache (k6 isolates each VU’s module scope). Access JWTs expire after 15m — refresh before that.
const tokenTTLms = Number(__ENV.STRESS_JWT_REFRESH_MS || 14 * 60 * 1000);
const tokenCache = {};

function platformToken(data, roleKey) {
  const now = Date.now();
  const prev = tokenCache[roleKey];
  if (prev && prev.tok && now - prev.ts < tokenTTLms) {
    return prev.tok;
  }
  const email = roleEmails[roleKey];
  const tok = loginWithForwardedFor(data.auth, email, data.demoPassword, syntheticClientIP(roleKey));
  if (!tok) {
    return prev && prev.tok ? prev.tok : '';
  }
  tokenCache[roleKey] = { tok, ts: now };
  return tok;
}

function authHeaders(token, slug) {
  return {
    'Content-Type': 'application/json',
    'X-Tenant-Slug': slug,
    Authorization: `Bearer ${token}`,
  };
}

function loadSeedFile() {
  const path = __ENV.STRESS_SEED_FILE || '';
  if (!path) {
    return null;
  }
  try {
    const raw = open(path);
    return JSON.parse(raw);
  } catch {
    return null;
  }
}

function discoverRows(base, slug, tokens) {
  const adminTok = tokens.admin;
  if (!adminTok) {
    return [];
  }
  const hdrs = authHeaders(adminTok, slug);
  const cres = http.get(`${base}/v1/chains`, { headers: hdrs });
  if (cres.status !== 200) {
    return [];
  }
  let chains;
  try {
    chains = JSON.parse(cres.body);
  } catch {
    return [];
  }
  if (!Array.isArray(chains)) {
    return [];
  }
  const rows = [];
  const staffTok = tokens.staff || tokens.admin;
  for (const ch of chains.slice(0, 25)) {
    const hres = http.get(`${base}/v1/chains/${ch.id}/hospitals`, { headers: hdrs });
    if (hres.status !== 200) {
      continue;
    }
    let hospitals;
    try {
      hospitals = JSON.parse(hres.body);
    } catch {
      continue;
    }
    if (!Array.isArray(hospitals)) {
      continue;
    }
    for (const hosp of hospitals.slice(0, 15)) {
      let patientId = '';
      const pr = http.get(`${base}/v1/hospitals/${hosp.id}/patients?limit=1`, {
        headers: authHeaders(staffTok, slug),
      });
      if (pr.status === 200) {
        try {
          const pts = JSON.parse(pr.body);
          if (Array.isArray(pts) && pts.length > 0) {
            patientId = pts[0].id;
          }
        } catch {
          /* ignore */
        }
      }
      rows.push({ slug, hospital_id: hosp.id, patient_id: patientId });
    }
  }
  return rows;
}

export function setup() {
  const base = platformBase();
  const auth = authBase();
  const slugFallback = __ENV.TENANT_SLUG || 'demo';
  const tokens = {};
  for (const [role, email] of Object.entries(roleEmails)) {
    tokens[role] = login(auth, email, demoPassword);
  }
  let rows = [];
  const seed = loadSeedFile();
  if (seed && Array.isArray(seed.rows) && seed.rows.length > 0) {
    rows = seed.rows.filter((r) => r.slug && r.hospital_id);
  }
  if (rows.length === 0) {
    rows = discoverRows(base, slugFallback, tokens);
  }
  if (rows.length === 0) {
    throw new Error('stress-k6-flood: no rows (seed file empty and discovery failed). Run stress-test.sh or gen-stress-k6-seed.sh');
  }
  for (const role of Object.keys(roleEmails)) {
    if (!tokens[role]) {
      throw new Error(`stress-k6-flood: login failed for role ${role}`);
    }
  }
  // Do not return JWTs — k6 --summary-export embeds setup_data and would leak credentials.
  return { base, auth, rows, demoPassword };
}

const roleKeys = Object.keys(roleEmails);

const floodIters = Number(__ENV.STRESS_FLOOD_ITERATIONS || 100000);
const floodMaxDur = __ENV.STRESS_FLOOD_MAX_DURATION || '24h';

export const options = {
  scenarios: {
    flood: {
      executor: 'shared-iterations',
      vus: Number(__ENV.STRESS_FLOOD_VUS || 400),
      iterations: floodIters,
      maxDuration: floodMaxDur,
    },
  },
  thresholds: {
    http_req_failed: ['rate<0.15'],
    http_req_duration: ['p(95)<5000'],
  },
};

export default function (data) {
  const row = data.rows[randomIntBetween(0, data.rows.length - 1)];
  const slug = row.slug;
  const hid = row.hospital_id;
  const roleKey = roleKeys[__VU % roleKeys.length];
  const tok = platformToken(data, roleKey);
  const hdrs = authHeaders(tok, slug);
  const base = data.base;
  const q = String.fromCharCode(97 + randomIntBetween(0, 25));

  const churnPct = Number(__ENV.STRESS_AUTH_CHURN_PCT || 0);
  if (churnPct > 0 && randomIntBetween(1, 100) <= churnPct) {
    // Distinct synthetic client IPs so auth's Redis sliding-window limiter is not one bucket for all VUs.
    const synthIP = `10.${(__VU % 200) + 1}.${randomIntBetween(1, 250)}.${randomIntBetween(1, 250)}`;
    const ar = http.post(
      `${data.auth}/v1/auth/login`,
      JSON.stringify({ email: 'staff@demo.local', password: data.demoPassword }),
      {
        headers: {
          'Content-Type': 'application/json',
          'X-Forwarded-For': synthIP,
        },
      },
    );
    check(ar, { 'auth churn login 200': (r) => r.status === 200 });
  }

  const u = randomIntBetween(0, 99);
  let res;
  if (u < 32) {
    res = http.get(`${base}/v1/hospitals/${hid}/patients?limit=50&q=${q}`, { headers: hdrs });
  } else if (u < 55) {
    res = http.get(`${base}/v1/hospitals/${hid}/patients?limit=30&offset=0`, { headers: hdrs });
  } else if (u < 72) {
    res = http.get(`${base}/v1/chains`, { headers: hdrs });
  } else if (u < 84) {
    res = http.get(`${base}/v1/hospitals/${hid}/care-units`, { headers: hdrs });
  } else if (u < 92) {
    res = http.get(`${base}/v1/hospitals/${hid}/service-catalog`, { headers: hdrs });
  } else if (u < 97 && row.patient_id) {
    res = http.get(`${base}/v1/hospitals/${hid}/patients/${row.patient_id}/encounters`, { headers: hdrs });
  } else if (row.patient_id) {
    res = http.get(`${base}/v1/hospitals/${hid}/patients/${row.patient_id}/lab-orders`, { headers: hdrs });
  } else {
    res = http.get(`${base}/healthz`, {});
  }

  check(res, {
    'flood status 2xx': (r) => r.status >= 200 && r.status < 300,
  });
}
