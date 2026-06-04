#!/usr/bin/env bash
# IPD end-to-end stress / load driver (bash + curl + jq + optional python3).
#
# What it does (phases):
#   0) Preflight (curl, jq, optional python3 / psql / docker)
#   1) Seed N platform tenants via SQL (no HTTP API for tenants in this repo)
#   2) Login demo accounts for every platform JWT role (migrations seed)
#   3) Per-tenant topology: 1–4 chains, 5–30 hospitals each (admin JWT)
#   4) Provision extra hospital operator accounts (admin API) — default 20
#   5) Bulk patients via async EMR CSV import (staff JWT) — chunked for stability
#   6) Positive + negative API probes across platform + auth
#   7) Traffic ramp: moderate → spike → extreme → cool-down (hits GET-heavy endpoints;
#      use direct platform URL to avoid Kong OSS rate limits during load)
#
# Quick smoke on Mac (defaults are conservative):
#   STRESS_LEVEL=smoke ./scripts/stress-test.sh
#
# Heavier local run (still not full 500k unless you raise counts):
#   STRESS_TENANT_COUNT=20 STRESS_TOTAL_PATIENTS=50000 ./scripts/stress-test.sh
#
# Environment (important):
#   STRESS_PLATFORM_BASE   default http://127.0.0.1:8080  (recommended: bypass Kong for load)
#   STRESS_AUTH_BASE       default http://127.0.0.1:8081
#   STRESS_KONG_BASE       optional http://127.0.0.1:8000 — short probe only (rate-limited)
#   STRESS_PG_CMD          shell command prefix to run psql on platform DB, e.g.
#                            'docker compose exec -T postgres psql -U ipd -d ipd -v ON_ERROR_STOP=1 -c'
#                          If empty, script tries: psql "$STRESS_DATABASE_URL" -v ON_ERROR_STOP=1 -c
#   STRESS_DATABASE_URL    default postgres://ipd:ipd@127.0.0.1:5432/ipd?sslmode=disable
#   STRESS_DEMO_PASSWORD   default DemoHospital123! (matches auth migrations)
#   STRESS_SKIP_TENANT_SQL  set to 1 to skip INSERT tenants (they must already exist)
#   STRESS_TENANT_PREFIX    default stress (slugs stress-001 ..)
#
# Full-scale knobs (use on beefy infra, not a laptop):
#   STRESS_TENANT_COUNT=100 STRESS_CHAINS_MIN=1 STRESS_CHAINS_MAX=4 STRESS_HOSPITALS_MIN=5 STRESS_HOSPITALS_MAX=30
#   STRESS_TOTAL_PATIENTS=500000 STRESS_CSV_CHUNK_ROWS=20000 STRESS_IMPORT_PARALLEL=4
#
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
GEN_PY="$ROOT/scripts/gen_emr_patients_csv.py"

: "${STRESS_LEVEL:=smoke}" # smoke | full
: "${STRESS_PLATFORM_BASE:=http://127.0.0.1:8080}"
: "${STRESS_AUTH_BASE:=http://127.0.0.1:8081}"
: "${STRESS_KONG_BASE:=http://127.0.0.1:8000}"
: "${STRESS_DATABASE_URL:=postgres://ipd:ipd@127.0.0.1:5432/ipd?sslmode=disable}"
: "${STRESS_DEMO_PASSWORD:=DemoHospital123!}"
: "${STRESS_SKIP_TENANT_SQL:=0}"
: "${STRESS_TENANT_PREFIX:=stress}"
: "${STRESS_RUN_STAMP:=$(date +%s)}"
: "${STRESS_MEMBER_COUNT:=20}"
: "${STRESS_CSV_CHUNK_ROWS:=5000}"
: "${STRESS_IMPORT_PARALLEL:=2}"
: "${STRESS_RAMP_MODERATE_WORKERS:=6}"
: "${STRESS_RAMP_MODERATE_SEC:=12}"
: "${STRESS_RAMP_SPIKE_WORKERS:=24}"
: "${STRESS_RAMP_SPIKE_SEC:=10}"
: "${STRESS_RAMP_EXTREME_WORKERS:=64}"
: "${STRESS_RAMP_EXTREME_SEC:=8}"
: "${STRESS_RAMP_COOLDOWN_WORKERS:=10}"
: "${STRESS_RAMP_COOLDOWN_SEC:=10}"
#
# Heavy HTTP load (100k+ requests, per-role journeys): install k6, then ./scripts/run-stress-k6.sh
# (scripts/stress-k6-journeys.js + stress-k6-flood.js). For traffic via Kong :8000, raise limits in
# deploy/kong/kong.yml and set RATE_LIMIT_PER_IP_PER_MIN in .env if auth logins are throttled.

