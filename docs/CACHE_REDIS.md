# Redis cache and rate limiting

Redis is shared by **auth** (login rate limits) and the **platform API** (caching + optional rate limits).

## Uses

| Key prefix | Purpose | TTL | Invalidation |
|------------|---------|-----|--------------|
| `auth:rl:ip:*` | Auth login sliding window | window + 2s | automatic (ZSET trim) |
| `api:rl:ip:*` | Platform API per-IP limit | window + 2s | automatic |
| `{prefix}:tenant:slug:*` | Tenant resolution | `REDIS_CACHE_TENANT_TTL` (10m) | rare (tenant rename) |
| `{prefix}:authz:tenant_access:*` | User ↔ tenant membership | 2m | RBAC / assignment changes |
| `{prefix}:authz:rbac:*` | Hospital permission keys | 2m | grant / assignment changes |

Default prefix: `ipd:v1` (`REDIS_CACHE_PREFIX`).

## Eviction strategy (avoid Redis burst)

1. **Every cache key has TTL** — no permanent keys except rate-limit windows (short).
2. **Max value size** — `REDIS_CACHE_MAX_VALUE_BYTES` (default 64 KiB); oversize values are rejected or deleted on read.
3. **Invalidation on writes** — RBAC grant/assignment updates call `InvalidateUser` or `InvalidateHospital` (bounded `SCAN` delete, max `REDIS_CACHE_SCAN_DELETE_LIMIT` keys per call).
4. **Server-side cap** — Redis runs with `--maxmemory 256mb --maxmemory-policy allkeys-lru` in Compose (drops least-recently-used keys under pressure).
5. **Cache-aside** — on Redis error, code falls through to Postgres (degraded, not down).

## Configuration

```bash
REDIS_ADDR=redis:6379
RATE_LIMIT_PER_IP_PER_MIN=120          # platform API; 0 = disabled
REDIS_CACHE_PREFIX=ipd:v1
REDIS_CACHE_TENANT_TTL=10m
REDIS_CACHE_TENANT_ACCESS_TTL=2m
REDIS_CACHE_RBAC_TTL=2m
REDIS_CACHE_MAX_VALUE_BYTES=65536
REDIS_CACHE_SCAN_DELETE_LIMIT=500
```

Auth service uses the same `REDIS_ADDR` with prefix `auth:rl:ip`.

## What is not cached

- Clinical / billing mutations (always Postgres).
- Notification queue (Kafka + Postgres).
- Idempotency replay store (Postgres).

Future candidates: hospital metadata by ID, permissions catalog (longer TTL + version key).
