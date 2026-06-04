# IPD Web (Next.js)

Next.js frontend for the IPD platform. Uses a BFF proxy (`src/app/api/gateway/[...path]`) to talk to the backend through Kong.

## Prerequisites

- Node.js **20+** recommended (Node 18 works for Next 15.x builds in CI, but use Node 20 for best compatibility).
- Backend stack running (recommended): from repo root, run `docker compose up --build` so Kong is on `http://localhost:8000`.

## Environment

Copy the example env file:

```bash
cp .env.local.example .env.local
```

Key variables (`.env.local.example`):

- `API_BASE`: upstream API base (Kong or direct backend). Local default: `http://localhost:8000`
- `NEXT_PUBLIC_API_BASE`: public API base for client bundles (usually same as `API_BASE`)
- `NEXT_PUBLIC_TENANT_SLUG` / `DEFAULT_TENANT_SLUG`: default tenant (local demo default: `demo`)

## Local development

```bash
npm ci
npm run dev
```

Open `http://localhost:3000`.

## Production build check

```bash
npm ci
npm run build
npm run start
```

## Routes

- Public: `/`, `/login`
- App: `/app/*` (dashboard, clinical, ADT, census, nursing, billing, insurance, pharmacy, reports, imports, admin)

## Notes

- Most API calls go through the gateway route at `src/app/api/gateway/[...path]/route.ts` so the browser does not need direct CORS access to the backend.
- If you deploy on Vercel, set `NEXT_PUBLIC_API_BASE` and `API_BASE` to your public Kong HTTPS URL.
