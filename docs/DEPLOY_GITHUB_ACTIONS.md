# GitHub Actions CI/CD → AWS EC2 (backend)

Deploy the **Docker Compose backend** (`api`, `auth`, `notifier`, `paymentd`, Kong, Postgres, Redis, Kafka) to EC2 when code is merged into **`main`**.

This complements the manual runbooks:

- [`DEPLOY_EC2.md`](./DEPLOY_EC2.md) — instance sizing, Compose, TLS
- [`DEPLOY_EC2_VERCEL_RUNBOOK.md`](./DEPLOY_EC2_VERCEL_RUNBOOK.md) — linear EC2 + Vercel checklist
- [`DEPLOY_EC2_NGINX_TLS.md`](./DEPLOY_EC2_NGINX_TLS.md) — nginx on 443 → Kong loopback

**Frontend (Next.js)** is **not** deployed by these workflows. Use Vercel or the EC2 Next.js steps in the runbooks above.

---

## Current setup (what you have today)

| Layer | How it runs |
|--------|-------------|
| **Build** | Multi-stage `Dockerfile` → images `api`, `auth`, `notifier`, `paymentd` (distroless) |
| **Orchestration** | `docker-compose.yml` on one host |
| **Public API** | Kong on **`127.0.0.1:8000`** (loopback); nginx on **443** proxies `/v1`, `/healthz`, `/swagger` |
| **Config** | Root **`.env`** on the server (never committed); Compose substitutes into services |
| **Migrations** | Run automatically when `api` / `auth` start |
| **CI suggestion in README** | `go test`, `go build`, `web` lint/build — **no workflow files existed until you add them** |

**Compose services (backend deploy scope):**

- `gateway` (Kong)
- `api`, `auth`, `notifier`, `paymentd`
- `postgres`, `redis`, `kafka` (Redpanda)

---

## Architecture (CI/CD)

```text
Developer → PR → GitHub Actions (CI: test + build)
                    ↓ merge to main
              GitHub Actions (CD: SSH to EC2)
                    ↓
              /opt/ipd: git pull + docker compose up -d --build
                    ↓
              Kong :8000 (loopback) ← nginx :443 (public)
```

---

## Part A — AWS setup (one-time)

### A1. EC2 instance

Follow [`DEPLOY_EC2.md`](./DEPLOY_EC2.md) or the quick path in [`DEPLOY_EC2_VERCEL_RUNBOOK.md`](./DEPLOY_EC2_VERCEL_RUNBOOK.md):

1. Launch **Amazon Linux 2023** (or Ubuntu 22.04), **t3.medium** or larger for demo+workers.
2. **gp3** root volume **≥ 30 GiB**.
3. Attach an **Elastic IP** (stable DNS/TLS).
4. Security group (minimum):
   - **22** — your office IP (for admin SSH). See **A5** for GitHub Actions SSH.
   - **443** — `0.0.0.0/0` when nginx terminates TLS (recommended).
   - **Do not** expose 5432, 6379, 9092, 8001 publicly.

### A2. Install Docker on the instance

```bash
sudo dnf update -y
sudo dnf install -y docker git
sudo systemctl enable --now docker
sudo usermod -aG docker ec2-user
# Install Compose v2 plugin if missing (see VERCEL runbook Q4)
```

Log out and back in so `docker` works without `sudo`.

### A3. Clone the app on the server

```bash
sudo mkdir -p /opt/ipd && sudo chown ec2-user:ec2-user /opt/ipd
cd /opt/ipd
git clone git@github.com:YOUR_ORG/IPD.git .
cp .env.example .env
nano .env   # set JWT_SIGNING_KEY (32+ chars), remove IPD_INSECURE_NO_AUTH for prod
```

**Production `.env` checklist:**

| Variable | Required in prod |
|----------|------------------|
| `JWT_SIGNING_KEY` | Yes (same value for api + auth via Compose) |
| `IPD_INSECURE_NO_AUTH` | **Unset** / false |
| `HTTP_ACCESS_LOG` | `0` on small instances (optional) |
| Provider keys | As needed (SendGrid, Razorpay, etc.) |

First boot:

```bash
cd /opt/ipd
docker compose up -d --build
curl -fsS http://127.0.0.1:8000/healthz
```

Install **nginx** + TLS when ready ([`DEPLOY_EC2_NGINX_TLS.md`](./DEPLOY_EC2_NGINX_TLS.md)).

### A4. Git access on EC2 (private repo)

GitHub Actions will run `git pull` on the server. The instance needs read access:

1. On EC2, generate a deploy key:
   ```bash
   ssh-keygen -t ed25519 -f ~/.ssh/ipd_deploy -N "" -C "ipd-ec2-deploy"
   cat ~/.ssh/ipd_deploy.pub
   ```
2. GitHub → **Repository → Settings → Deploy keys → Add** — paste public key, **read-only**.
3. On EC2:
   ```bash
   cd /opt/ipd
   git remote set-url origin git@github.com:YOUR_ORG/IPD.git
   # ~/.ssh/config:
   # Host github.com
   #   IdentityFile ~/.ssh/ipd_deploy
   #   IdentitiesOnly yes
   git pull origin main
   ```

### A5. SSH access for GitHub Actions (deploy)

GitHub-hosted runners need SSH to your instance.

**Option 1 — Dedicated deploy key (common)**

1. On your laptop (or EC2), generate a key **only for CI** (not your personal key):
   ```bash
   ssh-keygen -t ed25519 -f github_actions_deploy -N "" -C "github-actions-ipd"
   ```
