#!/usr/bin/env bash
# Smoke-test every HTTP route (Kong :8000 or direct API :8080 / auth :8081).
#
# Usage:
#   ./scripts/curl-all-routes.sh
#   BASE=http://localhost:8000 TENANT_SLUG=demo ./scripts/curl-all-routes.sh
#
# Headers: use bash arrays below — do NOT use export HDR='-H Foo: bar' with unquoted $HDR.
#
# Optional:
#   RUN_DESTRUCTIVE=1   — also run auth GDPR self-erasure, auth admin purge, patient purge,
#                         GDPR anonymize, soft-delete patient (DANGEROUS on real DB).
#   RUN_LOGOUT=1        — POST /v1/auth/logout at the end (invalidates refresh for this login).
#
set -u

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BASE="${BASE:-http://localhost:8000}"
TENANT_SLUG="${TENANT_SLUG:-demo}"
DEMO_PASSWORD="${DEMO_PASSWORD:-DemoHospital123!}"

H_CT=( -H 'Content-Type: application/json' )
H_TS=( -H "X-Tenant-Slug: ${TENANT_SLUG}" )

# Usage: echo "$json" | jget "d['access_token']"  (Python expression; JSON root is variable d)
jget() {
  python3 -c "import json,sys; d=json.load(sys.stdin); print($1)"
}

need_json() {
  local url="$1"
  shift
  local body
  body="$(curl -sS "$url" "$@")" || return 1
  if ! echo "$body" | python3 -c 'import json,sys; json.load(sys.stdin)' >/dev/null 2>&1; then
    echo "non-JSON from $url: $body" >&2
    return 1
  fi
  echo "$body"
}

echo "=== GET /healthz (platform via BASE) ==="
curl -sS -i "$BASE/healthz" | head -n 8
echo

echo "=== GET /swagger/index.html ==="
curl -sS -o /dev/null -w 'HTTP %{http_code}\n' "$BASE/swagger/index.html"
echo

echo "=== GET /v1/tenant (no JWT) ==="
curl -sS "${H_TS[@]}" "$BASE/v1/tenant"
echo
echo

echo "=== POST /v1/auth/register ==="
REG_EMAIL="curl-all-routes-$(date +%s)@example.com"
curl -sS -X POST "$BASE/v1/auth/register" "${H_CT[@]}" \
  -d "{\"email\":\"$REG_EMAIL\",\"password\":\"$DEMO_PASSWORD\"}"
echo
echo

echo "=== POST /v1/auth/login (admin) ==="
LOGIN_JSON="$(curl -sS -X POST "$BASE/v1/auth/login" "${H_CT[@]}" \
  -d "$(printf '{"email":"admin@demo.local","password":"%s"}' "$DEMO_PASSWORD")")" || exit 1
TOKEN="$(echo "$LOGIN_JSON" | python3 -c "import json,sys; d=json.load(sys.stdin); t=d.get('access_token'); (t or (sys.exit('login: '+repr(d)))); print(t)")" || exit 1
REFRESH="$(echo "$LOGIN_JSON" | python3 -c "import json,sys; print(json.load(sys.stdin).get('refresh_token',''))")"
H_AUTH=( -H "Authorization: Bearer ${TOKEN}" )

echo "=== GET /v1/tenant (with JWT) ==="
curl -sS "${H_TS[@]}" "${H_AUTH[@]}" "$BASE/v1/tenant"
echo
echo

echo "=== POST /v1/auth/refresh ==="
curl -sS -X POST "$BASE/v1/auth/refresh" "${H_CT[@]}" \
  -d "{\"refresh_token\":\"$REFRESH\"}"
echo
echo

echo "=== GET /v1/auth/me ==="
ME_JSON="$(curl -sS "${H_AUTH[@]}" "$BASE/v1/auth/me")"
echo "$ME_JSON"
ME_ID="$(echo "$ME_JSON" | jget "d['id']")"
echo

echo "=== GET /v1/auth/users ==="
curl -sS "${H_AUTH[@]}" "$BASE/v1/auth/users?limit=5"
echo
echo

