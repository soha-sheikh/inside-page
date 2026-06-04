# EC2: HTTPS for frontend and backend (OpenSSL + nginx)

## What you are building (core aim)

- **HTTPS in the browser** for both the **Next.js UI** and the **API** (everything behind Kong: `/v1`, `/healthz`, `/swagger`).
- You use **OpenSSL** to create a **TLS certificate and private key** (often called “SSL certificate”; this is **not** an SSH key — SSH keys are for logging into the server; **TLS** keys prove identity to browsers over **HTTPS**).
- **One public URL scheme:** `https://YOUR_PUBLIC_IP_OR_DNS/` (port **443**). Nginx terminates TLS with your OpenSSL-generated cert, then forwards:
  - **`/`**, **`/app`**, **`/_next`**, **`/api`**, **`/login`**, … → Next.js on `127.0.0.1:3000`
  - **`/v1`**, **`/healthz`**, **`/swagger`** → Kong on `127.0.0.1:8000`

So “HTTPS for frontend and backend” is **one TLS certificate on nginx**, not two separate public HTTPS ports for Next and Kong.

---

This guide puts **nginx** on **ports 80 and 443** as the only public HTTP(S) entrypoint. **Kong** stays on **port 8000** but is bound to **`127.0.0.1` only** (not reachable from the internet). **Next.js** listens on **`127.0.0.1:3000`** so only nginx on the host can reach it.

Traffic flow:

```mermaid
flowchart LR
  Browser[Browser]
  Nginx[nginx :443]
  Next[Next :3000]
  Kong[Kong :8000]
  Api[api :8080]
  Auth[auth :8081]
  Browser -->|HTTPS| Nginx
  Nginx -->|"/" "/app" "/api"| Next
  Nginx -->|"/v1" "/healthz" "/swagger"| Kong
  Kong --> Api
  Kong --> Auth
```

**Prerequisites:** EC2 with Docker Compose already running the IPD stack, repo cloned on the instance, Next.js built at least once, and you know the path to the clone (examples below use **`/opt/ipd`** — replace with your real path, e.g. **`/opt/ipd/ipd`**).

---

## OpenSSL self-signed: minimal path (after prerequisites)

Use this when you want **HTTPS quickly** with **no domain / no Let’s Encrypt** (browsers will warn until you accept the certificate).

```bash
export IPD_ROOT=/opt/ipd   # your repo root containing docker-compose.yml
cd "$IPD_ROOT"

# 0) AWS security group: allow inbound TCP 443 (and 80 if you use HTTP→HTTPS in ipd.conf)

# 1) Kong only on localhost (so clients must use nginx :443)
docker compose up -d --force-recreate gateway

# 2) TLS files for nginx (OpenSSL, not SSH)
sudo mkdir -p /etc/nginx/ssl
PUBLIC_IP=$(curl -fsS http://169.254.169.254/latest/meta-data/public-ipv4)
sudo openssl req -x509 -nodes -days 365 -newkey rsa:2048 \
  -keyout /etc/nginx/ssl/ipd.key \
  -out /etc/nginx/ssl/ipd.crt \
  -subj "/CN=${PUBLIC_IP}"
sudo chmod 640 /etc/nginx/ssl/ipd.key
sudo chmod 644 /etc/nginx/ssl/ipd.crt

# 3) nginx site (paths already match /etc/nginx/ssl/ipd.{crt,key})
sudo dnf install -y nginx
sudo rm -f /etc/nginx/conf.d/default.conf
sudo cp "$IPD_ROOT/deploy/nginx/ipd.conf" /etc/nginx/conf.d/ipd.conf
sudo nginx -t && sudo systemctl enable --now nginx

# 4) Next on localhost only + NODE_ENV=production (see section 6 for systemd)
# Then open: https://${PUBLIC_IP}/
```

Full detail, security group, Let’s Encrypt alternative, and troubleshooting: continue below.

---

## 0. Terminology and paths

| Item | Typical value |
|------|----------------|
| **Repo root** | Directory that contains **`docker-compose.yml`** (e.g. `/opt/ipd` or `/opt/ipd/ipd`) |
| **Kong (from internet)** | Default compose: **not** on `PUBLIC_IP:8000` — use **`https://PUBLIC_IP/...`** via nginx, or curl **`http://127.0.0.1:8000`** on the instance |
| **Next (from internet)** | Prefer **`https://PUBLIC_IP/`** via nginx; avoid exposing **3000** publicly |

Set a shell variable for the rest of the session (adjust if needed):

```bash
export IPD_ROOT=/opt/ipd    # or: export IPD_ROOT=/opt/ipd/ipd
cd "$IPD_ROOT"
```

---

## 1. Security group (AWS console or CLI)

1. Open **EC2** → **Instances** → select your instance → **Security** → security group → **Edit inbound rules**.

