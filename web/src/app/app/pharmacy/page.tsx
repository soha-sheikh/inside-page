"use client";

import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import Link from "next/link";
import { gatewayJson, gatewayMutate } from "@/lib/client-fetch";
import type { PharmacyOrder } from "@/types/api";
import { useWorkspace } from "@/context/workspace-context";
import { Card, CardBody, CardHeader } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { SelectField } from "@/components/ui/select-field";

export default function PharmacyPage() {
  const ws = useWorkspace();
  const hid = ws.hospitalId;
  const qc = useQueryClient();
  const [statusFilter, setStatusFilter] = useState("__all__");
  const [msg, setMsg] = useState<string | null>(null);

  const queue = useQuery({
    queryKey: ["pharmacy-queue", hid, statusFilter],
    enabled: !!hid,
    queryFn: () => {
      const base = `v1/hospitals/${hid}/pharmacy-orders?limit=150`;
      const url =
        statusFilter === "__all__"
          ? base
          : `${base}&status=${encodeURIComponent(statusFilter)}`;
      return gatewayJson<PharmacyOrder[]>(url);
    },
  });

  async function patchOrder(id: string, status: string) {
    if (!hid) return;
    setMsg(null);
    try {
      await gatewayMutate(`v1/hospitals/${hid}/pharmacy-orders/${id}`, {
        method: "PATCH",
        body: JSON.stringify({ status }),
      });
      setMsg(`Updated order ${id.slice(0, 8)}…`);
      await qc.invalidateQueries({ queryKey: ["pharmacy-queue", hid] });
    } catch (e: unknown) {
      setMsg(e instanceof Error ? e.message : "Update failed");
    }
  }

  if (!hid) {
    return (
      <p className="text-sm text-zinc-500">
        Choose a facility to open the dispensary queue.
      </p>
    );
  }

  return (
    <div className="space-y-8">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight text-zinc-900">
          Pharmacy
        </h1>
        <p className="mt-1 text-sm text-zinc-500">
          Inpatient and walk-in medication orders: verify, dispense, or cancel.
        </p>
      </div>

      {msg ? (
        <p className="rounded-lg border border-zinc-200 bg-zinc-50 px-4 py-2 text-sm text-zinc-700">
          {msg}
        </p>
      ) : null}

      <Card>
        <CardHeader>
          <h2 className="text-sm font-semibold">Queue</h2>
        </CardHeader>
        <CardBody className="space-y-4">
          <SelectField
            label="Status"
            options={[
              { value: "__all__", label: "All (recent)" },
              { value: "ordered", label: "Ordered" },
              { value: "verified", label: "Verified" },
              { value: "dispensed", label: "Dispensed" },
              { value: "cancelled", label: "Cancelled" },
            ]}
            value={statusFilter}
            onChange={(e) => setStatusFilter(e.target.value)}
          />
          {queue.isLoading ? (
            <p className="text-sm text-zinc-500">Loading…</p>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-left text-sm">
                <thead className="text-xs uppercase text-zinc-500">
                  <tr>
                    <th className="py-2">Drug</th>
                    <th className="py-2">Qty</th>
                    <th className="py-2">Status</th>
                    <th className="py-2">Patient</th>
                    <th className="py-2">Actions</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-zinc-100">
                  {queue.data?.map((o) => (
                    <tr key={o.id}>
                      <td className="py-2">
                        <span className="font-medium">{o.drug_name}</span>
                        {o.dose ? (
                          <span className="ml-2 text-zinc-500">{o.dose}</span>
                        ) : null}
                      </td>
                      <td className="py-2">
                        {o.quantity_ordered} {o.unit}
                      </td>
                      <td className="py-2 capitalize text-zinc-600">{o.status}</td>
                      <td className="py-2">
                        <Link
                          href={`/app/hospitals/${hid}/patients/${o.patient_id}`}
                          className="font-mono text-xs link-accent"
                        >
                          {o.patient_id.slice(0, 8)}…
                        </Link>
                      </td>
                      <td className="py-2">
                        <div className="flex flex-wrap gap-1">
                          {o.status === "ordered" ? (
                            <>
                              <Button
                                type="button"
                                variant="secondary"
                                className="h-8 px-2 text-xs"
                                onClick={() => void patchOrder(o.id, "verified")}
                              >
                                Verify
                              </Button>
                              <Button
                                type="button"
                                variant="secondary"
                                className="h-8 px-2 text-xs"
                                onClick={() => void patchOrder(o.id, "cancelled")}
                              >
                                Cancel
                              </Button>
                            </>
                          ) : null}
                          {o.status === "verified" ? (
                            <>
                              <Button
                                type="button"
                                className="h-8 px-2 text-xs"
                                onClick={() => void patchOrder(o.id, "dispensed")}
                              >
                                Dispense
                              </Button>
                              <Button
                                type="button"
                                variant="secondary"
                                className="h-8 px-2 text-xs"
                                onClick={() => void patchOrder(o.id, "cancelled")}
                              >
                                Cancel
                              </Button>
                            </>
                          ) : null}
                        </div>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </CardBody>
      </Card>
    </div>
  );
}
