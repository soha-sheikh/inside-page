import { NextRequest, NextResponse } from "next/server";
import { apiBase } from "@/lib/env";

export async function POST(req: NextRequest) {
  const access = req.cookies.get("ipd_access_token")?.value;
  const refresh = req.cookies.get("ipd_refresh_token")?.value;

  const headers: Record<string, string> = { "Content-Type": "application/json" };
  if (access) headers.Authorization = `Bearer ${access}`;

  let body: string | undefined;
  try {
    const j = await req.json();
    if (j?.refresh_token) body = JSON.stringify({ refresh_token: j.refresh_token });
  } catch {
    /* optional body */
  }
  if (!body && refresh) body = JSON.stringify({ refresh_token: refresh });

  await fetch(`${apiBase()}/v1/auth/logout`, {
    method: "POST",
    headers,
    body: body ?? "{}",
  }).catch(() => undefined);

  const res = NextResponse.json({ ok: true });
  res.cookies.delete("ipd_access_token");
  res.cookies.delete("ipd_refresh_token");
  return res;
}