echo "=== GET /v1/auth/users?q=admin (email search) ==="
curl -sS "${H_AUTH[@]}" "$BASE/v1/auth/users?limit=10&q=admin"
echo
echo

echo "=== POST /v1/auth/users (admin provision; delete user manually if needed) ==="
PROV_EMAIL="provision-$(date +%s)@example.com"
curl -sS -X POST "$BASE/v1/auth/users" "${H_CT[@]}" "${H_AUTH[@]}" \
  -d "$(printf '{"email":"%s","password":"%s","role":"staff"}' "$PROV_EMAIL" "$DEMO_PASSWORD")"
echo
echo

echo "=== GET /v1/auth/users/{id} (self) ==="
curl -sS "${H_AUTH[@]}" "$BASE/v1/auth/users/$ME_ID"
echo
echo

echo "=== GET /v1/chains ==="
CHAINS_JSON="$(need_json "$BASE/v1/chains" "${H_TS[@]}" "${H_AUTH[@]}")" || exit 1
echo "$CHAINS_JSON"
CHAIN="$(echo "$CHAINS_JSON" | python3 -c "import json,sys; d=json.load(sys.stdin); print(d[0]['id'] if isinstance(d,list) and d else '')" 2>/dev/null)" || CHAIN=""
if [[ -z "${CHAIN:-}" ]]; then
  echo "No chains; POST /v1/chains (admin)"
  SLUG="curl-chain-$(date +%s)"
  CHAIN_JSON="$(curl -sS -X POST "$BASE/v1/chains" "${H_CT[@]}" "${H_TS[@]}" "${H_AUTH[@]}" \
    -d "{\"slug\":\"$SLUG\",\"name\":\"Curl chain\"}")"
  echo "$CHAIN_JSON"
  CHAIN="$(echo "$CHAIN_JSON" | jget "d['id']")"
fi
echo "CHAIN=$CHAIN"
echo

echo "=== GET /v1/chains/{chain_id}/hospitals ==="
HOSP_JSON="$(need_json "$BASE/v1/chains/$CHAIN/hospitals" "${H_TS[@]}" "${H_AUTH[@]}")" || exit 1
echo "$HOSP_JSON"
HOSPITAL="$(echo "$HOSP_JSON" | jget "d[0]['id']")"
echo "HOSPITAL=$HOSPITAL"
echo

echo "=== GET /v1/hospitals/{hospital_id} ==="
curl -sS "${H_TS[@]}" "${H_AUTH[@]}" "$BASE/v1/hospitals/$HOSPITAL"
echo
echo

echo "=== GET /v1/org-units ==="
ORG_LIST="$(curl -sS "${H_TS[@]}" "${H_AUTH[@]}" "$BASE/v1/org-units")"
echo "$ORG_LIST"
ORG_UNIT="$(echo "$ORG_LIST" | python3 -c 'import json,sys; a=json.load(sys.stdin); print(a[0]["id"] if isinstance(a,list) and a else "")' 2>/dev/null || true)"
echo

if [[ -n "$ORG_UNIT" ]]; then
  echo "=== GET /v1/org-units/{org_unit_id} ==="
  curl -sS "${H_TS[@]}" "${H_AUTH[@]}" "$BASE/v1/org-units/$ORG_UNIT"
  echo
  echo
fi

echo "=== POST /v1/org-units (admin) ==="
ORG_NEW="$(curl -sS -X POST "$BASE/v1/org-units" "${H_CT[@]}" "${H_TS[@]}" "${H_AUTH[@]}" \
  -d "{\"name\":\"Curl OU $(date +%s)\",\"path\":\"/curl/$(date +%s)\"}")"
echo "$ORG_NEW"
ORG_NEW_ID="$(echo "$ORG_NEW" | python3 -c "import json,sys; print(json.load(sys.stdin).get('id',''))" 2>/dev/null || true)"
echo

if [[ -n "${ORG_NEW_ID:-}" ]]; then
  echo "=== DELETE /v1/org-units/{org_unit_id} (cleanup curl OU) ==="
  curl -sS -o /dev/null -w 'HTTP %{http_code}\n' -X DELETE "${H_TS[@]}" "${H_AUTH[@]}" \
    "$BASE/v1/org-units/$ORG_NEW_ID"
  echo
