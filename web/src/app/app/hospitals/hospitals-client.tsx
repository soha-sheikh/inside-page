"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { useMemo, useState } from "react";
import { gatewayJson } from "@/lib/client-fetch";
import { useWorkspace } from "@/context/workspace-context";
import type { Hospital } from "@/types/api";
import { PageHeader } from "@/components/app/page-header";
import { Card, CardBody, CardHeader } from "@/components/ui/card";
import { SearchField } from "@/components/ui/search-field";

export function HospitalsClient() {
  const ws = useWorkspace();
  const sp = useSearchParams();
  const chainId = ws.chainId ?? sp.get("chain");
  const [filter, setFilter] = useState("");

  const hospitals = useQuery({
    queryKey: ["hospitals", chainId],
    enabled: !!chainId,
    queryFn: () => gatewayJson<Hospital[]>(`v1/chains/${chainId}/hospitals`),
  });

  const filtered = useMemo(() => {
    const rows = hospitals.data ?? [];
    const q = filter.trim().toLowerCase();
    if (!q) return rows;
    return rows.filter(
      (h) =>
        h.name.toLowerCase().includes(q) ||
        (h.code && h.code.toLowerCase().includes(q)),
    );
  }, [hospitals.data, filter]);

  return (
    <div className="space-y-10">
      <PageHeader
        eyebrow="Network operations"
        title="Systems & facilities"
        description="Every site inherits tenant policy, charge master, and access controls. Open a facility to reach the patient master index and revenue artefacts for that location."
      />

      {!chainId ? (
        <p className="rounded-lg border border-zinc-200/80 bg-zinc-50/80 px-4 py-3 text-sm text-zinc-600">
          Select a health system in the workspace bar to load its facility
          portfolio.
        </p>
      ) : null}

      {chainId ? (
        <Card>
          <CardHeader className="flex flex-col gap-4 border-b border-zinc-100 pb-4 sm:flex-row sm:items-end sm:justify-between">
            <div>
              <h2 className="text-sm font-semibold text-zinc-900">
                Facility portfolio
              </h2>
              <p className="mt-1 text-xs text-zinc-500">
                {filtered.length} site{filtered.length === 1 ? "" : "s"}
                {filter.trim() ? " · filtered" : ""}
              </p>
            </div>
            <div className="w-full sm:max-w-xs">
              <SearchField
                placeholder="Filter by name or site code…"
                value={filter}
                onChange={(e) => setFilter(e.target.value)}
                aria-label="Filter facilities"
              />
            </div>
          </CardHeader>
          <CardBody className="pt-2">
            {hospitals.isLoading && (
              <p className="text-sm text-zinc-500">Synchronising directory…</p>
            )}
            {hospitals.error && (
              <p className="text-sm text-red-600">{String(hospitals.error)}</p>
            )}
            {!hospitals.isLoading &&
            !hospitals.error &&
            filtered.length === 0 ? (
              <p className="py-8 text-center text-sm text-zinc-500">
                No facilities match this filter.
              </p>
            ) : null}
            <ul className="divide-y divide-zinc-100">
              {filtered.map((h) => (
                <li
                  key={h.id}
                  className="flex flex-wrap items-center justify-between gap-3 py-4 transition hover:bg-zinc-50/60"
                >
                  <div>
                    <p className="font-medium text-zinc-900">
                      {h.name}
                    </p>
                    <p className="mt-0.5 text-xs text-zinc-500">
                      Site code <span className="font-mono">{h.code}</span>
                    </p>
                  </div>
                  <Link
                    href={`/app/hospitals/${h.id}`}
                    className="link-accent text-sm"
                  >
                    Enter facility →
                  </Link>
                </li>
              ))}
            </ul>
          </CardBody>
        </Card>
      ) : null}
    </div>
  );
}
