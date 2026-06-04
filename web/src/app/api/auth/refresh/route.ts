import { NextRequest, NextResponse } from "next/server";
import { authCookieSecure } from "../../../../lib/auth-cookie-secure";
import { apiBase } from "@/lib/env";

/** Exchanges httpOnly refresh cookie for new access + refresh (rotation). */
export async function POST(req: NextRequest) {
  const secure = authCookieSecure(req);
  const refresh = req.cookies.get("ipd_refresh_token")?.value;
  if (!refresh) {
    return NextResponse.json({ error: "no_refresh_token" }, { status: 401 });
  }

  const upstream = await fetch(`${apiBase()}/v1/auth/refresh`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ refresh_token: refresh }),
  });

  const text = await upstream.text();
  const res = new NextResponse(text, {
    status: upstream.status,
    headers: {
      "Content-Type": upstream.headers.get("content-type") ?? "application/json",
    },
  });

  if (!upstream.ok) return res;

  try {
    const data = JSON.parse(text) as {
      access_token?: string;
      refresh_token?: string;
      expires_in?: number;
      refresh_expires_in?: number;
    };
    if (data.access_token) {
      res.cookies.set("ipd_access_token", data.access_token, {
        httpOnly: true,
        sameSite: "lax",
        path: "/",
        maxAge: data.expires_in ?? 60 * 60,
        secure,
      });
    }
    if (data.refresh_token) {
      res.cookies.set("ipd_refresh_token", data.refresh_token, {
        httpOnly: true,
        sameSite: "lax",
        path: "/",
        maxAge: data.refresh_expires_in ?? 60 * 60 * 24 * 30,
        secure,
      });
    }
  } catch {
    /* ignore cookie attach if body not JSON */
  }

  return res;
}
