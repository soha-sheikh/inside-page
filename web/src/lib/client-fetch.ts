"use client";

import { defaultTenantSlug } from "@/lib/env";
import { gatewayUrl } from "@/lib/gateway-url";

type RefreshWaiter = (ok: boolean) => void;
const refreshWaiters: RefreshWaiter[] = [];
let refreshRunning = false;

/** Single-flight refresh so parallel 401s do not race refresh-token rotation. */
async function refreshSession(): Promise<boolean> {
  if (refreshRunning) {
    return new Promise((resolve) => {
      refreshWaiters.push(resolve);
    });
  }
  refreshRunning = true;
  try {
    let ok = false;
    try {
      const r = await fetch("/api/auth/refresh", {
        method: "POST",
        credentials: "include",
        headers: { Accept: "application/json" },
      });
      ok = r.ok;
    } catch {
      ok = false;
    }
    const pending = refreshWaiters.splice(0);
    pending.forEach((w) => w(ok));
    return ok;
  } finally {
    refreshRunning = false;
  }
}

async function gatewayFetch(
  path: string,
  init: RequestInit | undefined,
  retried: boolean,
): Promise<Response> {
  const headers = new Headers(init?.headers);
  headers.set("X-Tenant-Slug", defaultTenantSlug());
  if (!headers.has("Accept")) headers.set("Accept", "application/json");
  if (init?.body != null && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }

  const res = await fetch(gatewayUrl(path), {
    ...init,
    headers,
    credentials: "include",
  });

  if (res.status === 401 && !retried) {
    const refreshed = await refreshSession();
    if (refreshed) {
      return gatewayFetch(path, init, true);
    }
  }
  return res;
}

export async function gatewayJson<T>(
  path: string,
  init?: RequestInit,
): Promise<T> {
  const res = await gatewayFetch(path, init, false);
  const text = await res.text();
  if (!res.ok) {
    let msg = text;
    try {
      const j = JSON.parse(text) as { error?: string; detail?: string };
      msg = j.detail ?? j.error ?? text;
    } catch {
      /* keep text */
    }
    throw new Error(msg || res.statusText);
  }
  if (!text) return undefined as T;
  return JSON.parse(text) as T;
}

/** POST/PATCH/DELETE — tolerates empty 204 body. */
export async function gatewayMutate(
  path: string,
  init: RequestInit,
): Promise<void> {
  const headers = new Headers(init.headers);
  if (init.body != null && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }
  headers.set("X-Tenant-Slug", defaultTenantSlug());
  if (!headers.has("Accept")) headers.set("Accept", "application/json");

  const res = await gatewayFetch(path, { ...init, headers }, false);
  const text = await res.text();
  if (!res.ok) {
    let msg = text;
    try {
      const j = JSON.parse(text) as { error?: string; detail?: string };
      msg = j.detail ?? j.error ?? text;
    } catch {
      /* keep */
    }
    throw new Error(msg || res.statusText);
  }
}