fi

echo "=== POST /v1/chains (admin, second chain optional) ==="
curl -sS -X POST "$BASE/v1/chains" "${H_CT[@]}" "${H_TS[@]}" "${H_AUTH[@]}" \
  -d "{\"slug\":\"curl-extra-$(date +%s)\",\"name\":\"Extra\"}"
echo
echo

echo "=== POST /v1/chains/{chain_id}/hospitals (admin) ==="
curl -sS -X POST "$BASE/v1/chains/$CHAIN/hospitals" "${H_CT[@]}" "${H_TS[@]}" "${H_AUTH[@]}" \
  -d "{\"name\":\"Curl site\",\"code\":\"C$(date +%s)\"}"
echo
echo

echo "=== GET /v1/hospitals/{id}/patients ==="
curl -sS "${H_TS[@]}" "${H_AUTH[@]}" "$BASE/v1/hospitals/$HOSPITAL/patients?limit=5&offset=0"
echo
echo

echo "=== GET /v1/hospitals/{id}/patients?q=demo (name/MRN/phone search) ==="
curl -sS "${H_TS[@]}" "${H_AUTH[@]}" "$BASE/v1/hospitals/$HOSPITAL/patients?limit=20&q=demo"
echo
echo

PATIENT_SEED="${PATIENT_SEED:-a1000000-0000-4000-8000-000000000001}"
echo "=== GET /v1/hospitals/{id}/patients/{patient_id} (seed Priya) ==="
curl -sS "${H_TS[@]}" "${H_AUTH[@]}" "$BASE/v1/hospitals/$HOSPITAL/patients/$PATIENT_SEED"
echo
echo

echo "=== POST /v1/hospitals/{id}/patients/register ==="
curl -sS -X POST "$BASE/v1/hospitals/$HOSPITAL/patients/register" "${H_CT[@]}" "${H_TS[@]}" "${H_AUTH[@]}" \
  -d '{"display_name":"Curl Walk-in","phone":"919900000099","date_of_birth":"1992-06-01","gender":"female","city_name":"Bengaluru","state_name":"KA","country_name":"IN"}'
echo
echo

CSV_SAMPLE="$ROOT/testdata/emr_patients_sample.csv"
if [[ -f "$CSV_SAMPLE" ]]; then
  echo "=== POST /v1/hospitals/{id}/patients/import-csv (sync) ==="
  curl -sS -X POST "$BASE/v1/hospitals/$HOSPITAL/patients/import-csv" "${H_TS[@]}" "${H_AUTH[@]}" \
    -F "file=@$CSV_SAMPLE"
  echo
  echo
fi

BATCH_SEED="${BATCH_SEED:-d1000000-0000-4000-8000-000000000001}"
echo "=== GET /v1/import-batches/{batch_id} ==="
curl -sS "${H_TS[@]}" "${H_AUTH[@]}" "$BASE/v1/import-batches/$BATCH_SEED"
echo
echo

echo "=== GET /v1/hospitals/{id}/service-catalog ==="
curl -sS "${H_TS[@]}" "${H_AUTH[@]}" "$BASE/v1/hospitals/$HOSPITAL/service-catalog"
echo
echo

echo "=== POST /v1/hospitals/{id}/service-catalog (billing/admin) ==="
curl -sS -X POST "$BASE/v1/hospitals/$HOSPITAL/service-catalog" "${H_CT[@]}" "${H_TS[@]}" "${H_AUTH[@]}" \
  -d "{\"code\":\"CURL-$(date +%s)\",\"name\":\"Curl item\",\"unit_price_cents\":100}"
echo
echo

LAB_PENDING="${LAB_PENDING:-c1000000-0000-4000-8000-000000000002}"
PATIENT_RAHUL="${PATIENT_RAHUL:-a1000000-0000-4000-8000-000000000002}"

echo "=== GET .../care-units ==="
curl -sS "${H_TS[@]}" "${H_AUTH[@]}" "$BASE/v1/hospitals/$HOSPITAL/care-units"
echo
echo

