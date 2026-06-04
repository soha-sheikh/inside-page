import { cookies } from "next/headers";
import { NextRequest, NextResponse } from "next/server";
import { apiBase, resolveTenantSlug, tenantCookieName } from "@/lib/env";

export const runtime = "nodejs";

async function proxy(req: NextRequest, segments: string[]) {
  const path = "/" + segments.join("/");
  const upstreamUrl = new URL(path + new URL(req.url).search, apiBase());

  const jar = await cookies();
  const token = jar.get("ipd_access_token")?.value;
  const tenantSlug = resolveTenantSlug(jar.get(tenantCookieName)?.value);

  const headers = new Headers();
  // Pin tenant and auth at the BFF so browser callers cannot smuggle
  // alternate tenant headers or bearer tokens upstream.
  headers.set("X-Tenant-Slug", tenantSlug);
  if (token) headers.set("Authorization", `Bearer ${token}`);

  const ct = req.headers.get("content-type");
  if (ct) headers.set("Content-Type", ct);
  const accept = req.headers.get("accept");
  if (accept) headers.set("Accept", accept);
  const rid = req.headers.get("x-request-id");
  if (rid) headers.set("X-Request-Id", rid);
  const ik = req.headers.get("idempotency-key");
  if (ik) headers.set("Idempotency-Key", ik);

  const init: RequestInit = { method: req.method, headers };
  if (req.method !== "GET" && req.method !== "HEAD") {
    init.body = await req.arrayBuffer();
  }

  const upstream = await fetch(upstreamUrl, init);
  const out = new NextResponse(upstream.body, { status: upstream.status });
  upstream.headers.forEach((v, k) => {
    const lk = k.toLowerCase();
    if (
      lk === "transfer-encoding" ||
      lk === "connection" ||
      lk === "set-cookie"
    )
      return;
    out.headers.set(k, v);
  });
  return out;
}

type Ctx = { params: Promise<{ path: string[] }> };

export async function GET(req: NextRequest, ctx: Ctx) {
  const { path } = await ctx.params;
  return proxy(req, path);
}
export async function POST(req: NextRequest, ctx: Ctx) {
  const { path } = await ctx.params;
  return proxy(req, path);
}
export async function PATCH(req: NextRequest, ctx: Ctx) {
  const { path } = await ctx.params;
  return proxy(req, path);
}
export async function DELETE(req: NextRequest, ctx: Ctx) {
  const { path } = await ctx.params;
  return proxy(req, path);
}
export async function PUT(req: NextRequest, ctx: Ctx) {
  const { path } = await ctx.params;
  return proxy(req, path);
}
