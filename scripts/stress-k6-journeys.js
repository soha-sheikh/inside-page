// k6 single-VU journey: all demo roles — positive paths (ADT, lab, pharmacy, billing) + negative auth/RBAC probes.
//
// Run: ./scripts/run-stress-k6.sh   (journeys only: k6 run scripts/stress-k6-journeys.js)
//
// Env: STRESS_BASE (platform), STRESS_AUTH_BASE (login/refresh; default :8081 if STRESS_BASE is :8080),
//      STRESS_PASSWORD, TENANT_SLUG, STRESS_SEED_FILE (optional)

import http from 'k6/http';
import { check, group, sleep } from 'k6';

export const options = {
  vus: 1,
  iterations: 1,
};

const demoPassword = __ENV.STRESS_PASSWORD || 'DemoHospital123!';

function platformBase() {
  return __ENV.STRESS_BASE || 'http://127.0.0.1:8080';
}

/** Auth routes live on the auth binary (:8081) or the same host as Kong (:8000). Not on bare platform :8080. */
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

function login(base, email, password) {
  return http.post(
    `${base}/v1/auth/login`,
    JSON.stringify({ email, password }),
    { headers: { 'Content-Type': 'application/json' } },
  );
}

function authHeaders(token, slug) {
  return {
    'Content-Type': 'application/json',
    'X-Tenant-Slug': slug,
    Authorization: `Bearer ${token}`,
  };
}

function rid() {
  return `k6j-${Date.now()}-${Math.random().toString(16).slice(2)}`;
}

function loadSeedOrDiscover(base, slug, adminTok, staffTok) {
  const path = __ENV.STRESS_SEED_FILE || '';
  if (path) {
    try {
      const raw = open(path);
      const j = JSON.parse(raw);
      if (j.rows && j.rows.length > 0 && j.rows[0].hospital_id) {
        const r = j.rows[0];
        return {
          slug: r.slug || slug,
          hospital_id: r.hospital_id,
          patient_id: r.patient_id || '',
        };
      }
    } catch {
      /* fall through */
    }
  }
  const hdrs = authHeaders(adminTok, slug);
  const cres = http.get(`${base}/v1/chains`, { headers: hdrs });
  const chains = JSON.parse(cres.body);
  const chainId = chains[0].id;
  const hres = http.get(`${base}/v1/chains/${chainId}/hospitals`, { headers: hdrs });
  const hospitals = JSON.parse(hres.body);
  const hid = hospitals[0].id;
  const pr = http.get(`${base}/v1/hospitals/${hid}/patients?limit=5`, { headers: authHeaders(staffTok, slug) });
  const patients = JSON.parse(pr.body);
  const pid = patients[0] ? patients[0].id : '';
  return { slug, hospital_id: hid, patient_id: pid };
}