2. Append **`github_actions_deploy.pub`** to EC2:
   ```bash
   # on EC2 as ec2-user
   mkdir -p ~/.ssh && chmod 700 ~/.ssh
   echo "PASTE_PUBLIC_KEY" >> ~/.ssh/authorized_keys
   chmod 600 ~/.ssh/authorized_keys
   ```
3. Store **`github_actions_deploy`** (private) in GitHub → **Settings → Secrets and variables → Actions** as `EC2_SSH_PRIVATE_KEY` (entire file including `BEGIN/END` lines).

**Option 2 — Self-hosted runner on EC2 (recommended for production)**

- Install a GitHub Actions runner on the same VPC/instance.
- No inbound SSH from the public internet for deploy.
- Workflow uses `runs-on: self-hosted` and runs `scripts/deploy-ec2-remote.sh` locally.

**Option 3 — AWS SSM Run Command**

- No SSH; workflow uses IAM credentials + `aws ssm send-command`.
- More setup; best for locked-down security groups.

**Security group note:** GitHub-hosted runner IPs change. Either:

- Allow **SSH (22)** from a narrow range (not practical for github.com), or
- Use a **self-hosted runner**, or
- Use **SSM** without opening 22 to the world.

For a first demo, teams often temporarily allow **22** from `0.0.0.0/0` **only with key-based auth** and fail2ban — tighten before production.

### A6. GitHub repository secrets

| Secret | Example | Used for |
|--------|---------|----------|
| `EC2_HOST` | `54.1.2.3` or EIP DNS | SSH host |
| `EC2_USER` | `ec2-user` (AL2023) or `ubuntu` | SSH user |
| `EC2_SSH_PRIVATE_KEY` | PEM/OpenSSH private key | SSH auth |
| `EC2_APP_DIR` | `/opt/ipd` (optional; default in script) | Deploy path |

Optional (if you add Slack/email later): `SLACK_WEBHOOK_URL`, etc.

**Do not** put `JWT_SIGNING_KEY` or DB passwords in GitHub Secrets for this SSH-pull flow — keep them only in `/opt/ipd/.env` on the server.

---

## Part B — GitHub Actions workflows (in this repo)

Two workflows under `.github/workflows/`:

| Workflow | Trigger | Purpose |
|----------|---------|---------|
| **`ci.yml`** | PR + push to `main` | Backend only: `go vet`, `go test`, build all Go binaries |
| **`deploy-ec2.yml`** | Push to **`main`** only | Waits for CI, then SSH → `git pull` + `docker compose up -d --build` |

**Frontend:** not in GitHub Actions — use **Vercel**. Local/pre-push hooks: [`PRE_COMMIT_AND_BRANCH_PROTECTION.md`](./PRE_COMMIT_AND_BRANCH_PROTECTION.md).

### B1. Enable Actions

1. GitHub → **Actions** tab → enable workflows if prompted.
2. Merge the workflow files to `main` (or push directly once secrets exist).

### B2. Branch protection (recommended)

**Settings → Branches → Add rule** for `main`:

- Require PR before merge
- Require status check **`CI`** (from `ci.yml`) to pass
- Optionally require `Deploy` only after merge (deploy runs on push to main)

### B3. What deploy does (remote script)

`scripts/deploy-ec2-remote.sh` on the server:

1. `cd /opt/ipd`
2. `git fetch` + `reset --hard origin/main`
3. `docker compose up -d --build`
4. Prune dangling images (optional)
5. `curl` Kong health on loopback

Rollback: SSH in and `git reset --hard <previous-sha>` then re-run compose.

---

## Part C — First deploy checklist

- [ ] EC2 running, `.env` configured, manual `docker compose up` works
- [ ] Deploy key on EC2 can `git pull` from GitHub
- [ ] GitHub secrets `EC2_HOST`, `EC2_USER`, `EC2_SSH_PRIVATE_KEY` set
- [ ] Security group allows SSH from your chosen method (runner / your IP)
- [ ] Workflows merged to `main`
- [ ] Actions tab shows green **CI** then green **Deploy to EC2**
- [ ] `curl -fsSk https://YOUR_HOST/healthz` (or on-instance loopback curl)

---

## Part D — Evolution (after demo)

| Stage | Change |
|-------|--------|
| **Images** | Build in CI, push to **ECR**, EC2 `docker compose pull` (faster deploys) |
| **Database** | **RDS** for Postgres; update `DATABASE_URL` / `AUTH_DATABASE_URL` |
| **Secrets** | **AWS SSM Parameter Store** or Secrets Manager instead of flat `.env` |
| **Zero-downtime** | Blue/green or second instance behind ALB |
| **Frontend** | Vercel project linked to same repo (`web/` root) — see Vercel runbook |
| **K8s** | Optional `deploy/k8s/` manifests already in repo for later |

---

## Troubleshooting

| Symptom | Check |
|---------|--------|
| SSH fails in Actions | Secrets, security group :22, correct user, key format |
| `git pull` fails on EC2 | Deploy key on GitHub, `origin` URL, `~/.ssh/config` |
| `compose build` OOM | Instance size; `HTTP_ACCESS_LOG=0`; build once off-peak |
| Health check fails | `docker compose ps`, `docker compose logs api gateway` |
| API up but browser login fails | HTTPS/nginx, `JWT_SIGNING_KEY`, cookie `Secure` / `API_BASE` on frontend |

---

## Related files

- `.github/workflows/ci.yml`
- `.github/workflows/deploy-ec2.yml`
- `scripts/deploy-ec2-remote.sh`
- `docker-compose.yml`, `Dockerfile`, `deploy/nginx/ipd.conf`