2. **Add** inbound rules:

   | Type | Port | Source | Purpose |
   |------|------|--------|---------|
   | HTTPS | **443** | Your choice (`0.0.0.0/0` for a wide demo; **My IP** is safer) | Public TLS |
   | HTTP | **80** | Same as 443 | Optional redirect to HTTPS (see nginx config) |

3. **After** nginx is working and you no longer need direct access:

   - You may **remove** inbound **8000** and **3000** from `0.0.0.0/0` so only **443** (and **80** if used) is exposed. Kong and Next will still work via nginx on the same host.

4. **SSH 22** — keep restricted (e.g. **My IP**).

---

## 2. Kong on localhost (default `docker-compose.yml`)

Kong must not listen on **`0.0.0.0:8000`** once nginx is the edge; otherwise clients could bypass TLS. The repo’s **`docker-compose.yml`** publishes the gateway on **`127.0.0.1:8000`** and **`127.0.0.1:8001`** only.

**Do not** add a second Compose file that maps **8000** or **8001** again: Compose **merges** `ports`, and duplicate host bindings fail with **`address already in use`**.

From **`$IPD_ROOT`** (where **`docker-compose.yml`** lives):

```bash
cd "$IPD_ROOT"
docker compose ps
```

If you changed Compose or hit port errors, **recreate** the gateway:

```bash
cd "$IPD_ROOT"
docker compose up -d --force-recreate gateway
```

Or bring the full stack up:

```bash
cd "$IPD_ROOT"
docker compose up -d
```

**Verify Kong is only on loopback:**

```bash
ss -ltnp | grep 8000 || sudo ss -ltnp | grep 8000
```

You should see something like **`127.0.0.1:8000`**, not **`0.0.0.0:8000`**.

**Smoke-test Kong from the instance (still works on the host):**

```bash
curl -fsS http://127.0.0.1:8000/healthz
```

Expect JSON or plain `{"status":"ok"}` (exact body depends on your build).

---

## 3. Install nginx (Amazon Linux 2023)

```bash
sudo dnf install -y nginx
```

Check version and default config layout:

```bash
nginx -v
ls -la /etc/nginx/conf.d/
```

If **`/etc/nginx/conf.d/default.conf`** exists, it may conflict on port **80**. For a dedicated IPD server you can remove the default site:

```bash
sudo rm -f /etc/nginx/conf.d/default.conf
```

Do **not** remove **`/etc/nginx/nginx.conf`** — only the snippet in **`conf.d`**.

---

## 4. TLS certificates

### Option A — Self-signed (quick demo, public IP, browser warning)

Useful when you have **no DNS name** yet. Browsers will show “not secure” until you accept the exception or import the cert.

```bash
sudo mkdir -p /etc/nginx/ssl
PUBLIC_IP=$(curl -fsS http://169.254.169.254/latest/meta-data/public-ipv4)
sudo openssl req -x509 -nodes -days 365 -newkey rsa:2048 \
  -keyout /etc/nginx/ssl/ipd.key \
  -out /etc/nginx/ssl/ipd.crt \
  -subj "/CN=${PUBLIC_IP}"
sudo chmod 640 /etc/nginx/ssl/ipd.key
sudo chmod 644 /etc/nginx/ssl/ipd.crt
sudo chown root:nginx /etc/nginx/ssl/ipd.key 2>/dev/null || true
```

The repo’s **`deploy/nginx/ipd.conf`** already points to:

- **`/etc/nginx/ssl/ipd.crt`**
- **`/etc/nginx/ssl/ipd.key`**

**Why demos still say “Not secure”:** A self-signed cert is **not** signed by a public Certificate Authority (CA). Browsers are designed to warn—that is correct behavior, not a bug in your app. To remove the warning you must use a **CA-trusted** certificate (below).

### Trusted HTTPS for stakeholder demos (no browser scary screen)

| Approach | What viewers see | What you need |
|----------|------------------|----------------|
| **Let’s Encrypt + your domain** (recommended) | Normal padlock, no self-signed flow | A **DNS hostname** (e.g. `demo.yourcompany.com`) **A record** → your EC2 public IP (prefer **Elastic IP**). **Let’s Encrypt does not issue for bare IPv4** in normal use. |
| **AWS ACM + Application Load Balancer** | Padlock from ACM | Domain in Route 53 (or validated domain), ALB in front of EC2. |
| **Cloudflare proxy** (“orange cloud”) | Padlock from **Cloudflare** to the visitor | Domain on Cloudflare, **A** record to your IP, SSL mode **Full** (origin can keep self-signed) or **Full (strict)** with a real origin cert. |

For a **polished demo**, plan at least a **cheap domain + Let’s Encrypt** (free certs) or **Cloudflare** in front.

