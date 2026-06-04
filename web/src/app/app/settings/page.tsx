"use client";

import { useQuery } from "@tanstack/react-query";
import { gatewayJson } from "@/lib/client-fetch";
import type { AuthUser } from "@/types/api";
import { Card, CardBody, CardHeader } from "@/components/ui/card";

export default function SettingsPage() {
  const me = useQuery({
    queryKey: ["me"],
    queryFn: () => gatewayJson<AuthUser>("v1/auth/me"),
  });

  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-semibold tracking-tight text-zinc-900">
        Profile
      </h1>
      <Card>
        <CardHeader>
          <h2 className="text-sm font-semibold">Signed-in identity</h2>
        </CardHeader>
        <CardBody>
          {me.isLoading && <p className="text-sm text-zinc-500">Loading…</p>}
          {me.data && (
            <dl className="space-y-3 text-sm">
              <div>
                <dt className="text-xs text-zinc-500">Email</dt>
                <dd className="mt-0.5 font-medium text-zinc-900">
                  {me.data.email}
                </dd>
              </div>
              <div>
                <dt className="text-xs text-zinc-500">Role</dt>
                <dd className="mt-0.5">
                  <span className="rounded-md bg-zinc-100 px-2 py-0.5 text-xs font-medium capitalize text-zinc-700">
                    {me.data.role}
                  </span>
                </dd>
              </div>
            </dl>
          )}
        </CardBody>
      </Card>
    </div>
  );
}