export default function () {
  const base = platformBase();
  const auth = authBase();
  const slug = __ENV.TENANT_SLUG || 'demo';

  group('negative: bad password', () => {
    const r = login(auth, 'admin@demo.local', 'wrong-password-on-purpose');
    check(r, { 'bad login 401': (res) => res.status === 401 });
  });

  group('negative: missing JWT on platform', () => {
    const r = http.get(`${base}/v1/chains`, { headers: { 'X-Tenant-Slug': slug } });
    check(r, { 'no bearer 401': (res) => res.status === 401 });
  });

  function mustTok(res, label) {
    check(res, { [`${label} login 200`]: (r) => r.status === 200 });
    if (res.status !== 200) {
      throw new Error(`${label} login failed: HTTP ${res.status} ${String(res.body).slice(0, 200)}`);
    }
    return JSON.parse(res.body).access_token;
  }

  const adminTok = mustTok(login(auth, 'admin@demo.local', demoPassword), 'admin');
  const staffTok = mustTok(login(auth, 'staff@demo.local', demoPassword), 'staff');
  const billingTok = mustTok(login(auth, 'billing@demo.local', demoPassword), 'billing');
  const labTok = mustTok(login(auth, 'lab@demo.local', demoPassword), 'lab');
  const doctorTok = mustTok(login(auth, 'doctor@demo.local', demoPassword), 'doctor');
  const nurseTok = mustTok(login(auth, 'nurse@demo.local', demoPassword), 'nurse');
  const pharmTok = mustTok(login(auth, 'pharmacy@demo.local', demoPassword), 'pharmacy');
  const boardTok = mustTok(login(auth, 'board@demo.local', demoPassword), 'board');
  const patientTok = mustTok(login(auth, 'patient@demo.local', demoPassword), 'patient');

  group('negative: patient cannot create chain', () => {
    const r = http.post(
      `${base}/v1/chains`,
      JSON.stringify({ slug: `k6-deny-${Date.now()}`, name: 'denied' }),
      {
        headers: {
          ...authHeaders(patientTok, slug),
          'X-Request-Id': rid(),
        },
      },
    );
    check(r, { 'patient POST chains 403': (res) => res.status === 403 });
  });

  const ctx = loadSeedOrDiscover(base, slug, adminTok, staffTok);
  const hid = ctx.hospital_id;
  let pid = ctx.patient_id;
  if (!hid) {
    throw new Error('journey: no hospital (tenant empty?)');
  }
  if (!pid) {
    const pr = http.get(`${base}/v1/hospitals/${hid}/patients?limit=1`, { headers: authHeaders(staffTok, ctx.slug) });
    if (pr.status === 200) {
      try {
        const pts = JSON.parse(pr.body);
        if (Array.isArray(pts) && pts.length > 0) {
          pid = pts[0].id;
        }
      } catch {
        /* ignore */
      }
    }
  }
  if (!pid) {
    throw new Error('journey: need at least one patient in tenant (run migrations / stress seed)');
  }
  const useSlug = ctx.slug;

  group('role reads: admin / board / staff', () => {
    const a = http.get(`${base}/v1/chains`, { headers: authHeaders(adminTok, useSlug) });
    check(a, { 'admin chains 200': (res) => res.status === 200 });
    const b = http.get(`${base}/v1/chains`, { headers: authHeaders(boardTok, useSlug) });
    check(b, { 'board chains 200': (res) => res.status === 200 });
    const s = http.get(`${base}/v1/hospitals/${hid}/patients?q=demo&limit=20`, {
      headers: authHeaders(staffTok, useSlug),
    });
    check(s, { 'staff patient search 200': (res) => res.status === 200 });
  });

  group('ADT: encounter + transfer + discharge (doctor)', () => {
    const cu = http.get(`${base}/v1/hospitals/${hid}/care-units`, { headers: authHeaders(staffTok, useSlug) });
    check(cu, { 'care-units 200': (res) => res.status === 200 });
    const units = JSON.parse(cu.body);
    const u0 = units[0] && units[0].id;
    const u1 = units[1] && units[1].id;
    const encBody = u0
      ? JSON.stringify({ clinical_notes: 'k6 ADT', care_unit_id: u0 })
      : JSON.stringify({ clinical_notes: 'k6 ADT' });
    const enc = http.post(`${base}/v1/hospitals/${hid}/patients/${pid}/encounters`, encBody, {
      headers: { ...authHeaders(doctorTok, useSlug), 'X-Request-Id': rid() },
    });
    check(enc, { 'create encounter 201': (res) => res.status === 201 });
    if (enc.status !== 201) {
      return;
    }
    const encId = JSON.parse(enc.body).id;
    if (u0 && u1) {
      const tr = http.post(
        `${base}/v1/hospitals/${hid}/encounters/${encId}/transfer`,
        JSON.stringify({ to_care_unit_id: u1, note: 'k6 transfer' }),
        { headers: { ...authHeaders(nurseTok, useSlug), 'X-Request-Id': rid() } },
      );
      check(tr, { 'transfer 204': (res) => res.status === 204 });
      const ev = http.get(`${base}/v1/hospitals/${hid}/encounters/${encId}/location-events`, {
        headers: authHeaders(staffTok, useSlug),
      });
      check(ev, { 'location-events 200': (res) => res.status === 200 });
    }
    const dis = http.post(
      `${base}/v1/hospitals/${hid}/encounters/${encId}/discharge`,
      JSON.stringify({ clinical_notes: 'k6 discharge' }),
      { headers: { ...authHeaders(doctorTok, useSlug), 'X-Request-Id': rid() } },
    );
    check(dis, { 'discharge 204': (res) => res.status === 204 });
  });

  group('lab: create order + complete result', () => {
    const lo = http.post(
      `${base}/v1/hospitals/${hid}/patients/${pid}/lab-orders`,
      JSON.stringify({ test_code: 'K6', test_name: 'k6 stress panel' }),
      { headers: { ...authHeaders(doctorTok, useSlug), 'X-Request-Id': rid() } },
    );
    check(lo, { 'lab create 201': (res) => res.status === 201 });
    if (lo.status !== 201) {
      return;
    }
    const labId = JSON.parse(lo.body).id;
    const patch = http.patch(
      `${base}/v1/hospitals/${hid}/lab-orders/${labId}/result`,
      JSON.stringify({ result_text: 'k6 result OK' }),
      { headers: { ...authHeaders(labTok, useSlug), 'X-Request-Id': rid() } },
    );
    check(patch, { 'lab complete 204': (res) => res.status === 204 });
  });

  group('pharmacy: create + verify + dispense', () => {
    const po = http.post(
      `${base}/v1/hospitals/${hid}/patients/${pid}/pharmacy-orders`,
      JSON.stringify({
        drug_name: 'k6-stress-drug',
        quantity_ordered: 2,
        unit: 'tablet',
      }),
      { headers: { ...authHeaders(doctorTok, useSlug), 'X-Request-Id': rid() } },
    );
    check(po, { 'pharmacy create 201': (res) => res.status === 201 });
    if (po.status !== 201) {
      return;
    }
    const poid = JSON.parse(po.body).id;
    const v = http.patch(
      `${base}/v1/hospitals/${hid}/pharmacy-orders/${poid}`,
      JSON.stringify({ status: 'verified' }),
      { headers: { ...authHeaders(pharmTok, useSlug), 'X-Request-Id': rid() } },
    );
    check(v, { 'pharmacy verified 200': (res) => res.status === 200 });
    const d = http.patch(
      `${base}/v1/hospitals/${hid}/pharmacy-orders/${poid}`,
      JSON.stringify({ status: 'dispensed', pharmacist_note: 'k6' }),
      { headers: { ...authHeaders(pharmTok, useSlug), 'X-Request-Id': rid() } },
    );
    check(d, { 'pharmacy dispensed 200': (res) => res.status === 200 });
  });

  group('billing: draft bill + issue + cash payment', () => {
    const bill = http.post(
      `${base}/v1/hospitals/${hid}/patients/${pid}/bills`,
      JSON.stringify({
        lines: [{ description: 'k6 line', quantity: 1, unit_price_cents: 100 }],
      }),
      { headers: { ...authHeaders(billingTok, useSlug), 'X-Request-Id': rid() } },
    );
    check(bill, { 'create bill 201': (res) => res.status === 201 });
    if (bill.status !== 201) {
      return;
    }
    const billId = JSON.parse(bill.body).id;
    const iss = http.post(
      `${base}/v1/hospitals/${hid}/bills/${billId}/issue`,
      '{}',
      { headers: { ...authHeaders(billingTok, useSlug), 'X-Request-Id': rid() } },
    );
    check(iss, { 'issue 204': (res) => res.status === 204 });
    const pay = http.post(
      `${base}/v1/hospitals/${hid}/bills/${billId}/payments`,
      JSON.stringify({ amount_cents: 100, note: 'k6 cash' }),
      { headers: { ...authHeaders(billingTok, useSlug), 'X-Request-Id': rid() } },
    );
    check(pay, { 'payment 204': (res) => res.status === 204 });
  });

  sleep(0.3);
}
