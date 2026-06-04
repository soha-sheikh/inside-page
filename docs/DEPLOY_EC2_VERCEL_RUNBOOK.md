# Full runbook: AWS EC2 deploy (Docker backend + optional frontend)

This is a **single ordered checklist** for **Docker Compose on EC2** (Postgres, Redis, Redpanda, Kong, api, auth). The **Next.js** app can run on **[Vercel](#part-b--vercel-frontend-monorepo-one-github-repo)** (separate host) or on the **[same EC2](#part-b2--frontend-on-the-same-ec2-no-vercel)** (no Vercel; avoids Vercel Pro / monorepo limits). The UI talks to Kong via server-side BFF routes (`/api/gateway/*`, `/api/auth/*`) using **`API_BASE`**.

For instance sizing and trade-offs, see the table in [`DEPLOY_EC2.md`](./DEPLOY_EC2.md).

---

## Quick path: launch now (default VPC — skip custom VPC / IGW for later)

Use this when you **have not** created a custom VPC yet. AWS **default VPC** already includes subnets, a route to an **internet gateway**, and **DNS hostnames** — enough to reach your instance from the internet if you assign a **public IP** and open the right ports.

### Q1. Security group (launch wizard or EC2 → Security Groups)

Create **`ipd-quick-sg`** (or add rules during **Launch instance** → **Network settings**):

| Inbound | Port | Source |
|---------|------|--------|
| SSH | **22** | **My IP** |
| HTTPS | **443** | **Anywhere-IPv4** `0.0.0.0/0` *(after you install **nginx** + TLS — public UI + API)* |
| Custom TCP | **80** | Same as **443** *(optional — HTTP→HTTPS redirect in `deploy/nginx/ipd.conf`)* |
| Custom TCP | **3000** | *(Optional)* Only if you expose Next on the public IP without nginx — see [Part B2](#part-b2--frontend-on-the-same-ec2-no-vercel). Prefer **443** + nginx. |

**Note:** Default **`docker-compose.yml`** publishes Kong on **`127.0.0.1:8000`** only, so you do **not** need inbound **8000** from the internet unless you change that for debugging.

Nothing else inbound for this quick test.

### Q2. Launch instance (console)

1. **EC2** → **Launch instance**.
2. **Name**: `ipd-backend` (or any name).
3. **AMI**: **Amazon Linux 2023**.
4. **Instance type**: **t3.medium** (or **t2.medium** / **c7i-flex.large** if you use that).
5. **Key pair**: create or choose one → download **`.pem`**.
6. **Network settings**:
   - **VPC**: **default vpc** (dropdown).
   - **Subnet**: any **default** subnet (often named like `subnet-…` in `us-east-1a`).
   - **Auto-assign public IP**: **Enable**.
   - **Firewall (security group)**: select **`ipd-quick-sg`** (or the group you created in Q1).
7. **Configure storage**: **gp3**, **30 GiB** minimum.
8. **Launch instance**.

### Q3. Get the address you will call

- In **EC2 → Instances**, copy **Public IPv4 address** (e.g. `54.1.2.3`).  
- *(Optional later: **Elastic IP** for a fixed address — Part A4.)*

### Q4. On the instance: Docker + repo + Compose

SSH (replace key path and IP):

```bash
chmod 400 ~/Downloads/your-key.pem
ssh -i ~/Downloads/your-key.pem ec2-user@<PUBLIC_IPV4>
```

Then run:

```bash
sudo dnf update -y
sudo dnf install -y docker git
sudo systemctl enable --now docker
sudo usermod -aG docker ec2-user
# Docker Compose v2 plugin (needed for `docker compose`; often not bundled on AL2023):
if ! docker compose version &>/dev/null; then
  sudo mkdir -p /usr/local/lib/docker/cli-plugins
  sudo curl -SL "https://github.com/docker/compose/releases/download/v2.29.7/docker-compose-linux-$(uname -m)" \
    -o /usr/local/lib/docker/cli-plugins/docker-compose
  sudo chmod +x /usr/local/lib/docker/cli-plugins/docker-compose
fi
docker compose version
```

**Log out and SSH back in** (so `docker` works without `sudo`).

```bash
sudo mkdir -p /opt/ipd && sudo chown ec2-user:ec2-user /opt/ipd
cd /opt/ipd
git clone <YOUR_REPO_URL> .
cp .env.example .env
```

Edit **`.env`** on the server (at minimum set a long **`JWT_SIGNING_KEY`**; recommended **`HTTP_ACCESS_LOG=0`**):

```bash
nano .env
# Set JWT_SIGNING_KEY to a random string of 32+ characters.
# Remove or comment out IPD_INSECURE_NO_AUTH if you copied a line that enables it — production should use JWT.
```

Start the stack:

```bash
cd /opt/ipd
docker compose up -d --build
```

### Q5. Prove the API is up

**On the instance** (Kong is published on **`127.0.0.1:8000`** only — not on the public interface):

```bash
curl -fsS http://127.0.0.1:8000/healthz
```

**From your laptop** you normally **cannot** curl **`http://<PUBLIC_IP>:8000`** anymore (that is intentional so traffic goes through **HTTPS/nginx on 443**). Use one of:

- After you set up **nginx + TLS** (see [`DEPLOY_EC2_NGINX_TLS.md`](./DEPLOY_EC2_NGINX_TLS.md)): **`curl -fsSk https://<PUBLIC_IP>/healthz`**
- Or an **SSH tunnel**: `ssh -i KEY.pem -L 8000:127.0.0.1:8000 ec2-user@<PUBLIC_IP>` then **`curl -fsS http://127.0.0.1:8000/healthz`** on the laptop

If **on-instance** curl fails: **`docker compose ps`**, check gateway logs, and confirm **`docker-compose.yml`** maps **`127.0.0.1:8000:8000`**.

### Q6. What you have now

- **Kong** (all platform + auth routes) on the host: **`http://127.0.0.1:8000`** (SSH into the instance or use nginx on **443** in front).
- Example from the instance: `curl -fsS http://127.0.0.1:8000/v1/tenant` (with header **`X-Tenant-Slug: demo`** if required by your routes).
- Public browser/API URL after nginx: **`https://<PUBLIC_IPV4>/v1/...`** (same paths as before).

When you add **Vercel**, set **`API_BASE`** to an **HTTPS** URL (usually **ALB + ACM** in front of this instance, or **`https://your-ec2-dns`** if you terminate TLS on the instance).

---

## Part A — AWS EC2 (backend)

### A1. Create the VPC networking (if you do not already have one)

1. **VPC** → Create VPC (e.g. “IPD-VPC”) with **DNS hostnames** enabled.
2. **Subnets**: at least one **public subnet** in your chosen region (EC2 + optional ALB).
3. **Internet gateway** → attach to VPC → **route table** for the public subnet: `0.0.0.0/0` → IGW.

(Skip if you use the **default VPC**.)

### A2. Security group for the EC2 host (`ipd-ec2-sg`)

Create a security group in the same VPC.

| Type | Port | Source | Purpose |
|------|------|--------|---------|
| SSH | **22** | **Your IP /32** | Administration only |
| Custom TCP | **8000** | **0.0.0.0/0** (demo) or **ALB SG only** (better) | **Kong** — Vercel serverless will call this from **changing AWS IPs**, so you cannot practically lock this to “Vercel only” without a **fixed egress** (NAT) or **AWS PrivateLink**. For a public demo, use **HTTPS on 443** via an **ALB** (recommended) and keep **8000** only from the ALB. |

**Do not** open **5432**, **6379**, **9092**, **8001** to `0.0.0.0/0`.

### A3. Launch the EC2 instance

1. **EC2** → **Launch instance**.
2. **Name**: e.g. `ipd-api`.
3. **AMI**: **Amazon Linux 2023** (recommended) or **Ubuntu 22.04 LTS**.
4. **Instance type**: e.g. **t3.medium**, **t2.medium**, or **c7i-flex.large** (see [`DEPLOY_EC2.md`](./DEPLOY_EC2.md) for free-tier notes).
5. **Key pair**: create or select an **RSA/ED25519** key; download the `.pem`.
6. **Network**: your VPC + **public subnet**; assign **public IP** (or rely on Elastic IP next).
7. **Security group**: attach **`ipd-ec2-sg`**.
8. **Storage**: **gp3**, **≥ 30 GiB**.
9. **Launch**.

### A4. Elastic IP (stable public IP for Kong)

1. **EC2** → **Elastic IPs** → **Allocate**.
2. **Associate** the address with your instance.
3. Note the EIP: **`KONG_HOST`** (e.g. `3.120.45.67`) — you will use **`https://api.yourdomain.com`** after TLS (Part C).

### A5. SSH into the instance

```bash
chmod 400 /path/to/your-key.pem
ssh -i /path/to/your-key.pem ec2-user@<EIP>
# Ubuntu AMI: user is often `ubuntu`
```

### A6. Install Docker (Amazon Linux 2023)

```bash
sudo dnf update -y
sudo dnf install -y docker git
sudo systemctl enable --now docker
sudo usermod -aG docker ec2-user
```

Log out and SSH back in so the **`docker`** group applies.

Verify:

```bash
docker --version
docker compose version
```

*(Ubuntu: install Docker Engine + compose plugin per [Docker’s docs](https://docs.docker.com/engine/install/ubuntu/).)*

### A7. Clone the repo and configure `.env`

```bash
sudo mkdir -p /opt/ipd
sudo chown "$USER:$USER" /opt/ipd
cd /opt/ipd
git clone <YOUR_REPO_GIT_URL> .
cp .env.example .env
nano .env   # or vim
```

**Minimum production-oriented edits in `/opt/ipd/.env`:**

| Variable | Value |
|----------|--------|
| **`JWT_SIGNING_KEY`** | Long random string (**≥ 32 characters**). **Same** secret is consumed by **api** and **auth** via Compose. |
| **`HTTP_ACCESS_LOG`** | `0` (recommended on small instances). |
| **`RATE_LIMIT_PER_IP_PER_MIN`** | Optional; increase if many users share one office IP. |

**Do not** set **`IPD_INSECURE_NO_AUTH=true`** in production (Compose does not inject it by default; leave it unset so JWT is required).

Compose wires **`DATABASE_URL`**, **`AUTH_DATABASE_URL`**, Redis, and Kafka **inside** the stack — you normally **do not** change DB URLs unless you move databases off the box.

### A8. Start the stack

```bash
cd /opt/ipd
docker compose up -d --build
```

First start: **api** and **auth** apply **embedded SQL migrations** automatically when they connect to Postgres.

### A9. Smoke tests (on the instance)

```bash
curl -fsS http://127.0.0.1:8000/healthz
curl -fsS http://127.0.0.1:8080/healthz
curl -fsS http://127.0.0.1:8081/healthz
```

### A10. Smoke test from your laptop (HTTP, before TLS)

```bash
curl -fsS http://<EIP>:8000/healthz
```

If this fails, fix the **security group** (8000 inbound) and that the instance is in a **public subnet** with a route to the IGW.

### A11. Optional but recommended: TLS for Kong (before Vercel production)

Browsers need **HTTPS** on your **Vercel** app; your **API_BASE** on Vercel must also be **HTTPS** so server-side routes can reach Kong securely.

**Recommended:** **Application Load Balancer (ALB)** in front of the instance:

1. **ACM** (same region): request a certificate for **`api.yourdomain.com`** (DNS validation).
2. **Target group**: type **Instance**, protocol **HTTP**, port **8000**, health check path **`/healthz`** (or Kong’s health path you use).
3. **ALB**: internet-facing, listeners **443** (HTTPS, attach ACM cert) → forward to target group; optional **80** → redirect to **443**.
4. **Security group for ALB**: allow **443** from `0.0.0.0/0` (or tighter); **EC2 security group** allows **8000** only from **ALB security group**.
5. **Route 53**: **`api.yourdomain.com`** → **ALIAS** to the ALB.

After this, your **public API base** is:

```text
https://api.yourdomain.com
```

(no `:8000` in the URL; ALB listens on 443 and forwards to 8000 on the instance).

---

## Part B — Vercel (frontend, monorepo: one GitHub repo)

Your repo layout is **backend + frontend together**; Vercel only needs the **`web/`** Next.js app. The Go API, Docker, and Kong stay on **EC2** — Vercel never builds or runs those.

The browser talks to **your Vercel domain** (`/api/gateway/...`, `/api/auth/...`). Next.js **Route Handlers** on Vercel call Kong using **`API_BASE`** (server-side). So **`API_BASE` must be reachable from the internet** (your EC2 public URL or, preferably, **HTTPS via ALB** — see Part A11).

### B0. Monorepo checklist (one repo)

| Step | What to do |
|------|------------|
| 1 | Push **`main`** (or your deploy branch) to GitHub so Vercel sees the full repo. |
| 2 | In Vercel, set **Root Directory** to **`web`** so the build runs inside `web/` (where `package.json` and `next.config.ts` live). |
| 3 | Leave **Framework Preset** as **Next.js** (auto-detected from `web/`). |
| 4 | **Install command**: leave default (`npm install` or `pnpm install` — Vercel picks from lockfile in `web/`). |
| 5 | **Build command**: default **`npm run build`** / **`next build`** for that root is correct. |
| 6 | **Output**: App Router default (no static export required). |

**Do not** set the Vercel root to the repo root unless you add a custom build — the root `package.json` for the Next app is under **`web/`**.

### B1. Push code to GitHub

Same repo is fine: ensure the branch you deploy (e.g. **`main`**) includes **`web/`** with a successful local `cd web && npm run build` when possible.

### B2. Create the Vercel project

1. [vercel.com](https://vercel.com) → log in → **Add New…** → **Project**.
2. **Import** your GitHub repository (install the GitHub app for the org/user if prompted).
3. Before clicking **Deploy**, open **Configure Project**:
   - **Root Directory** → **Edit** → select **`web`** (or type `web`). Vercel will re-detect Next.js.
   - **Build Command**: should show `next build` (or `npm run build` in `web`) — default is OK.
   - **Output Directory**: leave default (Next handles this).
4. **Environment Variables** — add the variables in **B3** *before* first deploy, or add them after and **Redeploy**.
5. Click **Deploy**.

### B3. Environment variables (Vercel → Project → Settings → Environment Variables)

Add for **Production** (repeat for **Preview** if previews should call a real API too).

| Name | Example | Notes |
|------|---------|--------|
| **`API_BASE`** | `https://api.yourdomain.com` | **Required.** No trailing slash. Use **HTTPS** (ALB + ACM in front of Kong) for anything beyond a quick experiment. |
| **`NEXT_PUBLIC_API_BASE`** | Same value as **`API_BASE`** | Used as fallback in `apiBase()` in `web/src/lib/env.ts`. |
| **`NEXT_PUBLIC_TENANT_SLUG`** | `demo` | Must match your platform tenant. |
| **`DEFAULT_TENANT_SLUG`** | `demo` | Server routes use this when `X-Tenant-Slug` is absent. |

**Quick experiment only:** `API_BASE=http://YOUR_EC2_PUBLIC_IP:8000` can work for server-side proxying from Vercel, but your Vercel site should still use **HTTPS**, and you should move **`API_BASE`** to **HTTPS** before real users (see Part A11).

After any env change: **Deployments** → **⋯** on latest → **Redeploy**.

### B4. Custom domain (optional)

Vercel → **Settings** → **Domains** → add **`app.yourdomain.com`** → set the **CNAME** at your DNS provider as Vercel shows.

### B5. Verify login

1. Open the deployment URL (`*.vercel.app` or your custom domain) → **`/login`**.
2. Sign in with a seeded user (see [`DEMO_DATA_AND_IMPORT_GUIDE.md`](./DEMO_DATA_AND_IMPORT_GUIDE.md)).
3. If it fails: **Vercel** → project → **Logs** (or **Runtime Logs**); confirm **`API_BASE`** is correct and EC2/Kong accepts traffic from the internet (security group **8000** or ALB **443**).

Cookies use **`secure: true` in production** on Vercel, so the **Vercel** URL must be **HTTPS** (default on `*.vercel.app` and custom domains with TLS).

### B6. Repo settings (optional but useful)

- **GitHub**: branch protection on `main` if multiple people deploy.
- **Vercel**: **Settings → Git** → production branch = `main` (or your choice).
- **Ignored**: you do **not** need to exclude `cmd/`, `internal/`, etc. from the Git repo — Vercel simply does not build them when root is **`web/`**. Large paths only matter if they slow clone; rarely an issue.

---

## Part B2 — Frontend on the same EC2 (no Vercel)

Use this when you want the **Next.js** app on the **same instance** as Docker (saves Vercel cost / avoids Pro). Kong stays on **`127.0.0.1:8000`** from the host; Next should use **`API_BASE=http://127.0.0.1:8000`** so the Node process does not hairpin through the public IP.

### B2.0 Security group

Add **inbound TCP 3000** (same sources you use for **8000**, e.g. `0.0.0.0/0` for a demo, or **My IP** only).

| Inbound | Port | Purpose |
|---------|------|---------|
| Custom TCP | **3000** | Next.js (`next start`) |

### B2.1 Install Node.js 20+ (Amazon Linux 2023)

Per [Amazon Linux 2023 Node.js docs](https://docs.aws.amazon.com/linux/al2023/ug/nodejs.html):

```bash
sudo dnf install -y nodejs20
sudo alternatives --install /usr/bin/node node /usr/bin/node-20 100
sudo alternatives --install /usr/bin/npm npm /usr/bin/npm-20 100
node --version   # expect v20.x
```

*(If `nodejs20` is unavailable on an older AL2023 image, use **NVM** or install from NodeSource — see [Node.js downloads](https://nodejs.org/). Minimum **Node 20** per repo README.)*

### B2.2 Configure `web/.env.production.local`

On the instance, repo already at e.g. **`/opt/ipd`** (same clone as Docker). Create **`/opt/ipd/web/.env.production.local`** (not committed to git; same keys as `web/.env.local.example`):

```bash
cd /opt/ipd/web
nano .env.production.local
```

Minimal contents:

```dotenv
# Server-side proxy to Kong on the same host (no TLS on Kong for this simple setup)
API_BASE=http://127.0.0.1:8000

# Optional fallback (server); browser uses same-origin /api/gateway — can match public URL if you set it
NEXT_PUBLIC_API_BASE=http://127.0.0.1:8000

NEXT_PUBLIC_TENANT_SLUG=demo
DEFAULT_TENANT_SLUG=demo
```

**`NEXT_PUBLIC_*`** values are baked in at **`npm run build`** — set this file **before** the build step below (or rebuild after any change).

Ensure Docker is up first so **`curl -fsS http://127.0.0.1:8000/healthz`** works before you build/start Next.

### B2.2.1 Plain HTTP vs auth cookies (read this)

The login route sets cookies with **`secure: true` when `NODE_ENV === "production"`**. Browsers **will not store or send** those cookies on **`http://`** (e.g. `http://54.x.x.x:3000`), so **login appears broken**.

Pick one:

| Approach | What to do |
|----------|------------|
| **Recommended** | Put **HTTPS** in front of Next (Caddy/nginx on **443** → `127.0.0.1:3000`), keep **`NODE_ENV=production`** for `next start`. |
| **Temporary HTTP demo** | After **`NODE_ENV=production npm run build`**, run **`next start`** with **`NODE_ENV=development`** so cookies are not `Secure` (see systemd example below). Use only for demos; prefer HTTPS for anything real. |

### B2.3 Build the frontend

**Always** run the production build with **`NODE_ENV=production`** (or unset `NODE_ENV`, which defaults to production for `next build`). **Do not** run `NODE_ENV=development npm run build` — Next.js warns it is non-standard and the build **fails** prerendering `404`/`500` with a bogus **`<Html> should not be imported outside of pages/_document`**.

```bash
cd /opt/ipd/web
npm ci
NODE_ENV=production npm run build
# or simply: npm run build   (when NODE_ENV is not set to development)
```

Use **`NODE_ENV=development` only for `next start`** if you need non-`Secure` cookies on plain **HTTP** (see **B2.2.1**), **after** a successful production build.

### B2.4 Run Next.js (manual test)

**Start** — choose **A** (HTTPS in front) or **B** (HTTP demo only):

**A — You already terminate HTTPS** (e.g. Caddy on 443 → 3000):

```bash
cd /opt/ipd/web
NODE_ENV=production npm run start -- --hostname 0.0.0.0 --port 3000
```

**B — Raw `http://IP:3000` demo** (cookies must not be `Secure`):

```bash
cd /opt/ipd/web
NODE_ENV=development npm run start -- --hostname 0.0.0.0 --port 3000
```

From your laptop: **`http://<PUBLIC_IP>:3000`** → login page.

Stop with **Ctrl+C** when done testing.

### B2.5 Run under **systemd** (survives reboot)

Create **`/etc/systemd/system/ipd-web.service`**.

**If users hit Next over HTTPS** (reverse proxy on 443):

```ini
[Unit]
Description=IPD Next.js (production)
After=docker.service network-online.target
Wants=docker.service

[Service]
Type=simple
User=ec2-user
WorkingDirectory=/opt/ipd/web
Environment=NODE_ENV=production
ExecStart=/usr/bin/npm run start -- --hostname 0.0.0.0 --port 3000
Restart=on-failure
RestartSec=5

[Install]
WantedBy=multi-user.target
```

**If you only expose plain HTTP on port 3000** (temporary demo — see **B2.2.1**):

```ini
[Service]
Environment=NODE_ENV=development
ExecStart=/usr/bin/npm run start -- --hostname 0.0.0.0 --port 3000
```

If **`npm`** is not **`/usr/bin/npm`**, run **`which npm`** as `ec2-user` and use that full path in **`ExecStart`**.

Enable and start:

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now ipd-web
sudo systemctl status ipd-web
```

After code updates:

```bash
cd /opt/ipd && git pull
cd /opt/ipd/web && npm ci && NODE_ENV=production npm run build
sudo systemctl restart ipd-web
```

### B2.6 HTTPS (optional, recommended later)

Browsers and cookies work best with **HTTPS** on the UI. Options: **Caddy** or **nginx** on the EC2 host on **443**, reverse-proxy **`/` → `127.0.0.1:3000`**, and either expose Kong only on localhost or add **`/v1` → `127.0.0.1:8000`**. Then tighten security groups (drop public **3000**, keep **443**).

---

## Part C — Post-deploy checklist

- [ ] **`curl https://api.yourdomain.com/healthz`** works from the internet.
- [ ] Vercel **Production** deployment green; **`API_BASE`** set.
- [ ] **Tenant slug** matches seeded tenant (`demo` unless you changed it).
- [ ] **Demo users / hospitals** exist (see demo data doc).
- [ ] **AWS billing alarm** (e.g. $20) on the account.
- [ ] **Backups**: EBS snapshot schedule or plan to move Postgres to RDS later.

---

## Quick reference

| Layer | URL / port |
|--------|------------|
| **Browser → Vercel** | `https://app.yourdomain.com` |
| **Vercel server → Kong** | `API_BASE` → e.g. `https://api.yourdomain.com` (ALB → EC2:8000) |
| **Kong → services** | Compose internal: `api:8080`, `auth:8081` |
| **Never expose publicly** | Postgres **5432**, Redis **6379**, Kafka **9092**, Kong admin **8001** |

---

## Troubleshooting

| Symptom | Check |
|---------|--------|
| `healthz` OK on EC2, fails from laptop | Security group **8000** / subnet / EIP |
| Vercel build OK, API calls fail | **`API_BASE`** wrong scheme (needs **https**), ALB health, or SG ALB→EC2 |
| Login works locally, fails on Vercel | **`secure` cookies** need HTTPS on Vercel domain; **`API_BASE`** must reach auth through Kong |
| Auth / api crash loop | `docker compose logs api`, `docker compose logs auth`; **`JWT_SIGNING_KEY`** length and presence |

For more options (Caddy on EC2, raw `:8000` demo), see [`DEPLOY_EC2.md`](./DEPLOY_EC2.md).
