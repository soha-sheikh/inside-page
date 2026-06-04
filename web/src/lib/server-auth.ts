import { cookies } from "next/headers";
import { apiBase } from "@/lib/env";
import type { AuthUser } from "@/types/api";

export async function loadCurrentUser(): Promise<AuthUser | null> {
  const jar = await cookies();
  const token = jar.get("ipd_access_token")?.value;
  if (!token) return null;

  const res = await fetch(`${apiBase()}/v1/auth/me`, {
    headers: {
      Authorization: `Bearer ${token}`,
    },
    cache: "no-store",
  });
  if (!res.ok) return null;
  return (await res.json()) as AuthUser;
}
