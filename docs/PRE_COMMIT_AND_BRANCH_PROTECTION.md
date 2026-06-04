# Pre-commit hooks & blocking bad pushes

Backend-only checks. **Frontend** lint/build stays on **Vercel**.

---

## Why `IPD_INSECURE_NO_AUTH` was in CI (removed)

`IPD_INSECURE_NO_AUTH=true` tells the API to run **without JWT authentication** when `JWT_SIGNING_KEY` is unset. It exists for **local dev only** (see `.env.example`).

It was added to CI as a shortcut because some `config` tests called `Load()` without setting `JWT_SIGNING_KEY`, and `go test` inherited that failure. That was the wrong fix.

**Now:**

- Config tests set a dummy `JWT_SIGNING_KEY` (32+ chars).
- CI runs `go test` with **no** insecure bypass.
- Production EC2 must **never** set `IPD_INSECURE_NO_AUTH`.

---

## Install local hooks (every developer)

From repo root:

```bash
make hooks-install
```

Or manually (works even when `pre-commit` is not on your PATH after pip install on macOS):

```bash
python3 -m pip install --user pre-commit
python3 -m pre_commit install
python3 -m pre_commit install --hook-type pre-push
```

Optional: add pip’s script directory to PATH (macOS example):

```bash
export PATH="$(python3 -m site --user-base)/bin:$HOME/.local/bin:$PATH"
```

| Hook | When | What |
|------|------|------|
| **pre-commit** | `git commit` | `gofmt`, `go vet`, whitespace/yaml checks |
| **pre-push** | `git push` | `go test ./... -short -count=1` |

If tests fail, **push is rejected** locally.

Emergency bypass (discouraged): `git push --no-verify`

---

## Block pushes on GitHub (team enforcement)

Local hooks can be skipped with `--no-verify`. To stop bad code reaching `main`:

1. GitHub → **Settings → Branches** → **Add branch protection rule** for `main`.
2. Enable:
   - **Require a pull request before merging**
   - **Require status checks to pass before merging**
   - Select check: **`Go vet, test & build`** (from `.github/workflows/ci.yml`)
3. Enable **Require branches to be up to date before merging** (recommended).

Direct pushes to `main` will then fail unless checks pass (or admins bypass).

Optional: **Do not allow bypassing the above settings** for admins in production repos.

---

## CI vs CD

| Workflow | Trigger | Purpose |
|----------|---------|---------|
| `ci.yml` | PR + push to `main` | Backend vet, test, build |
| `deploy-ec2.yml` | Push to `main` | Reuses CI, then SSH deploy to EC2 |

Frontend: Vercel project on `web/` — separate pipeline.