### Option B — Let’s Encrypt (production, needs a DNS name)

1. **DNS:** Create an **A record** (e.g. **`ipd-demo.yourdomain.com`**) pointing to your instance’s **public IPv4**. Wait until it resolves from the internet (`dig +short ipd-demo.yourdomain.com`). Use an **Elastic IP** on EC2 so the address does not change after stop/start.

2. **Open port 80** on the security group (Let’s Encrypt **HTTP-01** challenge needs **`http://your-host/.well-known/...`**). Your **`ipd.conf`** already listens on **80** for redirect—good.

3. On the instance (nginx already installed and **`ipd.conf`** active):

   ```bash
   sudo dnf install -y certbot python3-certbot-nginx
   sudo certbot --nginx -d ipd-demo.yourdomain.com
   ```

   Replace with your real hostname. Certbot will adjust the nginx server block or tell you what to merge.

4. **Point `ssl_certificate` at Let’s Encrypt paths** if certbot did not patch **`ipd.conf`** automatically. Typical lines:

   ```nginx
   ssl_certificate     /etc/letsencrypt/live/ipd-demo.yourdomain.com/fullchain.pem;
   ssl_certificate_key /etc/letsencrypt/live/ipd-demo.yourdomain.com/privkey.pem;
   ```

5. Reload nginx:

   ```bash
   sudo nginx -t && sudo systemctl reload nginx
   ```

6. **Renewals:** `sudo systemctl enable --now certbot-renew.timer` (or `certbot renew` in cron). Test: `sudo certbot renew --dry-run`.

7. **Demo URL:** **`https://ipd-demo.yourdomain.com/`** — no self-signed warning.

