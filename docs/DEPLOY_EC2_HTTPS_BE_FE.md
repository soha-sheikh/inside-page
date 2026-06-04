# HTTPS for backend and frontend on EC2 (detailed steps)

## Read this first: HTTPS is not SSH

People often say “SSH certificate” when they mean **TLS/SSL for HTTPS**. They are different:

| | **SSH** | **HTTPS (TLS)** |
|---|---------|------------------|
| **Purpose** | Remote login to the server (`ssh ec2-user@…`) | Encrypted **web** traffic in the browser |
| **Typical keys** | `~/.ssh/id_rsa`, `.pem` key pair from AWS | TLS certificate + private key (e.g. from **OpenSSL** or **Let’s Encrypt**) |
| **Ports** | **22** | **443** (and sometimes **80** → redirect) |
| **This guide** | Optional short section at the end | **Main procedure below** — one **`https://`** URL for **frontend (Next)** and **backend (Kong/API)** |

**Goal (HTTPS):** Browsers use **`https://YOUR_PUBLIC_IP/`** (or your domain) on port **443**. **nginx** terminates TLS using a certificate you create with **OpenSSL** (self-signed) or **certbot** (Let’s Encrypt). nginx then forwards:

- **Frontend:** paths like `/`, `/app`, `/login`, `/api/…` → Next.js on **`127.0.0.1:3000`**
- **Backend:** `/v1/…`, `/healthz`, `/swagger` → Kong on **`127.0.0.1:8000`**

Repo files used everywhere below:

- **`docker-compose.yml`** — Kong gateway is published on **`127.0.0.1:8000`** and **`127.0.0.1:8001`** only (not on the public interface)
- **`deploy/nginx/ipd.conf`** — nginx TLS + routing

More background and diagrams: **[`DEPLOY_EC2_NGINX_TLS.md`](./DEPLOY_EC2_NGINX_TLS.md)**.

---

## Assumptions

- **OS:** Amazon Linux 2023 on EC2 (commands use `dnf`).
- **Stack:** IPD repo cloned on the instance; **`docker compose`** already runs Postgres, Kong, `api`, `auth`, etc.
- **Shell:** You can run **`sudo`** and edit files as **`ec2-user`** (or another user — adjust paths and `User=` in systemd).

Set the repo root (directory that contains **`docker-compose.yml`**) — **change this if yours differs** (e.g. `/opt/ipd/ipd`):

```bash
export IPD_ROOT=/opt/ipd
cd "$IPD_ROOT"
```

---

## Part A — HTTPS for backend + frontend (full procedure)

### Step 1 — AWS security group

1. In **EC2** → your instance → **Security** → security group → **Edit inbound rules**.
2. Add:
   - **HTTPS**, TCP **443**, source as needed (demo: `0.0.0.0/0`; tighter: **My IP**).
   - **HTTP**, TCP **80**, same source — **only if** you keep the HTTP→HTTPS redirect in nginx (default **`ipd.conf`**). If you will not open **80**, see Step 10 (optional).
3. Keep **SSH**, TCP **22**, restricted (e.g. **My IP**) — that is real **SSH** admin access, separate from HTTPS.
4. Later, after HTTPS works, you may **remove** public **8000** and **3000** so only **443** (and **80** if used) face the internet.

### Step 2 — Confirm Docker stack is healthy

```bash
cd "$IPD_ROOT"
docker compose ps
curl -fsS http://127.0.0.1:8000/healthz
```

If **`curl`** fails, bring the stack up: **`docker compose up -d`**, then retry.

### Step 3 — Ensure Kong is on localhost only (default in repo)

**`docker-compose.yml`** already publishes Kong on **`127.0.0.1:8000`** and **`127.0.0.1:8001`**. Do **not** add a second compose file that maps the same host ports again — Docker Compose **merges** `ports` lists and duplicate host bindings fail with **`address already in use`**.

Apply / refresh the stack:

```bash
cd "$IPD_ROOT"
docker compose up -d --force-recreate gateway
```

