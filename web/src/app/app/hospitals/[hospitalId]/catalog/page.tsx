"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { useParams } from "next/navigation";
import { useMemo, useState } from "react";
import { gatewayJson, gatewayMutate } from "@/lib/client-fetch";
import type { ServiceCatalogItem } from "@/types/api";
import { Card, CardBody, CardHeader } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

export default function ServiceCatalogPage() {
  const { hospitalId } = useParams<{ hospitalId: string }>();
  const qc = useQueryClient();
  const [code, setCode] = useState("");
  const [name, setName] = useState("");
  const [unitPriceCents, setUnitPriceCents] = useState("");
  const [msg, setMsg] = useState<string | null>(null);

  const q = useQuery({
    queryKey: ["catalog", hospitalId],
    queryFn: () =>
      gatewayJson<ServiceCatalogItem[]>(
        `v1/hospitals/${hospitalId}/service-catalog`,
      ),
  });

  const createItem = useMutation({
    mutationFn: async () => {
      const price = Number(unitPriceCents.trim());
      if (!Number.isFinite(price)) throw new Error("Invalid unit price.");
      await gatewayMutate(`v1/hospitals/${hospitalId}/service-catalog`, {
        method: "POST",
        body: JSON.stringify({
          code: code.trim(),
          name: name.trim(),
          unit_price_cents: Math.trunc(price),
        }),
      });
    },
    onSuccess: async () => {
      setMsg("Item added.");
      setCode("");
      setName("");
      setUnitPriceCents("");
      await qc.invalidateQueries({ queryKey: ["catalog", hospitalId] });
    },
    onError: (e: Error) => setMsg(e.message),
  });

  const hasForm =
    code.trim().length > 0 && name.trim().length > 0 && unitPriceCents.trim().length > 0;

  const summary = useMemo(() => {
    const total = q.data?.length ?? 0;
    const active = q.data?.filter((i) => i.active).length ?? 0;
    return { total, active };
  }, [q.data]);

  return (
    <div className="space-y-6">
      <div>
        <Link
          href={`/app/hospitals/${hospitalId}`}
          className="link-accent text-sm"
        >
          ← Hospital
        </Link>
        <h1 className="mt-2 text-xl font-semibold text-zinc-900">
          Service catalog
        </h1>
        <p className="mt-1 text-sm text-zinc-500">
          Charge master: services, ward pricing, formulary (medicines), and lab
          panels with demo ICD-10 / ICD-11 / SNOMED CT / LOINC tags and stock.
        </p>
        <p className="mt-2 text-xs text-zinc-500">
          {summary.total} items ({summary.active} active)
        </p>
      </div>

      {msg ? (
        <p className="surface-highlight text-xs">{msg}</p>
      ) : null}

      <Card>
        <CardHeader>
          <h2 className="text-sm font-semibold">Add item</h2>
          <p className="mt-1 text-xs text-zinc-500">
            Create a new catalog line (billing desk permission required).
          </p>
        </CardHeader>
        <CardBody className="grid gap-3 sm:grid-cols-3">
          <div>
            <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
              Code
            </p>
            <Input
              value={code}
              onChange={(e) => setCode(e.target.value)}
              placeholder="CBC"
            />
          </div>
          <div>
            <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
              Name
            </p>
            <Input
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="Complete Blood Count"
            />
          </div>
          <div>
            <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
              Unit price (minor)
            </p>
            <Input
              value={unitPriceCents}
              onChange={(e) => setUnitPriceCents(e.target.value)}
              inputMode="numeric"
              placeholder="15000"
            />
          </div>
          <div className="sm:col-span-3">
            <Button
              type="button"
              disabled={!hasForm || createItem.isPending}
              onClick={() => {
                setMsg(null);
                createItem.mutate();
              }}
            >
              {createItem.isPending ? "Saving…" : "Add item"}
            </Button>
          </div>
        </CardBody>
      </Card>

      <Card>
        <CardHeader>
          <h2 className="text-sm font-semibold">Items</h2>
        </CardHeader>
        <CardBody className="p-0">
          {q.isLoading && (
            <p className="px-5 py-4 text-sm text-zinc-500">Loading…</p>
          )}
          {q.error && (
            <p className="px-5 py-4 text-sm text-red-600">{String(q.error)}</p>
          )}
          <table className="w-full text-left text-sm">
            <thead className="border-b border-zinc-100 bg-zinc-50/80 text-xs uppercase text-zinc-500">
              <tr>
                <th className="px-5 py-3">Code</th>
                <th className="px-5 py-3">Kind</th>
                <th className="px-5 py-3">Name</th>
                <th className="px-5 py-3 text-right">Unit (minor)</th>
                <th className="px-5 py-3 text-right">Stock</th>
                <th className="px-5 py-3">Taxonomy</th>
                <th className="px-5 py-3">Active</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-zinc-100">
              {q.data?.map((row) => (
                <tr key={row.id}>
                  <td className="px-5 py-3 font-mono text-xs">{row.code}</td>
                  <td className="px-5 py-3 capitalize text-zinc-600">
                    {row.catalog_kind ?? "—"}
                  </td>
                  <td className="px-5 py-3">{row.name}</td>
                  <td className="px-5 py-3 text-right tabular-nums">
                    {row.unit_price_cents}
                  </td>
                  <td className="px-5 py-3 text-right tabular-nums text-zinc-600">
                    {row.stock_on_hand ?? "—"}
                  </td>
                  <td className="max-w-[14rem] px-5 py-3 font-mono text-[0.65rem] leading-snug text-zinc-500">
                    {[
                      row.loinc_code ? `LOINC ${row.loinc_code}` : null,
                      row.snomed_ct ? `SCT ${row.snomed_ct}` : null,
                      row.icd10_code ? `ICD-10 ${row.icd10_code}` : null,
                      row.icd11_code ? `ICD-11 ${row.icd11_code}` : null,
                    ]
                      .filter(Boolean)
                      .join(" · ") || "—"}
                  </td>
                  <td className="px-5 py-3 text-zinc-500">
                    {row.active ? "yes" : "no"}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </CardBody>
      </Card>
    </div>
  );
}