if [[ "$STRESS_LEVEL" == "smoke" ]]; then
  : "${STRESS_TENANT_COUNT:=3}"
  : "${STRESS_CHAINS_MIN:=1}"
  : "${STRESS_CHAINS_MAX:=2}"
  : "${STRESS_HOSPITALS_MIN:=2}"
  : "${STRESS_HOSPITALS_MAX:=5}"
  : "${STRESS_TOTAL_PATIENTS:=800}"
elif [[ "$STRESS_LEVEL" == "full" ]]; then
  : "${STRESS_TENANT_COUNT:=100}"
  : "${STRESS_CHAINS_MIN:=1}"
  : "${STRESS_CHAINS_MAX:=4}"
  : "${STRESS_HOSPITALS_MIN:=5}"
  : "${STRESS_HOSPITALS_MAX:=30}"
  : "${STRESS_TOTAL_PATIENTS:=50000}"
else
  echo "Unknown STRESS_LEVEL=$STRESS_LEVEL (use smoke|full)" >&2
  exit 1
fi

WORKDIR="${STRESS_WORKDIR:-/tmp/ipd-stress-$STRESS_RUN_STAMP}"
mkdir -p "$WORKDIR"
STATE_JSON="$WORKDIR/state.json"
HOSP_LIST="$WORKDIR/hospitals.tsv"
LOG="$WORKDIR/stress.log"

exec > >(tee -a "$LOG") 2>&1

log() { echo "[$(date +%H:%M:%S)] $*"; }
die() { echo "ERROR: $*" >&2; exit 1; }

# One-line JWT from file (strip line endings only — do not remove spaces inside the token).
jwt_from_file() {
  local f=$1
  [[ -f "$f" ]] || die "missing JWT file: $f"
  tr -d '\n\r' <"$f"
}

need_cmd() { command -v "$1" >/dev/null 2>&1 || die "missing required command: $1"; }

random_between() {
  local lo=$1 hi=$2
  echo $((RANDOM % (hi - lo + 1) + lo))
}

preflight() {
  need_cmd curl
  need_cmd jq
  log "WORKDIR=$WORKDIR"
  log "STRESS_LEVEL=$STRESS_LEVEL tenants=$STRESS_TENANT_COUNT patients_total=$STRESS_TOTAL_PATIENTS"
  curl -fsS "$STRESS_PLATFORM_BASE/healthz" >/dev/null || die "platform healthz failed ($STRESS_PLATFORM_BASE)"
  curl -fsS "$STRESS_AUTH_BASE/healthz" >/dev/null || die "auth healthz failed ($STRESS_AUTH_BASE)"
  if [[ ! -f "$GEN_PY" ]]; then
    die "missing $GEN_PY"
  fi
  chmod +x "$GEN_PY" 2>/dev/null || true
}

psql_exec() {
  local sql=$1
  if [[ -n "${STRESS_PG_CMD:-}" ]]; then
    # shellcheck disable=SC2086
    eval "$STRESS_PG_CMD" "\"$sql\""
    return
  fi
  if command -v psql >/dev/null 2>&1; then
    psql "$STRESS_DATABASE_URL" -v ON_ERROR_STOP=1 -c "$sql"
    return
  fi
  if command -v docker >/dev/null 2>&1 && [[ -f "$ROOT/docker-compose.yml" ]]; then
    (cd "$ROOT" && docker compose exec -T postgres psql -U ipd -d ipd -v ON_ERROR_STOP=1 -c "$sql")
    return
  fi
  die "No psql and no STRESS_PG_CMD — install psql, set STRESS_DATABASE_URL, or use docker compose from $ROOT"
}

seed_tenants() {
  local _tcheck
  printf -v _tcheck "%s-%03d" "$STRESS_TENANT_PREFIX" 1
  if [[ "$STRESS_SKIP_TENANT_SQL" == "1" ]]; then
    log "Skipping tenant SQL (STRESS_SKIP_TENANT_SQL=1)"
    if curl -fsS -o /dev/null -H "X-Tenant-Slug: $_tcheck" "$STRESS_PLATFORM_BASE/v1/tenant"; then
      log "Verified tenant slug $_tcheck"
    else
      curl -fsS -H "X-Tenant-Slug: demo" "$STRESS_PLATFORM_BASE/v1/tenant" >/dev/null \
        || die "No tenant $_tcheck or demo — insert tenants or run without STRESS_SKIP_TENANT_SQL"
      log "WARN: $_tcheck missing; demo tenant responds OK"
    fi
    return
  fi
  log "Seeding $STRESS_TENANT_COUNT tenants ($STRESS_TENANT_PREFIX-###) via SQL"
  local sql
  sql="INSERT INTO tenants (slug, name)
       SELECT '$STRESS_TENANT_PREFIX-' || LPAD(gs::text, 3, '0'),
              'Stress tenant ' || gs
       FROM generate_series(1, ${STRESS_TENANT_COUNT}) AS gs
       ON CONFLICT (slug) DO NOTHING;"
  psql_exec "$sql"
  curl -fsS -H "X-Tenant-Slug: $_tcheck" "$STRESS_PLATFORM_BASE/v1/tenant" >/dev/null \
    || die "GET /v1/tenant for $_tcheck failed (API cannot see new tenants?)"
}