Verify:

```bash
ss -ltnp | grep 8000 || sudo ss -ltnp | grep 8000
curl -fsS http://127.0.0.1:8000/healthz
```

You want **`127.0.0.1:8000`** in `ss` output, not **`0.0.0.0:8000`**.

### Step 4 — Install nginx

```bash
sudo dnf install -y nginx
nginx -v
```

Remove the default site if it would conflict on port **80**:

```bash
sudo rm -f /etc/nginx/conf.d/default.conf
```

### Step 5 — Create TLS certificate and key with OpenSSL (self-signed)

This is what enables **HTTPS**. It is **not** an SSH key.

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

**`deploy/nginx/ipd.conf`** expects exactly:

- **`/etc/nginx/ssl/ipd.crt`**
- **`/etc/nginx/ssl/ipd.key`**

If you use a **DNS name** instead of IP, set **`-subj "/CN=your.hostname.com"`** to match what users type in the browser.

**Production:** replace self-signed with **Let’s Encrypt** (`certbot`) and update the `ssl_certificate` / `ssl_certificate_key` paths in **`ipd.conf`** — see **[`DEPLOY_EC2_NGINX_TLS.md`](./DEPLOY_EC2_NGINX_TLS.md)** section 4B.

### Step 6 — Install the IPD nginx configuration

```bash
sudo cp "$IPD_ROOT/deploy/nginx/ipd.conf" /etc/nginx/conf.d/ipd.conf
sudo nginx -t
```

You must see **syntax is ok** and **test is successful**.

```bash
sudo systemctl enable --now nginx
sudo systemctl status nginx --no-pager
```

After any edit to **`ipd.conf`**:

```bash
sudo nginx -t && sudo systemctl reload nginx
```

### Step 7 — What nginx is doing (sanity check)

In **`ipd.conf`**:

- **`listen 443 ssl`** — HTTPS entry.
- **`X-Forwarded-Proto $scheme`** — tells Next the client used **https** (needed for **Secure** cookies).
- **`location ^~ /v1`**, **`/healthz`**, **`/swagger`** → upstream Kong **`127.0.0.1:8000`** (**backend**).
- **`location /`** → Next **`127.0.0.1:3000`** (**frontend** and same-origin **`/api/...`** BFF).

### Step 8 — Next.js: environment file

```bash
cd "$IPD_ROOT/web"
nano .env.production.local
```

Minimum (server talks to Kong on the **host loopback**, not through nginx):

```dotenv
API_BASE=http://127.0.0.1:8000
NEXT_PUBLIC_API_BASE=http://127.0.0.1:8000
NEXT_PUBLIC_TENANT_SLUG=demo
DEFAULT_TENANT_SLUG=demo
```

Save and exit. **`NEXT_PUBLIC_*`** values are baked in at **build** time.

### Step 9 — Build Next.js for production

```bash
cd "$IPD_ROOT/web"
npm ci
NODE_ENV=production npm run build
```

### Step 10 — Run Next.js bound to localhost (systemd)

Next must listen on **`127.0.0.1:3000`** so only nginx reaches it from the network.

Find npm:

```bash
which npm
```

Create **`/etc/systemd/system/ipd-web.service`** (use your real **`WorkingDirectory`** and **`ExecStart`** npm path):

```ini
[Unit]
Description=IPD Next.js (HTTPS via nginx)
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

Enable and start:

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now ipd-web
sudo systemctl status ipd-web --no-pager
```

If it fails:

```bash
journalctl -u ipd-web -n 100 --no-pager
```

Confirm:

```bash
ss -ltnp | grep 3000 || sudo ss -ltnp | grep 3000
```

Expect **`127.0.0.1:3000`**.

### Step 11 — Verify HTTPS (backend + frontend) on the instance

```bash
curl -fsSk https://127.0.0.1/healthz
curl -fsSk https://127.0.0.1/ | head -20
```

**`-k`** skips verifying the self-signed cert (fine for quick tests).

