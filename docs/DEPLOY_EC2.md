# Deploy IPD on AWS EC2 (Docker Compose stack)

**Step-by-step (EC2 + Vercel):** use the linear checklist **[`DEPLOY_EC2_VERCEL_RUNBOOK.md`](./DEPLOY_EC2_VERCEL_RUNBOOK.md)** (launch instance → security groups → Docker → Compose → ALB/TLS → Vercel env).

This page runs the **same services as local** `docker-compose.yml`: Postgres, Redis, Redpanda (Kafka API), Kong, **api**, **auth**. The **Next.js web app** is not in Compose; deploy it on **Vercel** (recommended) or on the same EC2 (Option A below).

---

## 1. Instance and networking

| Choice | Recommendation |
|--------|------------------|
| **Instance type** | **`t2.medium`** or **`t3.medium`** for a light demo (both are **2 vCPU, 4 GiB**). **T2** uses **CPU credits** — under sustained load the box can throttle; **T3** is usually smoother for the same size. Prefer **`t3.large`** (or larger) if Redpanda + Postgres + Next.js on one host sees real concurrency. **Accounts created on or after 15 July 2025:** **`c7i-flex.large`** (also **2 vCPU, 4 GiB**) is **Free Tier eligible** under the new program — no T2-style credits, strong baseline CPU; confirm eligibility in Billing / EC2 launch wizard. **Accounts before that date:** `c7i-flex.large` is **not** classic free tier; use **t3.medium** or pay for **c7i-flex** if you want C-family performance. |
| **OS** | **Amazon Linux 2023** or **Ubuntu 22.04 LTS** |
| **Disk** | **gp3** root volume **≥ 30 GiB** (Postgres + Docker layers + logs) |
| **Elastic IP** | Attach one so DNS and TLS certs stay stable |

### Notes specific to **t2.medium**

- **RAM (4 GiB)** is enough for Compose (Postgres, Redis, Redpanda, Kong, api, auth) for a **small** demo; running **Next.js on the same instance** (Option A) adds ~300–800 MiB at rest — still usually fine, but watch `free -h` and Docker stats after `docker compose up`.
- **CPU credits**: avoid long `docker compose build` + heavy traffic at once; build images once, then run. In AWS console, watch **CPUCreditBalance**; if credits drain, temporarily use a larger type or enable **T2/T3 unlimited** (extra cost) for the deploy window only.
- Set **`HTTP_ACCESS_LOG=0`** in `.env` on small instances to cut log volume and disk I/O.
- If the kernel **OOM**s a container, next steps are: move **web** to Vercel/another host (Option B), or bump to **t3.large** / drop Kafka from the architecture for tiny pilots (requires code/compose changes — not default in this repo).

**Security groups (inbound)**

| Port | Source | Service |
|------|--------|---------|
| **22** | Your IP only | SSH |
| **443** (optional) | `0.0.0.0/0` | HTTPS if you terminate TLS on the box (nginx/Caddy) |
| **80** (optional) | `0.0.0.0/0` | HTTP redirect or demo without TLS (not ideal) |
| **8000** | Office IP / VPN / ALB | Kong (public API + auth entry) |
| **3000** | Same as above | Next.js if exposed directly (Option A) |

**Do not** expose Postgres **5432**, Redis **6379**, or Kafka **9092** to the public internet.

---

## 1b. Ordered steps (e.g. **t2.medium** demo)

1. **EC2** → Launch instance → **Amazon Linux 2023** (or Ubuntu 22.04), type **t2.medium**, root **gp3 ≥ 30 GiB**, key pair, default or chosen VPC/subnet.
2. **Elastic IP** → Allocate → Associate to the instance (stable public IP for DNS and certs).
3. **Security group**: **22** from your IP only; **8000** from your office IP / VPN / **ALB** security group (avoid `0.0.0.0/0` on 8000 in production); add **443** (and **80** redirect) when you add TLS (§4).
4. SSH in → install Docker (§2) → create **`/opt/ipd`**, clone this repo, copy **`.env.example` → `.env`**, set a long **`JWT_SIGNING_KEY`** and optional **`HTTP_ACCESS_LOG=0`**.
5. **`docker compose up -d --build`** → run the **§3** `curl` checks from the instance and from your laptop against the Elastic IP.
6. **Frontend**: §5 Option A (Next on same host) or B (Vercel / other host); set **`web/.env.local`** `API_BASE` / **`NEXT_PUBLIC_API_BASE`** to the URL users will use to reach **Kong** (port **8000** unless behind ALB on 443).
7. **TLS**: §4 (ALB + ACM recommended) so cookies and login work predictably in the browser.

---

## 2. Install Docker on the instance

**Amazon Linux 2023:**

```bash
sudo dnf update -y
sudo dnf install -y docker
sudo systemctl enable --now docker
sudo usermod -aG docker ec2-user
# log out and back in for group to apply
```

**Ubuntu:**

```bash
sudo apt-get update -y
sudo apt-get install -y ca-certificates curl
sudo install -m 0755 -d /etc/apt/keyrings
curl -fsSL https://download.docker.com/linux/ubuntu/gpg | sudo gpg --dearmor -o /etc/apt/keyrings/docker.gpg
# follow Docker’s official repo steps, then:
sudo apt-get install -y docker-ce docker-ce-cli containerd.io docker-compose-plugin
sudo usermod -aG docker ubuntu
```

Verify: `docker compose version`

---

## 3. Deploy the backend stack

```bash
sudo mkdir -p /opt/ipd && sudo chown "$USER:$USER" /opt/ipd
cd /opt/ipd
git clone <YOUR_GITHUB_REPO_URL> .
cp .env.example .env
```

### Seed/demo migrations (important for production)

