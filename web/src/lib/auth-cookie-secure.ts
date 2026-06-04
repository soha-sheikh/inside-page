import type { NextRequest } from "next/server";

/**
 * Whether auth cookies should use the Secure attribute.
 * Do not tie this to NODE_ENV: a production build is often served over plain
 * HTTP (e.g. EC2 demo) and browsers will ignore Secure cookies on http://.
 *
 * Optional override: AUTH_COOKIE_SECURE=true|false (or 1|0).
 */
export function authCookieSecure(req: NextRequest): boolean {
  const explicit = process.env.AUTH_COOKIE_SECURE?.toLowerCase();
  if (explicit === "false" || explicit === "0") return false;
  if (explicit === "true" || explicit === "1") return true;

  const forwarded = req.headers
    .get("x-forwarded-proto")
    ?.split(",")[0]
    ?.trim()
    .toLowerCase();
  if (forwarded === "https") return true;
  if (forwarded === "http") return false;

  return req.nextUrl.protocol === "https:";
}