### Step 12 — Verify from your laptop

Replace **`YOUR_PUBLIC_IP`**:

```bash
curl -fsSk https://YOUR_PUBLIC_IP/healthz
curl -fsSk https://YOUR_PUBLIC_IP/ | head -20
```

In a browser:

1. Open **`https://YOUR_PUBLIC_IP/`** — accept the certificate warning if self-signed.
2. **`https://YOUR_PUBLIC_IP/login`** — frontend.
3. **`https://YOUR_PUBLIC_IP/swagger/index.html`** — API docs (backend through Kong).

### Step 13 — Optional: remove public ports 8000 and 3000

After everything works:

1. Edit the instance security group and **delete** inbound rules that expose **8000** and **3000** to the world (if present).
2. You still manage the box over **SSH :22** and users use **HTTPS :443**.

### Step 14 — Optional: disable HTTP port 80 redirect

If you do **not** want to open **80** in the security group, edit **`/etc/nginx/conf.d/ipd.conf`**, comment out or remove the entire **`server { listen 80; ... return 301 ... }`** block, then:

```bash
sudo nginx -t && sudo systemctl reload nginx
```

Users must open **`https://...`** explicitly.

### Step 15 — Operations checklist (updates)

| When you change… | Do this |
|------------------|---------|
| Go API / Kong / `.env` in Compose | `docker compose ... up -d --build` as needed |
| **`web/`** code or server env | `cd "$IPD_ROOT/web" && NODE_ENV=production npm run build` then **`sudo systemctl restart ipd-web`** |
| nginx routing or TLS paths | Edit **`/etc/nginx/conf.d/ipd.conf`**, then **`sudo nginx -t && sudo systemctl reload nginx`** |

---

## Part B — If you literally meant “SSH” (admin access to EC2)

This is **not** required for HTTPS; it is how **you** log into the server.

1. **Launch / key pair:** When you created the EC2 instance, you downloaded a **`.pem`** key (or use Session Manager without SSH keys).
2. **Security group:** Inbound **TCP 22** from **My IP** (or your bastion), not open to the world if avoidable.
3. **Connect from your laptop:**

   ```bash
   chmod 400 /path/to/your-key.pem
   ssh -i /path/to/your-key.pem ec2-user@YOUR_PUBLIC_IP
   ```

4. **Kong Admin (8001)** is bound to **localhost** with the nginx compose override. To open it in a browser **safely**, use an **SSH tunnel**:

   ```bash
   ssh -i /path/to/your-key.pem -L 8001:127.0.0.1:8001 ec2-user@YOUR_PUBLIC_IP
   ```

   Then on the laptop visit **`http://127.0.0.1:8001`**. Do **not** publish **8001** on a public security group rule.

---

## Troubleshooting (HTTPS)

| Problem | What to check |
|---------|----------------|
| **Connection refused** on **443** | Security group **443**, **`sudo systemctl status nginx`**, **`sudo ss -ltnp \| grep 443`** |
| **502** from nginx | **`systemctl status ipd-web`**, **`curl -sI http://127.0.0.1:3000/`**, **`curl http://127.0.0.1:8000/healthz`**, **`docker compose ps`** |
| **Login broken** | **`NODE_ENV=production`** for Next; nginx must send **`X-Forwarded-Proto`** (included in **`ipd.conf`**) |
| **Certificate warnings** | Expected for **self-signed**; use **Let’s Encrypt** for a trusted cert |

---

## Related documentation

- **[`DEPLOY_EC2_NGINX_TLS.md`](./DEPLOY_EC2_NGINX_TLS.md)** — same architecture, extra detail (Let’s Encrypt, diagrams).
- **[`DEPLOY_EC2_VERCEL_RUNBOOK.md`](./DEPLOY_EC2_VERCEL_RUNBOOK.md)** — Part **B2** if Next runs on the same EC2 without Vercel.
- **[`DEPLOY_EC2.md`](./DEPLOY_EC2.md)** — high-level EC2 options.