login_save() {
  local email=$1 out=$2
  local body http
  body=$(jq -n --arg e "$email" --arg p "$STRESS_DEMO_PASSWORD" '{email:$e,password:$p}')
  http=$(curl -sS -o "$out.body" -w "%{http_code}" -X POST "$STRESS_AUTH_BASE/v1/auth/login" \
    -H 'Content-Type: application/json' -d "$body")
  [[ "$http" == "200" ]] || die "login failed for $email http=$http body=$(cat "$out.body")"
  jq -r .access_token "$out.body" | tr -d '\n\r' >"$out"
  rm -f "$out.body"
}

ensure_role_tokens() {
  log "Logging in seeded demo users (auth migrations)"
  mkdir -p "$WORKDIR/tokens"
  login_save "admin@demo.local" "$WORKDIR/tokens/admin.jwt"
  login_save "staff@demo.local" "$WORKDIR/tokens/staff.jwt"
  login_save "billing@demo.local" "$WORKDIR/tokens/billing.jwt"
  login_save "lab@demo.local" "$WORKDIR/tokens/lab.jwt"
  login_save "doctor@demo.local" "$WORKDIR/tokens/doctor.jwt"
  login_save "nurse@demo.local" "$WORKDIR/tokens/nurse.jwt"
  login_save "pharmacy@demo.local" "$WORKDIR/tokens/pharmacy.jwt"
  login_save "board@demo.local" "$WORKDIR/tokens/board.jwt"
  login_save "patient@demo.local" "$WORKDIR/tokens/patient.jwt"
}

api() {
  # api METHOD path tenant_slug token_file [curl_extra...]
  local method=$1 path=$2 tenant=$3 tokf=$4
  shift 4
  local authh=()
  if [[ -n "$tokf" && -f "$tokf" ]]; then
    authh=(-H "Authorization: Bearer $(jwt_from_file "$tokf")")
  fi
  curl -sS "$@" -X "$method" "$STRESS_PLATFORM_BASE$path" \
    -H "X-Tenant-Slug: $tenant" \
    "${authh[@]}"
}

auth_api() {
  local method=$1 path=$2 tokf=$3
  shift 3
  local authh=()
  if [[ -n "$tokf" && -f "$tokf" ]]; then
    authh=(-H "Authorization: Bearer $(jwt_from_file "$tokf")")
  fi
  curl -sS "$@" -X "$method" "$STRESS_AUTH_BASE$path" "${authh[@]}"
}

jwt_signature_ok_python() {
  local token=$1
  local key=$2
  python3 -c "
import base64, hashlib, hmac, sys
tok, secret = sys.argv[1], sys.argv[2].encode()
parts = tok.split('.')
if len(parts) != 3:
    sys.exit(2)
def b64u(s):
    return base64.urlsafe_b64decode(s + '=' * (-len(s) % 4))
signing = parts[0] + '.' + parts[1]
sig = b64u(parts[2])
dig = hmac.new(secret, signing.encode(), hashlib.sha256).digest()
sys.exit(0 if hmac.compare_digest(dig, sig) else 1)
" "$token" "$key"
}