WARD_ID="$(curl -sS "${H_TS[@]}" "${H_AUTH[@]}" "$BASE/v1/hospitals/$HOSPITAL/care-units" | python3 -c "import json,sys
try:
  a=json.load(sys.stdin)
  print(a[0]['id'] if isinstance(a,list) and a else '', end='')
except Exception:
  print('', end='')
" 2>/dev/null || true)"
TO_UNIT_ID="$(curl -sS "${H_TS[@]}" "${H_AUTH[@]}" "$BASE/v1/hospitals/$HOSPITAL/care-units" | python3 -c "import json,sys
try:
  a=json.load(sys.stdin)
  print(a[1]['id'] if isinstance(a,list) and len(a)>1 else '', end='')
except Exception:
  print('', end='')
" 2>/dev/null || true)"

echo "=== POST .../patients/{id}/encounters ==="
if [[ -n "${WARD_ID:-}" ]]; then
  ENC_JSON="$(curl -sS -X POST "$BASE/v1/hospitals/$HOSPITAL/patients/$PATIENT_RAHUL/encounters" "${H_CT[@]}" "${H_TS[@]}" "${H_AUTH[@]}" \
    -d "$(printf '{"clinical_notes":"curl encounter","care_unit_id":"%s"}' "$WARD_ID")")"
else
  ENC_JSON="$(curl -sS -X POST "$BASE/v1/hospitals/$HOSPITAL/patients/$PATIENT_RAHUL/encounters" "${H_CT[@]}" "${H_TS[@]}" "${H_AUTH[@]}" \
    -d '{"clinical_notes":"curl encounter"}')"
fi
echo "$ENC_JSON"
NEW_ENC_ID="$(echo "$ENC_JSON" | python3 -c "import json,sys; print(json.load(sys.stdin).get('id',''))" 2>/dev/null || true)"
echo

echo "=== GET .../patients/{id}/encounters ==="
curl -sS "${H_TS[@]}" "${H_AUTH[@]}" "$BASE/v1/hospitals/$HOSPITAL/patients/$PATIENT_RAHUL/encounters"
echo
echo

if [[ -n "${NEW_ENC_ID:-}" && -n "${TO_UNIT_ID:-}" ]]; then
  echo "=== POST .../encounters/{id}/transfer ==="
  curl -sS -o /dev/null -w 'transfer HTTP %{http_code}\n' -X POST \
    "$BASE/v1/hospitals/$HOSPITAL/encounters/$NEW_ENC_ID/transfer" "${H_CT[@]}" "${H_TS[@]}" "${H_AUTH[@]}" \
    -d "$(printf '{"to_care_unit_id":"%s","note":"curl ADT"}' "$TO_UNIT_ID")"
  echo "=== GET .../encounters/{id}/location-events ==="
  curl -sS "${H_TS[@]}" "${H_AUTH[@]}" "$BASE/v1/hospitals/$HOSPITAL/encounters/$NEW_ENC_ID/location-events"
  echo
  echo
fi

if [[ -n "${NEW_ENC_ID:-}" ]]; then
  echo "=== POST .../encounters/{id}/discharge (new encounter) ==="
  curl -sS -o /dev/null -w 'discharge HTTP %{http_code}\n' -X POST \
    "$BASE/v1/hospitals/$HOSPITAL/encounters/$NEW_ENC_ID/discharge" "${H_CT[@]}" "${H_TS[@]}" "${H_AUTH[@]}" \
    -d '{"clinical_notes":"discharged via curl-all-routes"}'
  echo
fi

echo "=== POST .../pharmacy-orders ==="
PO_JSON="$(curl -sS -X POST "$BASE/v1/hospitals/$HOSPITAL/patients/$PATIENT_RAHUL/pharmacy-orders" "${H_CT[@]}" "${H_TS[@]}" "${H_AUTH[@]}" \
  -d '{"drug_name":"Curl acetaminophen","quantity_ordered":10,"unit":"tablet"}')"
echo "$PO_JSON"
PO_ID="$(echo "$PO_JSON" | python3 -c "import json,sys; print(json.load(sys.stdin).get('id',''))" 2>/dev/null || true)"
echo