This repo includes **seed/demo migrations** intended for demos and local testing. If you run migrations on a fresh production database, these will insert demo chains/hospitals/patients and synthetic workflows.

- **Seed/demo migration numbers**: `000002`, `000004`, `000007`, `000008`, `000016`, `000019`

Recommended production approaches:

- **Option A (simplest)**: Run migrations normally for demos/pilots, but use a **separate dataset** from real customer production.
- **Option B (production)**: Disable seed migrations in your migration runner (recommended long-term). Until then, apply schema-only migrations from a curated list and keep seeds as a separate step.
- **Option C (manual)**: Keep seed migrations in the repo but **do not apply** those versions on the production DB; then provision chains/hospitals via the admin UI (`/app/admin/network`) or via API.

Edit **`.env`** (minimum for real demo):

- **`JWT_SIGNING_KEY`**: long random secret (**≥ 32 chars**), **same** value referenced by both `api` and `auth` in Compose (already wired).
- Optional: **`NEW_RELIC_*`**, **`RATE_LIMIT_PER_IP_PER_MIN`**, **`HTTP_ACCESS_LOG=0`** if you expect heavy traffic.

Build and start:

```bash
docker compose up -d --build
```

Smoke from the instance:

```bash
curl -fsS http://127.0.0.1:8000/healthz
curl -fsS http://127.0.0.1:8080/healthz
curl -fsS http://127.0.0.1:8081/healthz
```

From your laptop (replace EIP):

```bash
curl -fsS http://<EIP>:8000/healthz
```

---

## 4. TLS and a stable URL (recommended)

**Option 1 — Application Load Balancer (best for demos)**

1. Create **ACM certificate** in the same region for `demo.yourdomain.com`.
2. Create **ALB** → target group → instances on **port 8000** (Kong).
3. **HTTPS listener** on 443, optional HTTP→HTTPS redirect.
4. Point **Route 53** `A`/`ALIAS` to the ALB.

**Option 2 — Caddy or nginx on the EC2 host**

- Terminate TLS on the instance, reverse-proxy to `127.0.0.1:8000` (Kong).
- Lock security group to **443** from the world, **8000** only from localhost.

Step-by-step nginx + Kong loopback + Next on one host: **[`DEPLOY_EC2_NGINX_TLS.md`](./DEPLOY_EC2_NGINX_TLS.md)** (repo file **`deploy/nginx/ipd.conf`**; Kong is **`127.0.0.1:8000`** in **`docker-compose.yml`**).

---

## 5. Frontend (Next.js)

Compose **does not** start `web/`. Pick one:

### Option A — Same EC2 (simple demo)

Full steps (Node 20, **`web/.env.production.local`**, **`API_BASE=http://127.0.0.1:8000`**, systemd, **HTTP vs `Secure` cookies**) are in **[`DEPLOY_EC2_VERCEL_RUNBOOK.md` — Part B2](DEPLOY_EC2_VERCEL_RUNBOOK.md#part-b2--frontend-on-the-same-ec2-no-vercel)**.

Short version:

```bash
cd /opt/ipd/web
cp .env.local.example .env.production.local
# Edit: API_BASE=http://127.0.0.1:8000, tenant slugs — see runbook Part B2
npm ci
NODE_ENV=production npm run build
# For raw http://IP:3000 demo use NODE_ENV=development for start (cookies); with HTTPS in front use production.
NODE_ENV=production npm run start -- --hostname 0.0.0.0 --port 3000
```

Open security group **TCP 3000**. Run `next start` under **systemd** or **PM2** so it survives logout. Put **Caddy/nginx** on **443** in front for HTTPS (recommended — see runbook **B2.2.1**).

### Option B — Vercel (recommended for production UI)

See **[`DEPLOY_EC2_VERCEL_RUNBOOK.md`](./DEPLOY_EC2_VERCEL_RUNBOOK.md)** for the full ordered steps. Summary:

- **Vercel project root** = `web/`.
- Set **`API_BASE`** and **`NEXT_PUBLIC_API_BASE`** to your **public HTTPS Kong URL** (usually an **ALB** in front of EC2 port **8000**).
- Set **`NEXT_PUBLIC_TENANT_SLUG`** / **`DEFAULT_TENANT_SLUG`** (e.g. `demo`).
- No need to open port **3000** on EC2.

---

## 6. Post-deploy checklist

- [ ] Demo users exist (auth migrations seed `*@demo.local` if migrations ran on fresh DB).
- [ ] Platform tenant **`demo`** and hospitals/patients seeded (`migrations` seed files).
- [ ] **`API_BASE` on Vercel** (and optional `NEXT_PUBLIC_API_BASE`) matches public Kong/ALB HTTPS URL — see [`DEPLOY_EC2_VERCEL_RUNBOOK.md`](./DEPLOY_EC2_VERCEL_RUNBOOK.md).
- [ ] Cookies / **SameSite**: HTTPS + correct domain for login flow.
- [ ] **Backups**: snapshot RDS or EBS if this demo accumulates real-ish data.

---

## 7. Production evolution (after demo)

- Move **Postgres** to **RDS** (two databases or schemas: `ipd`, `ipd_auth` as today).
- **Managed Kafka** or drop broker from small demos.
- **Separate** EC2/ECS service per binary + autoscaling.
- **Secrets Manager** or SSM Parameter Store for `JWT_SIGNING_KEY` and DB URLs instead of `.env` on disk.

---

## Reference ports (Compose defaults)

| Service | Port |
|---------|------|
| Kong (public entry) | **8000** |
| Kong admin UI | **8001** (do not expose publicly) |
| Platform API | **8080** (internal; use Kong in prod) |
| Auth | **8081** (internal) |
| Postgres | **5432** (internal) |
| Redis | **6379** (internal) |
| Kafka protocol | **9092** (internal) |
