export const tenantCookieName = "ipd_active_tenant";

export const defaultTenantSlug = () =>
  process.env.NEXT_PUBLIC_TENANT_SLUG ?? process.env.DEFAULT_TENANT_SLUG ?? "demo";

export function allowedTenantSlugs(): string[] {
  const raw =
    process.env.NEXT_PUBLIC_ALLOWED_TENANT_SLUGS ??
    process.env.ALLOWED_TENANT_SLUGS ??
    defaultTenantSlug();
  const values = raw
    .split(",")
    .map((value) => value.trim())
    .filter(Boolean);
  return values.length ? Array.from(new Set(values)) : [defaultTenantSlug()];
}

export function resolveTenantSlug(candidate?: string | null): string {
  const fallback = defaultTenantSlug();
  if (!candidate) return fallback;
  return allowedTenantSlugs().includes(candidate) ? candidate : fallback;
}

function normalizeServerLoopback(url: string): string {
  try {
    const parsed = new URL(url);
    if (parsed.hostname === "localhost") {
      parsed.hostname = "127.0.0.1";
    }
    return parsed.toString().replace(/\/$/, "");
  } catch {
    return url;
  }
}

export const apiBase = () =>
  normalizeServerLoopback(
    process.env.API_BASE ??
      process.env.NEXT_PUBLIC_API_BASE ??
      "http://localhost:8000",
  );