echo "=== GET .../pharmacy-orders?status=ordered ==="
curl -sS "${H_TS[@]}" "${H_AUTH[@]}" "$BASE/v1/hospitals/$HOSPITAL/pharmacy-orders?status=ordered&limit=20"
echo
echo

if [[ -n "${PO_ID:-}" ]]; then
  echo "=== PATCH .../pharmacy-orders/{id} (verified) ==="
  curl -sS -X PATCH "$BASE/v1/hospitals/$HOSPITAL/pharmacy-orders/$PO_ID" "${H_CT[@]}" "${H_TS[@]}" "${H_AUTH[@]}" \
    -d '{"status":"verified"}'
  echo
  echo
fi

echo "=== POST .../lab-orders ==="
curl -sS -X POST "$BASE/v1/hospitals/$HOSPITAL/patients/$PATIENT_RAHUL/lab-orders" "${H_CT[@]}" "${H_TS[@]}" "${H_AUTH[@]}" \
  -d '{"test_code":"UA","test_name":"Uric Acid"}'
echo
echo

echo "=== GET .../lab-orders ==="
curl -sS "${H_TS[@]}" "${H_AUTH[@]}" "$BASE/v1/hospitals/$HOSPITAL/patients/$PATIENT_RAHUL/lab-orders"
echo
echo

echo "=== PATCH .../lab-orders/{id}/result ==="
curl -sS -X PATCH "$BASE/v1/hospitals/$HOSPITAL/lab-orders/$LAB_PENDING/result" "${H_CT[@]}" "${H_TS[@]}" "${H_AUTH[@]}" \
  -d '{"result_text":"Result entered by curl-all-routes.sh"}'
echo -e "\n(expect 204)"
echo

BILL_DRAFT="${BILL_DRAFT:-b1000000-0000-4000-8000-000000000001}"
PATIENT_SUNITA="${PATIENT_SUNITA:-a1000000-0000-4000-8000-000000000004}"

echo "=== GET .../patients/{id}/bills (invoice list) ==="
curl -sS "${H_TS[@]}" "${H_AUTH[@]}" "$BASE/v1/hospitals/$HOSPITAL/patients/$PATIENT_SUNITA/bills"
echo
echo

echo "=== POST .../patients/{id}/bills (new draft) ==="
NEW_BILL_JSON="$(curl -sS -X POST "$BASE/v1/hospitals/$HOSPITAL/patients/$PATIENT_SUNITA/bills" "${H_CT[@]}" "${H_TS[@]}" "${H_AUTH[@]}" \
  -d '{"lines":[{"description":"Curl line","quantity":1,"unit_price_cents":500}]}')"
echo "$NEW_BILL_JSON"
NEW_BILL_ID="$(echo "$NEW_BILL_JSON" | python3 -c "import json,sys; d=json.load(sys.stdin); print(d.get('id',''))" 2>/dev/null || true)"
echo

if [[ -n "${NEW_BILL_ID:-}" ]]; then
  echo "=== GET .../bills/{bill_id} ==="
  curl -sS "${H_TS[@]}" "${H_AUTH[@]}" "$BASE/v1/hospitals/$HOSPITAL/bills/$NEW_BILL_ID"
  echo
  echo
  echo "=== POST .../bills/{bill_id}/issue ==="
  curl -sS -o /dev/null -w 'issue HTTP %{http_code}\n' -X POST "$BASE/v1/hospitals/$HOSPITAL/bills/$NEW_BILL_ID/issue" "${H_CT[@]}" "${H_TS[@]}" "${H_AUTH[@]}" -d '{}'
  echo "=== POST .../bills/{bill_id}/payments ==="
  curl -sS -X POST "$BASE/v1/hospitals/$HOSPITAL/bills/$NEW_BILL_ID/payments" "${H_CT[@]}" "${H_TS[@]}" "${H_AUTH[@]}" \
    -d '{"amount_cents":500,"note":"curl payment"}'
  echo
  echo
fi

