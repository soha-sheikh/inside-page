"use client";

import { useQuery } from "@tanstack/react-query";
import { gatewayJson } from "@/lib/client-fetch";
import type { OrgUnit } from "@/types/api";
import { Card, CardBody, CardHeader } from "@/components/ui/card";

export default function OrgUnitsPage() {
  const q = useQuery({
    queryKey: ["org-units"],
    queryFn: () => gatewayJson<OrgUnit[]>("v1/org-units"),
  });

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight text-zinc-900">
          Organisation structure
        </h1>
        <p className="mt-1 text-sm text-zinc-500">
          Wards, campuses, and reporting lines across the tenant.
        </p>
      </div>
      <Card>
        <CardHeader>
          <h2 className="text-sm font-semibold">Units</h2>
        </CardHeader>
        <CardBody className="p-0">
          {q.isLoading && (
            <p className="px-5 py-4 text-sm text-zinc-500">Loading…</p>
          )}
          {q.error && (
            <p className="px-5 py-4 text-sm text-red-600">{String(q.error)}</p>
          )}
          <ul className="divide-y divide-zinc-100">
            {q.data?.map((u) => (
              <li key={u.id} className="px-5 py-4">
                <p className="font-medium text-zinc-900">
                  {u.name}
                </p>
                <p className="text-xs text-zinc-500">{u.path}</p>
              </li>
            ))}
          </ul>
        </CardBody>
      </Card>
    </div>
  );
}
