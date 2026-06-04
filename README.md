<<<<<<< HEAD
This is a [Next.js](https://nextjs.org) project bootstrapped with [`create-next-app`](https://nextjs.org/docs/app/api-reference/cli/create-next-app).

## Getting Started

First, run the development server:

```bash
npm run dev
# or
yarn dev
# or
pnpm dev
# or
bun dev
```

Open [http://localhost:3000](http://localhost:3000) with your browser to see the result.

You can start editing the page by modifying `app/page.tsx`. The page auto-updates as you edit the file.

This project uses [`next/font`](https://nextjs.org/docs/app/building-your-application/optimizing/fonts) to automatically optimize and load [Geist](https://vercel.com/font), a new font family for Vercel.

## Learn More

To learn more about Next.js, take a look at the following resources:

- [Next.js Documentation](https://nextjs.org/docs) - learn about Next.js features and API.
- [Learn Next.js](https://nextjs.org/learn) - an interactive Next.js tutorial.

You can check out [the Next.js GitHub repository](https://github.com/vercel/next.js) - your feedback and contributions are welcome!

## Deploy on Vercel

The easiest way to deploy your Next.js app is to use the [Vercel Platform](https://vercel.com/new?utm_medium=default-template&filter=next.js&utm_source=create-next-app&utm_campaign=create-next-app-readme) from the creators of Next.js.

Check out our [Next.js deployment documentation](https://nextjs.org/docs/app/building-your-application/deploying) for more details.
=======
# IPD

Monorepo: **Go** platform API + **auth** service, **Kong** gateway, **Next.js** web app, **Postgres** (platform + auth schemas), optional **Redis** / **Kafka (Redpanda)**.

---

## Repository layout

| Path | Purpose |
|------|---------|
| `cmd/api` | Platform HTTP server (:8080) |
| `cmd/auth` | Auth HTTP server (:8081) |
| `internal/` | Handlers, stores, tenant middleware, telemetry |
| `pkg/` | Shared libraries (rate limit, idempotency, Kafka publisher) |
| `migrations/` | Platform SQL migrations |
| `migrations/auth/` | Auth SQL migrations |
| `deploy/` | Kong config, Postgres init scripts |
| `web/` | Next.js 15 frontend |
| `scripts/` | Smoke tests, k6 stress, coverage helpers |

---

## Product modules (demo scope)

Backend routes live under **`/v1`** (platform) and **`/v1/auth`** (auth). With Compose as shipped, Kong is on **`http://127.0.0.1:8000`** on the Docker host (or **`https://your-host/`** via nginx for the same paths).

### Platform API (`cmd/api` — `internal/httpapi`)

| Module | Capabilities (REST) |
|--------|---------------------|
| **System** | `GET /healthz`, Swagger `/swagger/*`, `GET /v1/tenant` |
| **Org structure** | `GET/POST /v1/org-units`, `GET/DELETE …/:id` |
| **Hospital network** | Chains CRUD, hospitals per chain, `GET /v1/hospitals/:id` |
| **Patients & EMR** | Walk-in register, CSV import, list/search/get, soft-delete, purge, GDPR anonymize, import batch status |
| **ADT / care delivery** | Care units, encounters (create/list), transfer, location events, discharge |
| **Labs** | Create/list patient lab orders, complete result (`PATCH …/result`) |
| **Pharmacy** | Patient + hospital-wide pharmacy orders, create, status patch (verify/dispense) |
| **Billing** | Service catalog, patient bills, issue bill, cash payment, get bill document |

### Auth service (`cmd/auth` — `internal/authsvc`)

| Module | Capabilities |
|--------|----------------|
| **Identity** | Register, login, refresh, logout |
| **Session / profile** | `GET /v1/auth/me`, GDPR self-erasure |
| **Admin** | List/create users, purge user |
| **User** | Get / patch / delete user (JWT-scoped) |

### Web app (`web/` — Next.js App Router)

| UI area | Route(s) | Notes |
|---------|------------|--------|
| **Login** | `/login` | Cookie-based session via `app/api/auth/*` |
| **Overview** | `/app/dashboard` | Default after login |
| **Network** | `/app/hospitals`, `/app/hospitals/[id]`, patients list/detail, catalog, new patient | “Network” nav |
| **Clinical** | `/app/clinical` | Clinical workspace |
| **ADT** | `/app/adt` | ADT flows |
| **Pharmacy** | `/app/pharmacy` | Pharmacy queue / actions |
| **Revenue** | `/app/billing` | Billing |
| **Imports** | `/app/imports` | EMR CSV import UX |
| **Governance** | `/app/org-units`, `/app/admin/users` (admin), `/app/settings` | Structure + IAM + profile |

**Demo refinement (recommended before commercial demo)**

1. **Walk the nav** in `app-shell.tsx` order with **admin** and **non-admin** roles; hide or guard unfinished pages.
2. **Seed data**: ensure demo tenant + hospitals + patients exist (migrations + optional `stress-test.sh` / manual SQL).
3. **Env**: production `API_BASE` / `NEXT_PUBLIC_API_BASE` HTTPS URL; rotate **`JWT_SIGNING_KEY`** from dev.
4. **Risky APIs**: do not demo **purge / GDPR / user purge** on shared DB; keep `curl-all-routes` destructive flags off.
5. **Kong / rate limits**: tune `deploy/kong/kong.yml` for office NAT if many users hit login.

**EC2 deploy:** step-by-step guide in **[`docs/DEPLOY_EC2.md`](docs/DEPLOY_EC2.md)**. **EC2 + Vercel (linear runbook):** **[`docs/DEPLOY_EC2_VERCEL_RUNBOOK.md`](docs/DEPLOY_EC2_VERCEL_RUNBOOK.md)**. **GitHub Actions CI/CD → EC2:** **[`docs/DEPLOY_GITHUB_ACTIONS.md`](docs/DEPLOY_GITHUB_ACTIONS.md)**. **HTTPS for backend + frontend (OpenSSL + nginx; not SSH):** **[`docs/DEPLOY_EC2_HTTPS_BE_FE.md`](docs/DEPLOY_EC2_HTTPS_BE_FE.md)**. **nginx TLS details:** **[`docs/DEPLOY_EC2_NGINX_TLS.md`](docs/DEPLOY_EC2_NGINX_TLS.md)**.

---

## Prerequisites

- **Go** (see `go.mod`; Docker uses Go 1.25 in `Dockerfile`)
- **Docker & Docker Compose** (recommended for databases + gateway)
- **Node.js 20+** and **npm** (for `web/`)
- Optional: **k6** (`brew install k6`) for load tests

---

## Environment variables

### Root `.env` (Docker Compose)

Copy **`.env.example`** → **`.env`** in the repo root. Compose substitutes variables into `docker-compose.yml`.

Important keys:

| Variable | Used by | Notes |
|----------|---------|--------|
| `JWT_SIGNING_KEY` | `api` + `auth` | **Same value** in both; min 32 characters in production |
| `NEW_RELIC_LICENSE_KEY` / `NEW_RELIC_APP_NAME` | `api`, `auth` | Optional APM |
| `RATE_LIMIT_PER_IP_PER_MIN` | `auth` | Login rate limit; raise for local k6 |
| `HTTP_ACCESS_LOG` | `api`, `auth` | `0` = disable Gin access log (huge load / Docker log UX) |

For **local `go run`** (without Compose), set at least `DATABASE_URL`, and for auth `AUTH_DATABASE_URL` (or your env file), plus `JWT_SIGNING_KEY` and auth extras as in `.env.example`.

### Frontend `web/.env.local`

Copy **`web/.env.local.example`** → **`web/.env.local`**. Not loaded by Docker Compose; only Next.js.

| Variable | Notes |
|----------|--------|
| `API_BASE` / `NEXT_PUBLIC_API_BASE` | Upstream base URL (Kong `http://localhost:8000` or your deploy URL) |
| `NEXT_PUBLIC_TENANT_SLUG` / `DEFAULT_TENANT_SLUG` | Default tenant (e.g. `demo`) |

`web/src/lib/env.ts` resolves `apiBase()` and `defaultTenantSlug()`.

**Do not commit** `.env` or `web/.env.local` (see `.gitignore`).

---

## Quick start (full stack)

From the repo root:

```bash
cp .env.example .env          # edit JWT_SIGNING_KEY for anything beyond local dev
docker compose up --build
```

Smoke checks:

- Platform: `curl -s http://localhost:8080/healthz`
- Auth: `curl -s http://localhost:8081/healthz`
- Via Kong: `curl -s http://localhost:8000/healthz`
- Swagger: http://localhost:8080/swagger/index.html

Migrations run automatically when `api` and `auth` start.

---

## Frontend (local)

```bash
cp web/.env.local.example web/.env.local   # point API_BASE at Kong :8000 or direct API
cd web && npm install && npm run dev
```

Or from repo root: `make web-dev`.

Production-style check:

```bash
cd web && npm run build && npm start
```

---

## Web deployment (team checklist)

1. **Build**: `cd web && npm ci && npm run build` (CI should run this).
2. **Runtime env** on the host (Vercel project env, ECS task def, etc.):
   - Set **`NEXT_PUBLIC_API_BASE`** (and **`NEXT_PUBLIC_TENANT_SLUG`** if not default) — values must be available **at build time** for client bundles if you rely on `NEXT_PUBLIC_*`.
   - Set **`API_BASE`** for **server** routes / SSR calls if they proxy to the API (same URL as public gateway in most setups).
3. **HTTPS + CORS**: Use your real gateway URL (`https://demo.example.com`); ensure cookies / same-site rules match your auth flow.
4. **Secrets**: Never bake JWT signing keys into the web bundle — those belong only on **api** and **auth** services.

Container option: run `node web/node_modules/.bin/next start` (or a multi-stage Dockerfile with `next build` + `next start`) behind your load balancer; inject env at deploy time.

---

## Backend (local without Docker)

Requires Postgres (and for auth: Redis + Kafka if you want parity). Example:

```bash
export DATABASE_URL=postgres://...
export JWT_SIGNING_KEY=your-at-least-32-char-secret
go run ./cmd/api
```

Auth service similarly with `AUTH_DATABASE_URL`, `REDIS_ADDR`, `KAFKA_BROKERS`, etc. Prefer Compose unless you know you need bare-metal debugging.

---

## Makefile targets

| Target | Action |
|--------|--------|
| `make test` | Short Go tests |
| `make test-all` | Full Go tests |
| `make cover` | Coverage script |
| `make swagger` | Regenerate OpenAPI under `docs/` |
| `make build` | Swagger + build `bin/api` and `bin/auth` |
| `make docker-build` | Build local Docker images |
| `make web-dev` | `npm run dev` in `web/` |

---

## Scripts (optional)

- `scripts/curl-all-routes.sh` — route smoke (see script for `BASE`, `TENANT_SLUG`)
- `scripts/run-stress-k6.sh` — k6 journey + flood (`brew install k6`)
- `scripts/stress-test.sh` — heavier bash + CSV stress

---

## Git / CI checklist

- `.gitignore` excludes `.env`, `web/.env.local`, `web/.next`, `node_modules`, `tmp/`, binaries under `/bin`, etc.
- Commit **`README.md`**, **`.env.example`**, **`web/.env.local.example`** — **never** real secrets.
- **GitHub Actions (backend only):** `ci.yml` + `deploy-ec2.yml` — see **[`docs/DEPLOY_GITHUB_ACTIONS.md`](docs/DEPLOY_GITHUB_ACTIONS.md)**. Frontend CI is on **Vercel**.
- **Pre-push hooks:** `make hooks-install` — see **[`docs/PRE_COMMIT_AND_BRANCH_PROTECTION.md`](docs/PRE_COMMIT_AND_BRANCH_PROTECTION.md)**.

---

## Security

- Rotate **`JWT_SIGNING_KEY`** for every non-local environment.
- Use strong DB passwords and restrict network access to Postgres/Redis.
- Review Kong rate limits in `deploy/kong/kong.yml` for production.
>>>>>>> 02d3358c86cce291cc54d4ed26a15b18facae41f