Further detail: [Certbot nginx user guide](https://eff-certbot.readthedocs.io/en/stable/using.html#nginx).

---

## 5. Install the IPD nginx site config

Copy the repo file into nginx’s **`conf.d`**:

```bash
sudo cp "$IPD_ROOT/deploy/nginx/ipd.conf" /etc/nginx/conf.d/ipd.conf
```

If you used **Let’s Encrypt**, edit the **`ssl_certificate`** lines in **`/etc/nginx/conf.d/ipd.conf`** as described in **Option B** above.

**Test configuration:**

```bash
sudo nginx -t
```

Expected: **`syntax is ok`** and **`test is successful`**.

**Enable and start nginx** (first time):

```bash
sudo systemctl enable --now nginx
sudo systemctl status nginx --no-pager
```

After later edits to **`ipd.conf`**:

```bash
sudo nginx -t && sudo systemctl reload nginx
```

---

## 6. Next.js: bind to localhost and use production mode

With HTTPS at the browser, cookies should be **`Secure`**. Your app derives that from **`X-Forwarded-Proto`** when nginx is configured correctly (the supplied **`ipd.conf`** sets **`$scheme`** to **`https`** for TLS connections).

### 6.1 Build (from `web/`)

```bash
cd "$IPD_ROOT/web"
npm ci
NODE_ENV=production npm run build
```

### 6.2 Environment (`web/.env.production.local`)

Keep server-side calls going **directly to Kong on the host**, not through nginx (avoids extra hops and hairpins):

```dotenv
API_BASE=http://127.0.0.1:8000
NEXT_PUBLIC_API_BASE=http://127.0.0.1:8000
NEXT_PUBLIC_TENANT_SLUG=demo
DEFAULT_TENANT_SLUG=demo
```

Rebuild if you change **`NEXT_PUBLIC_*`** values (they are baked in at build time).

### 6.3 systemd unit (`/etc/systemd/system/ipd-web.service`)

Create the unit file (adjust **`WorkingDirectory`** and **`ExecStart`** **`npm`** path to match your server):

```bash
which npm    # run as ec2-user; use this full path in ExecStart below
```

Example:

```ini
[Unit]
Description=IPD Next.js (behind nginx TLS)
After=network-online.target docker.service
Wants=docker.service

[Service]
Type=simple
User=ec2-user
WorkingDirectory=/opt/ipd/web
Environment=NODE_ENV=production
ExecStart=/usr/bin/npm run start -- --hostname 127.0.0.1 --port 3000
Restart=on-failure
RestartSec=5

[Install]
WantedBy=multi-user.target
```

Replace **`WorkingDirectory`** with **`$IPD_ROOT/web`** if your repo root differs (e.g. **`/opt/ipd/ipd/web`**).

Load and start:

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now ipd-web
sudo systemctl status ipd-web --no-pager
```

**Logs if it fails:**

```bash
journalctl -u ipd-web -n 80 --no-pager
```

**Verify Next listens only on localhost:**

```bash
ss -ltnp | grep 3000 || sudo ss -ltnp | grep 3000
```

Expect **`127.0.0.1:3000`**.

---

## 7. End-to-end checks

Run **on the EC2 instance**:

```bash
# Kong via loopback (unchanged)
curl -fsS http://127.0.0.1:8000/healthz

# Next via loopback
curl -fsSI http://127.0.0.1:3000/ | head -5

# HTTPS via nginx (self-signed: use -k)
curl -fsSk https://127.0.0.1/healthz
curl -fsSk https://127.0.0.1/ | head -20
```

Run **from your laptop** (replace **`YOUR_IP`**):

```bash
curl -fsSk https://YOUR_IP/healthz
curl -fsSk https://YOUR_IP/ | head -20
```

Open in a browser:

- **`https://YOUR_IP/`** — marketing / home (Next)
- **`https://YOUR_IP/login`** — sign-in
- **`https://YOUR_IP/swagger/index.html`** — API docs (Kong → platform **`/swagger`**)
- **`https://YOUR_IP/v1/tenant`** — with required headers (e.g. **`X-Tenant-Slug: demo`**) per your API rules

For **self-signed** certs, use **“Advanced” → proceed** once, or install a proper certificate (**Option B — Let’s Encrypt** above).

---

## 8. Optional: HTTP → HTTPS redirect

The supplied **`ipd.conf`** includes a **`server { listen 80; ... return 301 https://... }`** block. That requires inbound **80** in the security group. If you do **not** want port **80** at all:

1. Remove or comment out that entire **`server { listen 80 ... }`** block in **`/etc/nginx/conf.d/ipd.conf`**.
2. Run **`sudo nginx -t && sudo systemctl reload nginx`**.

Users must then type **`https://`** explicitly (or bookmark HTTPS).

---

## 9. Kong Admin API (port 8001)

The override also binds **`127.0.0.1:8001:8001`**. Admin is for operators only; reach it via **SSH tunnel** from your laptop:

```bash
ssh -i /path/to/key.pem -L 8001:127.0.0.1:8001 ec2-user@YOUR_IP
# then open http://127.0.0.1:8001 on the laptop
```

Do **not** publish **8001** to **`0.0.0.0/0`** on the security group.

---

## 10. Troubleshooting

| Symptom | Things to check |
|---------|------------------|
| **`502 Bad Gateway`** from nginx | **`systemctl status ipd-web`**, **`curl http://127.0.0.1:3000`**, **`docker compose ... ps`**, **`curl http://127.0.0.1:8000/healthz`**. |
| **Browser stuck on HTTP** | You removed port **3000** from SG; use **`https://IP`** only. |
| **Login works but session drops** | Confirm **`X-Forwarded-Proto`** reaches Next (see **`ipd.conf`**); use **`NODE_ENV=production`** for **`next start`**. |
| **`nginx: [emerg] bind() ... failed`** | Another process uses **80/443** (`sudo ss -ltnp 'sport = :443'`). Remove conflicting **`default.conf`** or other sites. |
| **Kong still on `0.0.0.0:8000`** | **`docker-compose.yml`** should use **`127.0.0.1:8000:8000`**. Run **`docker compose up -d --force-recreate gateway`**. Never merge a second file that maps **8000/8001** again — that causes **`address already in use`**. |

---

## 11. Quick command checklist (copy order)

```bash
export IPD_ROOT=/opt/ipd    # fix if different
cd "$IPD_ROOT"

# 1) Kong on loopback only
docker compose up -d --force-recreate gateway
curl -fsS http://127.0.0.1:8000/healthz

# 2) nginx
sudo dnf install -y nginx
sudo rm -f /etc/nginx/conf.d/default.conf
sudo mkdir -p /etc/nginx/ssl
# ... generate certs (Option A self-signed or Option B Let’s Encrypt) ...
sudo cp "$IPD_ROOT/deploy/nginx/ipd.conf" /etc/nginx/conf.d/ipd.conf
sudo nginx -t && sudo systemctl enable --now nginx

# 3) Next (build once, then systemd — §6)
cd "$IPD_ROOT/web" && npm ci && NODE_ENV=production npm run build
# create /etc/systemd/system/ipd-web.service, then:
sudo systemctl daemon-reload && sudo systemctl enable --now ipd-web

# 4) Verify
curl -fsSk https://127.0.0.1/healthz
```

---

## 12. Related docs

- Full EC2 + Vercel runbook: [`DEPLOY_EC2_VERCEL_RUNBOOK.md`](./DEPLOY_EC2_VERCEL_RUNBOOK.md) (Part **B2** for Next on same host).
- Shorter EC2 overview: [`DEPLOY_EC2.md`](./DEPLOY_EC2.md).

Nginx config source in repo: **`deploy/nginx/ipd.conf`**. Kong is bound to **`127.0.0.1:8000`** in **`docker-compose.yml`** (no extra override file).
