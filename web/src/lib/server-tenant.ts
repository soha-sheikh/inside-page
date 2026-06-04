import { cookies } from "next/headers";
import { apiBase, resolveTenantSlug, tenantCookieName } from "@/lib/env";
import type { Tenant } from "@/types/api";

/** Public tenant metadata for SSR (no JWT). */
export async function fetchTenantPublic(): Promise<Tenant | null> {
  try {
    const jar = await cookies();
    const tenantSlug = resolveTenantSlug(jar.get(tenantCookieName)?.value);
    const res = await fetch(`${apiBase()}/v1/tenant`, {
      headers: { "X-Tenant-Slug": tenantSlug },
      next: { revalidate: 120 },
    });
    if (!res.ok) return null;
    return (await res.json()) as Tenant;
  } catch {
    return null;
  }
}