# Fail fast if platform cannot verify tokens minted by auth (different JWT_SIGNING_KEY or wrong host).
verify_platform_accepts_jwt() {
  local t
  printf -v t "%s-%03d" "$STRESS_TENANT_PREFIX" 1
  local http body tok
  tok=$(jwt_from_file "$WORKDIR/tokens/admin.jwt")
  http=$(curl -sS -o /dev/null -w "%{http_code}" \
    -H "X-Tenant-Slug: $t" \
    -H "Authorization: Bearer $tok" \
    "$STRESS_PLATFORM_BASE/v1/chains")
  [[ "$http" == "200" ]] && return 0

  body=$(curl -sS -H "X-Tenant-Slug: $t" -H "Authorization: Bearer $tok" "$STRESS_PLATFORM_BASE/v1/chains" || true)
  local default_key="dev-dev-dev-dev-dev-dev-dev-dev-dev-dev-dev-32"
  local k validated=0
  for k in "${JWT_SIGNING_KEY:-}" "$default_key"; do
    [[ ${#k} -ge 32 ]] || continue
    if jwt_signature_ok_python "$tok" "$k"; then
      validated=1
      break
    fi
  done
  if [[ "$validated" == "1" ]]; then
    die "Platform returned HTTP $http on GET /v1/chains, but the login token **does** validate as HS256 with a known key (len=${#k}). \
So auth signed the JWT correctly, but STRESS_PLATFORM_BASE=$STRESS_PLATFORM_BASE is almost certainly **not** the same api binary/config as auth (wrong listener on :8080, or api was started with a different JWT_SIGNING_KEY). \
Run: lsof -nP -iTCP:8080 -sTCP:LISTEN  then stop stray processes or use docker compose URLs only."
  fi
  die "Platform rejected the admin JWT (HTTP $http). Body: $body \
Auth: $STRESS_AUTH_BASE platform: $STRESS_PLATFORM_BASE. \
The token does not HMAC-verify with JWT_SIGNING_KEY from your shell (if set) nor the compose default dev key — auth and stress script disagree on the secret. \
docker-compose.yml now sets JWT_SIGNING_KEY once via \${JWT_SIGNING_KEY:-$default_key} for **both** api and auth: put that variable in .env and run: docker compose up -d --force-recreate api auth"
}

provision_topology() {
  : >"$HOSP_LIST"
  log "Provisioning chains/hospitals (admin JWT) — this can take a while"
  local -a state
  state=()
  for ((ti = 1; ti <= STRESS_TENANT_COUNT; ti++)); do
    printf -v TEN "%s-%03d" "$STRESS_TENANT_PREFIX" "$ti"
    local chains nchains nhosp
    nchains=$(random_between "$STRESS_CHAINS_MIN" "$STRESS_CHAINS_MAX")
    log "tenant=$TEN chains=$nchains"
    for ((ci = 1; ci <= nchains; ci++)); do
      local slug name body resp cid
      slug="c-${STRESS_RUN_STAMP}-${ti}-${ci}"
      name="Chain $slug"
      body=$(jq -n --arg s "$slug" --arg n "$name" '{slug:$s,name:$n}')
      resp=$(api POST "/v1/chains" "$TEN" "$WORKDIR/tokens/admin.jwt" \
        -H 'Content-Type: application/json' -d "$body")
      cid=$(echo "$resp" | jq -r .id)
      [[ "$cid" != "null" && -n "$cid" ]] || die "create chain failed: $resp"
      nhosp=$(random_between "$STRESS_HOSPITALS_MIN" "$STRESS_HOSPITALS_MAX")
      for ((hi = 1; hi <= nhosp; hi++)); do
        local hbody hres hid hcode hname
        hcode="H-${ti}-${ci}-${hi}"
        hname="Hospital $hcode"
        hbody=$(jq -n --arg n "$hname" --arg c "$hcode" '{name:$n,code:$c}')
        hres=$(api POST "/v1/chains/${cid}/hospitals" "$TEN" "$WORKDIR/tokens/admin.jwt" \
          -H 'Content-Type: application/json' -d "$hbody")
        hid=$(echo "$hres" | jq -r .id)
        [[ "$hid" != "null" && -n "$hid" ]] || die "create hospital failed: $hres"
        echo -e "${TEN}\t${hid}\t${cid}" >>"$HOSP_LIST"
      done
    done
  done
  local hc
  hc=$(wc -l <"$HOSP_LIST" | tr -d ' ')
  log "Total hospitals provisioned: $hc (see $HOSP_LIST)"
}

provision_members() {
  log "Creating $STRESS_MEMBER_COUNT operator accounts (admin API)"
  local admin_tok="$WORKDIR/tokens/admin.jwt"
  local i email body http
  for ((i = 1; i <= STRESS_MEMBER_COUNT; i++)); do
    email="stress.op.${STRESS_RUN_STAMP}.${i}@example.com"
    body=$(jq -n \
      --arg e "$email" \
      --arg p "StressPass-${STRESS_RUN_STAMP}-$i-XX" \
      --arg r "staff" \
      '{email:$e,password:$p,role:$r}')
    http=$(curl -sS -o "$WORKDIR/member.$i.json" -w "%{http_code}" -X POST "$STRESS_AUTH_BASE/v1/auth/users" \
      -H "Authorization: Bearer $(jwt_from_file "$admin_tok")" \
      -H 'Content-Type: application/json' \
      -d "$body")
    [[ "$http" == "201" || "$http" == "409" ]] || die "admin create user failed http=$http body=$(cat "$WORKDIR/member.$i.json")"
  done
}

pick_first_hospital() {
  head -1 "$HOSP_LIST"
}

patient_csv_imports() {
  command -v python3 >/dev/null 2>&1 || die "python3 required for EMR CSV patient generation"
  local total="$STRESS_TOTAL_PATIENTS"
  [[ "$total" -gt 0 ]] || { log "STRESS_TOTAL_PATIENTS=0 — skip imports"; return; }
  local lines
  lines=$(wc -l <"$HOSP_LIST" | tr -d ' ')
  [[ "$lines" -ge 1 ]] || die "no hospitals in $HOSP_LIST"
  local per=$((total / lines))
  [[ "$per" -ge 1 ]] || per=1
  log "Distributing ~$per patients per hospital ($total requested, $lines hospitals → adjusted total $((per * lines)))"
  local chunk="$STRESS_CSV_CHUNK_ROWS"
  local pdir="$WORKDIR/csv"
  mkdir -p "$pdir"

  import_one_hospital() {
    local line=$1
    IFS=$'\t' read -r TEN HID CID <<<"$line"
    local staff_tok="$WORKDIR/tokens/staff.jwt"
    local done=0 goal=$per
    while [[ "$done" -lt "$goal" ]]; do
      local batch=$((goal - done))
      [[ "$batch" -gt "$chunk" ]] && batch=$chunk
      local csv="$pdir/${TEN}_${HID}_${done}.csv"
      local regpre="S${STRESS_RUN_STAMP//-/}"
      regpre="${regpre}${HID:0:8}"
      python3 "$GEN_PY" --count "$batch" --reg-prefix "${regpre}-" --start-index "$done" --output "$csv"
      local rid batch_id resp http
      rid="$(uuidgen 2>/dev/null || echo "rid-$RANDOM-$RANDOM")"
      resp=$(curl -sS -w "\n%{http_code}" -X POST \
        "$STRESS_PLATFORM_BASE/v1/hospitals/${HID}/patients/import-csv?async=1" \
        -H "X-Tenant-Slug: $TEN" \
        -H "Authorization: Bearer $(jwt_from_file "$staff_tok")" \
        -H "X-Request-Id: $rid" \
        -F "file=@${csv};type=text/csv" \
        -F "async=1")
      http=$(echo "$resp" | tail -n1)
      body=$(echo "$resp" | sed '$d')
      [[ "$http" == "202" ]] || die "async import not accepted http=$http body=$body"
      batch_id=$(echo "$body" | jq -r .batch_id)
      local st="pending" bjson
      for _ in $(seq 1 600); do
        bjson=$(api GET "/v1/import-batches/${batch_id}" "$TEN" "$staff_tok")
        st=$(echo "$bjson" | jq -r .status)
        [[ "$st" == "completed" || "$st" == "failed" ]] && break
        sleep 0.5
      done
      [[ "$st" == "completed" ]] || die "import batch $batch_id status=$st body=$bjson"
      done=$((done + batch))
      rm -f "$csv"
    done
    log "finished imports for hospital $HID tenant=$TEN rows~$per"
  }

  while IFS= read -r line; do
    [[ -z "${line// }" ]] && continue
    import_one_hospital "$line" &
    while [[ $(jobs -pr 2>/dev/null | wc -l | tr -d ' ') -ge $STRESS_IMPORT_PARALLEL ]]; do
      sleep 0.3
    done
  done <"$HOSP_LIST"
  wait || true
}

positive_journeys() {
  log "Positive journeys (single hospital slice)"
  local line t hid cid
  line=$(pick_first_hospital)
  IFS=$'\t' read -r t hid cid <<<"$line"
  local adm="$WORKDIR/tokens/admin.jwt"
  local stf="$WORKDIR/tokens/staff.jwt"
  local bill="$WORKDIR/tokens/billing.jwt"
  local lab="$WORKDIR/tokens/lab.jwt"
  local doc="$WORKDIR/tokens/doctor.jwt"
  local ph="$WORKDIR/tokens/pharmacy.jwt"
  local nur="$WORKDIR/tokens/nurse.jwt"

  # Org unit (admin)
  local ou_body ou_resp ou_id
  ou_body=$(jq -n --arg n "Stress OU" --arg p "stress.${STRESS_RUN_STAMP}.ou" '{name:$n,path:$p}')
  ou_resp=$(api POST "/v1/org-units" "$t" "$adm" -H 'Content-Type: application/json' -d "$ou_body")
  ou_id=$(echo "$ou_resp" | jq -r .id)

  api GET "/v1/org-units" "$t" "$stf" | jq 'length' >/dev/null
  api GET "/v1/org-units/${ou_id}" "$t" "$stf" | jq -r .id | grep -q "$ou_id"

  # Chains / hospitals reads
  api GET "/v1/chains" "$t" "$stf" | jq 'length' >/dev/null
  api GET "/v1/chains/${cid}/hospitals" "$t" "$stf" | jq 'length' >/dev/null
  api GET "/v1/hospitals/${hid}" "$t" "$stf" | jq -r .hospital.id | grep -q "$hid"

  # Service catalog + care unit (billing / staff)
  local cat_body cat_id cu_body cu_id
  cat_body=$(jq -n '{code:"LAB-CBC",name:"CBC panel",unit_price_cents:45000}')
  cat_id=$(api POST "/v1/hospitals/${hid}/service-catalog" "$t" "$bill" -H 'Content-Type: application/json' -d "$cat_body" | jq -r .id)
  cu_body=$(jq -n '{unit_type:"ward",name:"ICU-A",code:"ICU-A-1","bed_capacity":20}')
  cu_id=$(api POST "/v1/hospitals/${hid}/care-units" "$t" "$stf" -H 'Content-Type: application/json' -d "$cu_body" | jq -r .id)

  # Walk-in patient (staff)
  local pbody pres pid
  pbody=$(jq -n \
    --arg n "Walkin Stress" \
    --arg ph "9191919191" \
    '{display_name:$n,phone:$ph,gender:"male",date_of_birth:"1999-01-01",contact_email:""}')
  pres=$(api POST "/v1/hospitals/${hid}/patients/register" "$t" "$stf" -H 'Content-Type: application/json' -d "$pbody")
  pid=$(echo "$pres" | jq -r .id)

  api GET "/v1/hospitals/${hid}/patients?limit=50" "$t" "$stf" | jq 'length' >/dev/null
  api GET "/v1/hospitals/${hid}/patients/${pid}" "$t" "$doc" | jq -r .id | grep -q "$pid"

  # Encounter (doctor) + location events + transfer (staff) + discharge (doctor)
  local enc_body enc_id tr_body
  enc_body=$(jq -n --arg cu "$cu_id" '{clinical_notes:"stress",care_unit_id:$cu}')
  enc_id=$(api POST "/v1/hospitals/${hid}/patients/${pid}/encounters" "$t" "$doc" -H 'Content-Type: application/json' -d "$enc_body" | jq -r .id)
  api GET "/v1/hospitals/${hid}/patients/${pid}/encounters" "$t" "$nur" | jq 'length' >/dev/null

  api GET "/v1/hospitals/${hid}/encounters/${enc_id}/location-events" "$t" "$stf" | jq 'length' >/dev/null

  # second care unit for transfer
  local cu2_body cu2_id
  cu2_body=$(jq -n '{unit_type:"ward",name:"Ward-B",code:"WARD-B-1","bed_capacity":10}')
  cu2_id=$(api POST "/v1/hospitals/${hid}/care-units" "$t" "$stf" -H 'Content-Type: application/json' -d "$cu2_body" | jq -r .id)
  tr_body=$(jq -n --arg cu "$cu2_id" '{to_care_unit_id:$cu,note:"stress transfer"}')
  local http_tr
  http_tr=$(curl -sS -o /dev/null -w "%{http_code}" -X POST "$STRESS_PLATFORM_BASE/v1/hospitals/${hid}/encounters/${enc_id}/transfer" \
    -H "X-Tenant-Slug: $t" \
    -H "Authorization: Bearer $(jwt_from_file "$stf")" \
    -H 'Content-Type: application/json' \
    -d "$tr_body")
  [[ "$http_tr" == "204" ]] || die "transfer expected 204 got $http_tr"

  # Lab order + result (freetext test — catalog item above is not lab-kind)
  local lo_body lo_id http_lab
  lo_body=$(jq -n --arg e "$enc_id" '{encounter_id:$e,test_code:"CBC",test_name:"Complete blood count"}')
  lo_id=$(api POST "/v1/hospitals/${hid}/patients/${pid}/lab-orders" "$t" "$doc" -H 'Content-Type: application/json' -d "$lo_body" | jq -r .id)
  api GET "/v1/hospitals/${hid}/patients/${pid}/lab-orders" "$t" "$lab" | jq 'length' >/dev/null
  http_lab=$(curl -sS -o /dev/null -w "%{http_code}" -X PATCH "$STRESS_PLATFORM_BASE/v1/hospitals/${hid}/lab-orders/${lo_id}/result" \
    -H "X-Tenant-Slug: $t" \
    -H "Authorization: Bearer $(jwt_from_file "$lab")" \
    -H 'Content-Type: application/json' \
    -d '{"result_text":"WNL"}')
  [[ "$http_lab" == "204" ]] || die "lab result expected 204 got $http_lab"

  # Pharmacy — freetext drug
  local ph_body ph_id
  ph_body=$(jq -n --arg e "$enc_id" '{encounter_id:$e,drug_name:"Paracetamol 500",unit:"tablet"}')
  ph_id=$(api POST "/v1/hospitals/${hid}/patients/${pid}/pharmacy-orders" "$t" "$doc" -H 'Content-Type: application/json' -d "$ph_body" | jq -r .id)
  api GET "/v1/hospitals/${hid}/patients/${pid}/pharmacy-orders" "$t" "$ph" | jq 'length' >/dev/null
  api GET "/v1/hospitals/${hid}/pharmacy-orders" "$t" "$ph" | jq 'length' >/dev/null
  api PATCH "/v1/hospitals/${hid}/pharmacy-orders/${ph_id}" "$t" "$ph" \
    -H 'Content-Type: application/json' -d '{"status":"dispensed"}' | jq . >/dev/null

  # Billing
  local bill_body bill_id bdoc http_iss http_pay
  bill_body=$(jq -n --arg e "$enc_id" '{encounter_id:$e,lines:[{description:"Consult",quantity:1,"unit_price_cents":50000}]}')
  bill_id=$(api POST "/v1/hospitals/${hid}/patients/${pid}/bills" "$t" "$bill" -H 'Content-Type: application/json' -d "$bill_body" | jq -r .id)
  api GET "/v1/hospitals/${hid}/patients/${pid}/bills" "$t" "$bill" | jq 'length' >/dev/null
  bdoc=$(api GET "/v1/hospitals/${hid}/bills/${bill_id}" "$t" "$bill")
  echo "$bdoc" | jq -r .bill.id | grep -q "$bill_id"
  http_iss=$(curl -sS -o /dev/null -w "%{http_code}" -X POST "$STRESS_PLATFORM_BASE/v1/hospitals/${hid}/bills/${bill_id}/issue" \
    -H "X-Tenant-Slug: $t" -H "Authorization: Bearer $(jwt_from_file "$bill")")
  [[ "$http_iss" == "204" ]] || die "issue bill expected 204 got $http_iss"
  http_pay=$(curl -sS -o /dev/null -w "%{http_code}" -X POST "$STRESS_PLATFORM_BASE/v1/hospitals/${hid}/bills/${bill_id}/payments" \
    -H "X-Tenant-Slug: $t" \
    -H "Authorization: Bearer $(jwt_from_file "$bill")" \
    -H 'Content-Type: application/json' \
    -d '{"amount_cents":50000}')
  [[ "$http_pay" == "204" ]] || die "payment expected 204 got $http_pay"

  local http_dc
  http_dc=$(curl -sS -o /dev/null -w "%{http_code}" -X POST "$STRESS_PLATFORM_BASE/v1/hospitals/${hid}/encounters/${enc_id}/discharge" \
    -H "X-Tenant-Slug: $t" \
    -H "Authorization: Bearer $(jwt_from_file "$doc")" \
    -H 'Content-Type: application/json' \
    -d '{"clinical_notes":"ok"}')
  [[ "$http_dc" == "204" ]] || die "discharge expected 204 got $http_dc"

  # Auth journeys
  auth_api GET "/v1/auth/me" "$WORKDIR/tokens/board.jwt" | jq -r .email | grep -q .
  auth_api GET "/v1/auth/users?limit=5" "$WORKDIR/tokens/admin.jwt" | jq '.items|length' >/dev/null

  log "Positive journeys OK on tenant=$t hospital=$hid"
}

negative_journeys() {
  log "Negative / misuse probes"
  local line t hid
  line=$(pick_first_hospital)
  IFS=$'\t' read -r t hid _ <<<"$line"
  local http body
  http=$(curl -sS -o /dev/null -w "%{http_code}" "$STRESS_PLATFORM_BASE/v1/tenant" || true)
  [[ "$http" == "400" ]] || log "WARN: expected 400 without X-Tenant-Slug on /v1/tenant got $http"

  http=$(curl -sS -o /dev/null -w "%{http_code}" -X POST "$STRESS_PLATFORM_BASE/v1/chains" \
    -H "X-Tenant-Slug: $t" \
    -H "Authorization: Bearer $(jwt_from_file "$WORKDIR/tokens/patient.jwt")" \
    -H 'Content-Type: application/json' \
    -d '{"slug":"x","name":"y"}' || true)
  [[ "$http" == "403" ]] || log "WARN: patient creating chain expected 403 got $http"

  body=$(jq -n --arg e "stress.dup.${STRESS_RUN_STAMP}@example.com" --arg p "Password-9" '{email:$e,password:$p}')
  curl -sS -X POST "$STRESS_AUTH_BASE/v1/auth/register" -H 'Content-Type: application/json' -d "$body" | jq . >/dev/null
  http=$(curl -sS -o /dev/null -w "%{http_code}" -X POST "$STRESS_AUTH_BASE/v1/auth/register" -H 'Content-Type: application/json' -d "$body" || true)
  [[ "$http" == "409" ]] || log "WARN: duplicate register expected 409 got $http"

  http=$(curl -sS -o /dev/null -w "%{http_code}" -X POST "$STRESS_AUTH_BASE/v1/auth/login" \
    -H 'Content-Type: application/json' \
    -d '{"email":"admin@demo.local","password":"wrong-password-xxx"}' || true)
  [[ "$http" == "401" ]] || log "WARN: bad login expected 401 got $http"

  http=$(curl -sS -o /dev/null -w "%{http_code}" "$STRESS_AUTH_BASE/v1/auth/me" || true)
  [[ "$http" == "401" ]] || log "WARN: /v1/auth/me without token expected 401 got $http"

  log "Negative probes done (warnings only unless fatal checks added)"
}

kong_short_probe() {
  log "Optional Kong probe (may hit rate limits): $STRESS_KONG_BASE"
  curl -sS -o /dev/null "$STRESS_KONG_BASE/healthz" || log "WARN: kong healthz failed"
  local line t hid
  line=$(pick_first_hospital)
  IFS=$'\t' read -r t hid _ <<<"$line"
  curl -sS -o /dev/null -H "X-Tenant-Slug: $t" \
    -H "Authorization: Bearer $(jwt_from_file "$WORKDIR/tokens/staff.jwt")" \
    "$STRESS_KONG_BASE/v1/hospitals/${hid}" || log "WARN: kong hospital GET failed (rate limit?)"
}

fire_burst() {
  local label=$1 workers=$2 seconds=$3
  log "Traffic: $label — workers=$workers duration=${seconds}s (GET /v1/chains + /healthz mix)"
  local start now
  start=$(date +%s)
  while true; do
    now=$(date +%s)
    [[ $((now - start)) -ge seconds ]] && break
    for ((w = 1; w <= workers; w++)); do
      {
        line=$(sort -R "$HOSP_LIST" 2>/dev/null | head -1 || head -1 "$HOSP_LIST")
        IFS=$'\t' read -r tt _ <<<"$line"
        curl -sS -o /dev/null "$STRESS_PLATFORM_BASE/healthz" || true
        curl -sS -o /dev/null -H "X-Tenant-Slug: $tt" \
          -H "Authorization: Bearer $(jwt_from_file "$WORKDIR/tokens/staff.jwt")" \
          "$STRESS_PLATFORM_BASE/v1/chains" || true
      } &
    done
    wait
  done
}

traffic_ramp() {
  log "Traffic ramp (direct platform — tune workers if your Mac melts)"
  fire_burst "moderate" "$STRESS_RAMP_MODERATE_WORKERS" "$STRESS_RAMP_MODERATE_SEC"
  fire_burst "spike" "$STRESS_RAMP_SPIKE_WORKERS" "$STRESS_RAMP_SPIKE_SEC"
  fire_burst "extreme" "$STRESS_RAMP_EXTREME_WORKERS" "$STRESS_RAMP_EXTREME_SEC"
  fire_burst "cooldown" "$STRESS_RAMP_COOLDOWN_WORKERS" "$STRESS_RAMP_COOLDOWN_SEC"
  fire_burst "moderate-again" "$STRESS_RAMP_MODERATE_WORKERS" "$STRESS_RAMP_MODERATE_SEC"
}

main() {
  preflight
  seed_tenants
  ensure_role_tokens
  verify_platform_accepts_jwt
  provision_topology
  provision_members
  patient_csv_imports
  positive_journeys
  negative_journeys
  kong_short_probe
  traffic_ramp
  log "All phases complete. Artifacts: $WORKDIR"
}

main "$@"
