"use client";

import { useMemo, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { gatewayJson } from "@/lib/client-fetch";
import type { AuditEntry, AuthUser } from "@/types/api";
import { PageHeader } from "@/components/app/page-header";
import { Card, CardBody, CardHeader } from "@/components/ui/card";
import { SelectField } from "@/components/ui/select-field";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";

const RESOURCE_OPTIONS = [
  { value: "", label: "All resources" },
  { value: "patient", label: "Patients" },
  { value: "encounter", label: "Encounters" },
  { value: "lab_order", label: "Lab orders" },
  { value: "pharmacy_order", label: "Pharmacy orders" },
  { value: "bill", label: "Bills" },
  { value: "insurance_claim", label: "Insurance claims" },
  { value: "hospital_rbac_assignment", label: "RBAC assignments" },
];

const LIMIT_OPTIONS = [
  { value: "25", label: "25 rows" },
  { value: "50", label: "50 rows" },
  { value: "100", label: "100 rows" },
];

function methodTone(method?: string | null) {
  switch ((method ?? "").toUpperCase()) {
    case "POST":
      return "emerald";
    case "PATCH":
      return "amber";
    case "PUT":
      return "sky";
    case "DELETE":
      return "rose";
    default:
      return "neutral";
  }
}

export default function AuditLogPage() {
  const [resourceType, setResourceType] = useState("");
  const [limit, setLimit] = useState("50");

  const me = useQuery({
    queryKey: ["me"],
    queryFn: () => gatewayJson<AuthUser>("v1/auth/me"),
  });

  const query = useMemo(() => {
    const q = new URLSearchParams({ limit });
    if (resourceType) q.set("resource_type", resourceType);
    return q.toString();
  }, [limit, resourceType]);

  const audit = useQuery({
    queryKey: ["audit-log", resourceType, limit],
    enabled: me.data?.role === "admin",
    queryFn: () => gatewayJson<AuditEntry[]>(`v1/audit-log?${query}`),
  });

  if (me.isLoading) {
    return <p className="text-sm text-zinc-500">Loading…</p>;
  }

  if (me.data?.role !== "admin") {
    return (
      <div className="rounded-xl border border-amber-200/80 bg-amber-50/90 px-5 py-6 text-sm text-amber-950">
        <p className="font-medium">Restricted area</p>
        <p className="mt-2 text-amber-900/80">
          Audit history is visible only to platform administrators.
        </p>
      </div>
    );
  }

  return (
    <div className="space-y-10">
      <PageHeader
        eyebrow="Governance"
        title="Audit log"
        description="Immutable activity history for operational and access-control changes across the tenant."
        actions={
          <Button
            type="button"
            variant="secondary"
            onClick={() => void audit.refetch()}
            disabled={audit.isFetching}
          >
            {audit.isFetching ? "Refreshing…" : "Refresh"}
          </Button>
        }
      />

      <Card>
        <CardHeader className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
          <div>
            <h2 className="text-sm font-semibold text-[var(--ink)]">
              Activity stream
            </h2>
            <p className="mt-1 text-xs text-[var(--muted)]">
              Recent successful mutations captured by the platform middleware.
            </p>
          </div>
          <div className="grid w-full gap-3 sm:w-auto sm:grid-cols-2">
            <SelectField
              label="Resource"
              options={RESOURCE_OPTIONS}
              value={resourceType}
              onChange={(e) => setResourceType(e.target.value)}
              showBlankOption={false}
            />
            <SelectField
              label="Window"
              options={LIMIT_OPTIONS}
              value={limit}
              onChange={(e) => setLimit(e.target.value)}
              showBlankOption={false}
            />
          </div>
        </CardHeader>
        <CardBody className="p-0">
          {audit.isLoading ? (
            <p className="px-5 py-6 text-sm text-zinc-500">Loading audit history…</p>
          ) : null}
          {audit.error ? (
            <p className="px-5 py-6 text-sm text-red-600">{String(audit.error)}</p>
          ) : null}
          {!audit.isLoading && !audit.error && (audit.data?.length ?? 0) === 0 ? (
            <p className="px-5 py-6 text-sm text-zinc-500">
              No entries match this filter.
            </p>
          ) : null}
          {audit.data?.length ? (
            <div className="overflow-x-auto">
              <table className="w-full min-w-[900px] text-left text-sm">
                <thead className="border-b border-zinc-100 bg-zinc-50/90 text-xs font-semibold uppercase tracking-wide text-zinc-500">
                  <tr>
                    <th className="px-5 py-3.5">When</th>
                    <th className="px-5 py-3.5">Method</th>
                    <th className="px-5 py-3.5">Actor</th>
                    <th className="px-5 py-3.5">Resource</th>
                    <th className="px-5 py-3.5">Path</th>
                    <th className="px-5 py-3.5">Summary</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-zinc-100">
                  {audit.data.map((entry) => (
                    <tr key={entry.id} className="align-top">
                      <td className="px-5 py-4 text-zinc-600">
                        {new Date(entry.created_at).toLocaleString()}
                      </td>
                      <td className="px-5 py-4">
                        <Badge tone={methodTone(entry.http_method)}>
                          {entry.http_method ?? entry.action}
                        </Badge>
                      </td>
                      <td className="px-5 py-4">
                        <p className="font-medium text-zinc-900">
                          {entry.actor_role ?? "system"}
                        </p>
                        <p className="mt-0.5 font-mono text-[0.65rem] text-zinc-400">
                          {entry.actor_id ?? "n/a"}
                        </p>
                      </td>
                      <td className="px-5 py-4">
                        <p className="font-medium text-zinc-900">
                          {entry.resource_type}
                        </p>
                        <p className="mt-0.5 font-mono text-[0.65rem] text-zinc-400">
                          {entry.resource_id ?? "n/a"}
                        </p>
                      </td>
                      <td className="px-5 py-4 font-mono text-[0.72rem] text-zinc-500">
                        {entry.http_path ?? "—"}
                      </td>
                      <td className="px-5 py-4 text-zinc-600">
                        {entry.summary ?? "Captured by middleware"}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          ) : null}
        </CardBody>
      </Card>
    </div>
  );
}
