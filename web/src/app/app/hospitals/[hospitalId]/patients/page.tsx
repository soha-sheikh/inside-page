"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useParams } from "next/navigation";
import { useState } from "react";
import { gatewayJson } from "@/lib/client-fetch";
import type { Patient } from "@/types/api";
import { useDebouncedValue } from "@/hooks/use-debounced-value";
import { PageHeader } from "@/components/app/page-header";
import { Card, CardBody, CardHeader } from "@/components/ui/card";
import { SearchField } from "@/components/ui/search-field";

export default function PatientsPage() {
  const { hospitalId } = useParams<{ hospitalId: string }>();
  const [search, setSearch] = useState("");
  const debounced = useDebouncedValue(search, 300);

  const q = useQuery({
    queryKey: ["patients", hospitalId, debounced],
    queryFn: () => {
      const enc =
        debounced.trim().length > 0
          ? `&q=${encodeURIComponent(debounced.trim())}`
          : "";
      return gatewayJson<Patient[]>(
        `v1/hospitals/${hospitalId}/patients?limit=150${enc}`,
      );
    },
  });

  return (
    <div className="space-y-8">
      <PageHeader
        eyebrow="Patient access"
        title="Master patient index"
        description="Search by name, medical record number, or telephone. Records are scoped to this facility and tenant policy."
        actions={
          <Link
            href={`/app/hospitals/${hospitalId}/patients/new`}
            className="inline-flex items-center justify-center rounded-xl bg-[var(--accent)] px-4 py-2.5 text-sm font-medium text-white shadow-sm transition hover:bg-[var(--accent-hover)]"
          >
            Register walk-in
          </Link>
        }
      />
      <p className="-mt-4 text-sm">
        <Link
          href={`/app/hospitals/${hospitalId}`}
          className="link-accent"
        >
          ← Back to facility
        </Link>
      </p>

      <Card>
        <CardHeader className="flex flex-col gap-4 border-b border-zinc-100 pb-4 sm:flex-row sm:items-end sm:justify-between">
          <div>
            <h2 className="text-sm font-semibold text-zinc-900">
              Active registrations
            </h2>
            <p className="mt-1 text-xs text-zinc-500">
              {q.data?.length ?? 0} record{q.data?.length === 1 ? "" : "s"}
              {debounced.trim() ? " · search applied" : ""}
            </p>
          </div>
          <div className="w-full sm:max-w-sm">
            <SearchField
              placeholder="Name, MRN, or phone…"
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              aria-label="Search patients"
            />
          </div>
        </CardHeader>
        <CardBody className="p-0">
          {q.isLoading && (
            <p className="px-5 py-6 text-sm text-zinc-500">Retrieving index…</p>
          )}
          {q.error && (
            <p className="px-5 py-6 text-sm text-red-600">{String(q.error)}</p>
          )}
          {!q.isLoading && !q.error && q.data?.length === 0 ? (
            <p className="px-5 py-10 text-center text-sm text-zinc-500">
              No patients match this search. Adjust terms or register a new
              walk-in.
            </p>
          ) : null}
          <div className="overflow-x-auto">
            <table className="w-full min-w-[640px] text-left text-sm">
              <thead className="border-b border-zinc-100 bg-zinc-50/90 text-xs font-semibold uppercase tracking-wide text-zinc-500">
                <tr>
                  <th className="px-5 py-3.5">Name</th>
                  <th className="px-5 py-3.5">MRN</th>
                  <th className="px-5 py-3.5">Phone</th>
                  <th className="px-5 py-3.5">City</th>
                  <th className="px-5 py-3.5" />
                </tr>
              </thead>
              <tbody className="divide-y divide-zinc-100">
                {q.data?.map((p) => (
                  <tr
                    key={p.id}
                    className="transition hover:bg-zinc-50/80"
                  >
                    <td className="px-5 py-3.5 font-medium text-zinc-900">
                      {p.display_name}
                    </td>
                    <td className="px-5 py-3.5 font-mono text-xs text-zinc-500">
                      {p.external_registration_no ?? "—"}
                    </td>
                    <td className="px-5 py-3.5 text-zinc-600">{p.phone_norm ?? "—"}</td>
                    <td className="px-5 py-3.5 text-zinc-600">{p.city_name ?? "—"}</td>
                    <td className="px-5 py-3.5 text-right">
                      <Link
                        href={`/app/hospitals/${hospitalId}/patients/${p.id}`}
                        className="link-accent text-sm"
                      >
                        Open record
                      </Link>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </CardBody>
      </Card>
    </div>
  );
}