echo "=== GET .../bills/{bill_id} (seed document; read-only) ==="
curl -sS "${H_TS[@]}" "${H_AUTH[@]}" "$BASE/v1/hospitals/$HOSPITAL/bills/$BILL_DRAFT"
echo
echo

echo "=== PATCH .../patients/{id}/auth-user (admin, link patient@demo) ==="
curl -sS -o /dev/null -w 'HTTP %{http_code}\n' -X PATCH \
  "$BASE/v1/hospitals/$HOSPITAL/patients/$PATIENT_SUNITA/auth-user" "${H_CT[@]}" "${H_TS[@]}" "${H_AUTH[@]}" \
  -d '{"auth_user_id":"a2000000-0000-4000-8000-000000000005"}'
echo

echo "=== DELETE .../patients/{id} (soft-delete Vikram seed — skip by default) ==="
Vikram="${PATIENT_VIKRAM:-a1000000-0000-4000-8000-000000000005}"
if [[ "${RUN_DESTRUCTIVE:-}" == "1" ]]; then
  curl -sS -o /dev/null -w 'HTTP %{http_code}\n' -X DELETE "${H_TS[@]}" "${H_AUTH[@]}" \
    "$BASE/v1/hospitals/$HOSPITAL/patients/$Vikram"
else
  echo "(skipped; set RUN_DESTRUCTIVE=1 to soft-delete $Vikram)"
fi
echo

if [[ "${RUN_DESTRUCTIVE:-}" == "1" ]]; then
  echo "=== POST .../purge / gdpr-anonymize / auth GDPR / auth purge (DESTRUCTIVE) ==="
  curl -sS -o /dev/null -w 'purge patient HTTP %{http_code}\n' -X POST \
    "$BASE/v1/hospitals/$HOSPITAL/patients/$PATIENT_SEED/purge" "${H_CT[@]}" "${H_TS[@]}" "${H_AUTH[@]}" \
    -d '{"confirm":"purge"}' || true
  curl -sS -o /dev/null -w 'anonymize HTTP %{http_code}\n' -X POST \
    "$BASE/v1/hospitals/$HOSPITAL/patients/$PATIENT_SEED/gdpr-anonymize" "${H_CT[@]}" "${H_TS[@]}" "${H_AUTH[@]}" \
    -d '{"confirm":"ANONYMIZE_PATIENT"}' || true
  curl -sS -o /dev/null -w 'auth gdpr HTTP %{http_code}\n' -X POST \
    "$BASE/v1/auth/me/gdpr-erasure" "${H_CT[@]}" "${H_AUTH[@]}" \
    -d '{"confirm":"DELETE_MY_ACCOUNT"}' || true
  curl -sS -o /dev/null -w 'auth purge HTTP %{http_code}\n' -X POST \
    "$BASE/v1/auth/users/$ME_ID/purge" "${H_CT[@]}" "${H_AUTH[@]}" \
    -d '{"confirm":"purge"}' || true
else
  echo "(skipped destructive: patient purge, patient anonymize, auth GDPR, admin purge — set RUN_DESTRUCTIVE=1)"
fi
echo

echo "=== PATCH /v1/auth/users/{id} (skip by default — would change admin) ==="
echo "(skipped; run manually if needed)"
echo

echo "=== DELETE /v1/auth/users/{id} (never auto-run) ==="
echo "(skipped)"
echo

if [[ "${RUN_LOGOUT:-}" == "1" ]]; then
  echo "=== POST /v1/auth/logout ==="
  curl -sS -X POST "$BASE/v1/auth/logout" "${H_AUTH[@]}"
  echo
else
  echo "=== POST /v1/auth/logout (skipped; RUN_LOGOUT=1 to run) ==="
fi

echo "=== GET http://localhost:8080/healthz (direct API, optional) ==="
curl -sS --connect-timeout 1 -o /dev/null -w 'direct api healthz HTTP %{http_code}\n' "http://localhost:8080/healthz" || true
echo "=== GET http://localhost:8081/healthz (direct auth, optional) ==="
curl -sS --connect-timeout 1 -o /dev/null -w 'direct auth healthz HTTP %{http_code}\n' "http://localhost:8081/healthz" || true

echo
echo "Done."
