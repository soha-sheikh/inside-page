"use client";

import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Suspense, useEffect, useMemo, useState } from "react";
import { PatientSearchField } from "@/components/app/patient-search-field";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { gatewayJson, gatewayMutate } from "@/lib/client-fetch";
import { formatMinorUnits } from "@/lib/format-currency";
import type {
  BillDocument,
  Patient,
  PatientBillHeader,
  ServiceCatalogItem,
} from "@/types/api";
import { useWorkspace } from "@/context/workspace-context";
import { Card, CardBody, CardHeader } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { SelectField } from "@/components/ui/select-field";
import { Badge } from "@/components/ui/badge";

type DraftLine = {
  key: string;
  service_catalog_id: string;
  quantity: string;
};

function newLineKey() {
  return `l-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`;
}

function billTone(status: string) {
  switch (status) {
    case "paid":
      return "emerald";
    case "issued":
      return "amber";
    case "draft":
      return "neutral";
    default:
      return "neutral";
  }
}

export default function BillingPage() {
  return (
    <Suspense fallback={<p className="text-sm text-zinc-500">Loading…</p>}>
      <BillingPageInner />
    </Suspense>
  );
}

function BillingPageInner() {
  const sp = useSearchParams();
  const ws = useWorkspace();
  const hid = ws.hospitalId;
  const qc = useQueryClient();
  const [selectedPatient, setSelectedPatient] = useState<Patient | null>(null);
  const [lines, setLines] = useState<DraftLine[]>([]);
  const [catalogPick, setCatalogPick] = useState("");
  const [billId, setBillId] = useState("");
  const [payAmount, setPayAmount] = useState("");
  const [payNote, setPayNote] = useState("Card / transfer");
  const [msg, setMsg] = useState<string | null>(null);
  const [busy, setBusy] = useState<string | null>(null);

  useEffect(() => {
    const b = sp.get("bill");
    if (b) setBillId(b);
  }, [sp]);

  useEffect(() => {
    setSelectedPatient(null);
  }, [hid]);

  const patientId = selectedPatient?.id ?? "";

  const catalog = useQuery({
    queryKey: ["service-catalog", hid],
    enabled: !!hid,
    queryFn: () =>
      gatewayJson<ServiceCatalogItem[]>(
        `v1/hospitals/${hid}/service-catalog`,
      ),
  });

  const pastBills = useQuery({
    queryKey: ["patient-bills", hid, patientId],
    enabled: !!hid && !!patientId,
    queryFn: () =>
      gatewayJson<PatientBillHeader[]>(
        `v1/hospitals/${hid}/patients/${patientId}/bills`,
      ),
  });

  const billDoc = useQuery({
    queryKey: ["bill", hid, billId],
    enabled: !!hid && !!billId,
    queryFn: () =>
      gatewayJson<BillDocument>(`v1/hospitals/${hid}/bills/${billId}`),
  });

  const catalogOptions = useMemo(
    () =>
      catalog.data?.map((c) => ({
        value: c.id,
        label: `${c.code} — ${c.name} (${formatMinorUnits(c.unit_price_cents)})`,
      })) ?? [],
    [catalog.data],
  );

  function addCatalogLine() {
    if (!catalogPick) return;
    setLines((prev) => [
      ...prev,
      {
        key: newLineKey(),
        service_catalog_id: catalogPick,
        quantity: "1",
      },
    ]);
    setCatalogPick("");
  }

  function removeLine(key: string) {
    setLines((prev) => prev.filter((l) => l.key !== key));
  }

  async function createDraft() {
    if (!hid || !patientId || lines.length === 0) return;
    setBusy("create");
    setMsg(null);
    try {
      const payload = {
        lines: lines.map((l) => ({
          service_catalog_id: l.service_catalog_id,
          description: "",
          quantity: Number(l.quantity) > 0 ? Number(l.quantity) : 1,
          unit_price_cents: 0,
        })),
      };
      const b = await gatewayJson<PatientBillHeader>(
        `v1/hospitals/${hid}/patients/${patientId}/bills`,
        {
          method: "POST",
          body: JSON.stringify(payload),
        },
      );
      setBillId(b.id);
      setMsg("Draft invoice prepared from catalog lines.");
      await qc.invalidateQueries({ queryKey: ["bill", hid, b.id] });
      await qc.invalidateQueries({ queryKey: ["patient-bills", hid, patientId] });
    } catch (e: unknown) {
      setMsg(e instanceof Error ? e.message : "Unable to create invoice");
    } finally {
      setBusy(null);
    }
  }

  async function issue() {
    if (!hid || !billId) return;
    setBusy("issue");
    setMsg(null);
    try {
      await gatewayMutate(`v1/hospitals/${hid}/bills/${billId}/issue`, {
        method: "POST",
        body: "{}",
      });
      setMsg("Invoice issued.");
      await qc.invalidateQueries({ queryKey: ["bill", hid, billId] });
      if (patientId) {
        await qc.invalidateQueries({
          queryKey: ["patient-bills", hid, patientId],
        });
      }
    } catch (e: unknown) {
      setMsg(e instanceof Error ? e.message : "Issue failed");
    } finally {
      setBusy(null);
    }
  }

  async function pay() {
    if (!hid || !billId) return;
    const major = Number(payAmount);
    if (!Number.isFinite(major) || major <= 0) {
      setMsg("Enter a valid payment amount.");
      return;
    }
    const amt = Math.round(major * 100);
    setBusy("pay");
    setMsg(null);
    try {
      await gatewayMutate(`v1/hospitals/${hid}/bills/${billId}/payments`, {
        method: "POST",
        body: JSON.stringify({ amount_cents: amt, note: payNote || undefined }),
      });
      setMsg("Payment recorded.");
      setPayAmount("");
      await qc.invalidateQueries({ queryKey: ["bill", hid, billId] });
      if (patientId) {
        await qc.invalidateQueries({
          queryKey: ["patient-bills", hid, patientId],
        });
      }
    } catch (e: unknown) {
      setMsg(e instanceof Error ? e.message : "Payment failed");
    } finally {
      setBusy(null);
    }
  }

  if (!hid) {
    return (
      <p className="text-sm text-zinc-500">
        Choose a facility in the workspace bar to work with revenue.
      </p>
    );
  }

  return (
    <div className="space-y-8">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight text-zinc-900">
          Revenue
        </h1>
        <p className="mt-1 text-sm text-zinc-500">
          Build drafts from the hospital charge master, issue invoices, and
          review ledger history per patient.
        </p>
      </div>

      {msg ? (
        <p className="rounded-lg border border-zinc-200 bg-zinc-50 px-4 py-2 text-sm text-zinc-700">
          {msg}
        </p>
      ) : null}

      <Card>
        <CardHeader>
          <h2 className="text-sm font-semibold">New draft invoice</h2>
        </CardHeader>
        <CardBody className="space-y-4">
          <PatientSearchField
            hospitalId={hid}
            selected={selectedPatient}
            onSelect={setSelectedPatient}
            label="Patient"
          />
          {patientId ? (
            <div>
              <p className="mb-2 text-xs font-medium text-zinc-600">
                Past invoices
              </p>
              {pastBills.isLoading ? (
                <p className="text-sm text-zinc-500">Loading history…</p>
              ) : (
                <ul className="max-h-40 space-y-1 overflow-y-auto text-sm">
                  {pastBills.data?.map((b) => (
                    <li key={b.id}>
                      <button
                        type="button"
                        className="text-left font-mono text-xs link-accent"
                        onClick={() => setBillId(b.id)}
                      >
                        {b.bill_no} · {b.status} ·{" "}
                        {formatMinorUnits(b.total_cents)}{" "}
                        <span className="text-zinc-500">
                          {b.issued_at
                            ? new Date(b.issued_at).toLocaleDateString()
                            : "draft"}
                        </span>
                      </button>
                    </li>
                  ))}
                </ul>
              )}
              <Link
                href={`/app/hospitals/${hid}/patients/${patientId}`}
                className="mt-2 inline-block text-xs text-zinc-500 hover:underline"
              >
                Open patient record
              </Link>
            </div>
          ) : null}

          <div className="rounded-lg border border-zinc-100 p-3">
            <p className="mb-2 text-xs font-medium text-zinc-600">
              Charge master (prefilled prices)
            </p>
            <div className="flex flex-col gap-2 sm:flex-row sm:items-end">
              <div className="min-w-0 flex-1">
                <SelectField
                  label="Add service"
                  options={catalogOptions}
                  value={catalogPick}
                  onChange={(e) => setCatalogPick(e.target.value)}
                  placeholder="Pick a catalog code…"
                />
              </div>
              <Button type="button" variant="secondary" onClick={addCatalogLine}>
                Add line
              </Button>
            </div>
            {lines.length === 0 ? (
              <p className="mt-2 text-sm text-zinc-500">
                Add one or more catalog lines. Unit price and description are
                taken from the catalog when the draft is created.
              </p>
            ) : (
              <ul className="mt-3 space-y-2">
                {lines.map((l) => {
                  const item = catalog.data?.find((c) => c.id === l.service_catalog_id);
                  return (
                    <li
                      key={l.key}
                      className="flex flex-wrap items-center gap-2 text-sm"
                    >
                      <span className="min-w-0 flex-1 font-medium">
                        {item?.code ?? l.service_catalog_id.slice(0, 8)}
                        {item ? (
                          <span className="ml-2 font-normal text-zinc-500">
                            {item.name} · {formatMinorUnits(item.unit_price_cents)}
                          </span>
                        ) : null}
                      </span>
                      <label className="flex items-center gap-1 text-xs text-zinc-500">
                        Qty
                        <Input
                          className="h-8 w-16 font-mono text-xs"
                          value={l.quantity}
                          onChange={(e) =>
                            setLines((prev) =>
                              prev.map((x) =>
                                x.key === l.key
                                  ? { ...x, quantity: e.target.value }
                                  : x,
                              ),
                            )
                          }
                        />
                      </label>
                      <Button
                        type="button"
                        variant="secondary"
                        className="h-8 px-2 text-xs"
                        onClick={() => removeLine(l.key)}
                      >
                        Remove
                      </Button>
                    </li>
                  );
                })}
              </ul>
            )}
          </div>

          <Button
            type="button"
            onClick={() => void createDraft()}
            disabled={!patientId || lines.length === 0 || busy === "create"}
          >
            {busy === "create" ? "Preparing…" : "Prepare draft"}
          </Button>
        </CardBody>
      </Card>

      <Card>
        <CardHeader>
          <h2 className="text-sm font-semibold">Invoice reference</h2>
        </CardHeader>
        <CardBody className="space-y-4">
          <div>
            <label className="mb-1.5 block text-xs font-medium text-zinc-600">
              Invoice id
            </label>
            <Input
              value={billId}
              onChange={(e) => setBillId(e.target.value)}
              placeholder="Populated after draft, or paste an existing id"
              className="font-mono text-xs"
            />
          </div>
          {billDoc.data ? (
            <div className="space-y-5">
              <div className="flex flex-wrap items-start justify-between gap-3 rounded-xl border border-zinc-100 bg-zinc-50/70 p-4">
                <div>
                  <p className="text-xs font-semibold uppercase tracking-[0.16em] text-zinc-500">
                    Invoice
                  </p>
                  <h3 className="mt-1 text-lg font-semibold text-zinc-900">
                    {billDoc.data.bill.bill_no}
                  </h3>
                  <p className="mt-1 text-sm text-zinc-500">
                    {billDoc.data.chain_name} · {billDoc.data.hospital_name}
                  </p>
                  <p className="mt-1 text-sm text-zinc-700">
                    Patient:{" "}
                    <span className="font-medium">
                      {billDoc.data.patient_display_name}
                    </span>
                  </p>
                </div>
                <div className="space-y-2 text-right">
                  <Badge tone={billTone(billDoc.data.bill.status)}>
                    {billDoc.data.bill.status}
                  </Badge>
                  <p className="text-sm text-zinc-500">
                    Created {new Date(billDoc.data.bill.created_at).toLocaleString()}
                  </p>
                  <p className="text-sm font-medium text-zinc-900">
                    Balance {formatMinorUnits(billDoc.data.balance_due_cents)}
                  </p>
                </div>
              </div>

              <dl className="grid gap-3 text-sm sm:grid-cols-2 xl:grid-cols-4">
                <div>
                  <dt className="text-zinc-500">Subtotal</dt>
                  <dd className="mt-1 font-medium">
                    {formatMinorUnits(billDoc.data.bill.subtotal_cents ?? 0)}
                  </dd>
                </div>
                <div>
                  <dt className="text-zinc-500">Tax</dt>
                  <dd className="mt-1 font-medium">
                    {formatMinorUnits(billDoc.data.bill.tax_cents ?? 0)}
                  </dd>
                </div>
                <div>
                  <dt className="text-zinc-500">Paid</dt>
                  <dd className="mt-1 font-medium">
                    {formatMinorUnits(billDoc.data.amount_paid_cents)}
                  </dd>
                </div>
                <div>
                  <dt className="text-zinc-500">Total</dt>
                  <dd className="mt-1 font-medium">
                    {formatMinorUnits(billDoc.data.bill.total_cents)}
                  </dd>
                </div>
              </dl>

              <div>
                <p className="mb-2 text-xs font-medium uppercase tracking-wide text-zinc-500">
                  Charge lines
                </p>
                <div className="overflow-x-auto rounded-lg border border-zinc-100">
                  <table className="w-full min-w-[560px] text-left text-sm">
                    <thead className="border-b border-zinc-100 bg-zinc-50/90 text-xs font-semibold uppercase tracking-wide text-zinc-500">
                      <tr>
                        <th className="px-4 py-3">Line</th>
                        <th className="px-4 py-3">Description</th>
                        <th className="px-4 py-3">Qty</th>
                        <th className="px-4 py-3">Unit price</th>
                        <th className="px-4 py-3">Line total</th>
                      </tr>
                    </thead>
                    <tbody className="divide-y divide-zinc-100">
                      {billDoc.data.lines.map((line) => (
                        <tr key={line.id}>
                          <td className="px-4 py-3">{line.line_no}</td>
                          <td className="px-4 py-3 font-medium text-zinc-900">
                            {line.description}
                          </td>
                          <td className="px-4 py-3">{line.quantity}</td>
                          <td className="px-4 py-3">
                            {formatMinorUnits(line.unit_price_cents)}
                          </td>
                          <td className="px-4 py-3">
                            {formatMinorUnits(line.line_total_cents)}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </div>

              <div>
                <p className="mb-2 text-xs font-medium uppercase tracking-wide text-zinc-500">
                  Payment ledger
                </p>
                {billDoc.data.payments.length ? (
                  <div className="overflow-x-auto rounded-lg border border-zinc-100">
                    <table className="w-full min-w-[420px] text-left text-sm">
                      <thead className="border-b border-zinc-100 bg-zinc-50/90 text-xs font-semibold uppercase tracking-wide text-zinc-500">
                        <tr>
                          <th className="px-4 py-3">When</th>
                          <th className="px-4 py-3">Method</th>
                          <th className="px-4 py-3">Amount</th>
                          <th className="px-4 py-3">Reference</th>
                        </tr>
                      </thead>
                      <tbody className="divide-y divide-zinc-100">
                        {billDoc.data.payments.map((payment) => (
                          <tr key={payment.id}>
                            <td className="px-4 py-3">
                              {new Date(payment.created_at).toLocaleString()}
                            </td>
                            <td className="px-4 py-3 capitalize">
                              {payment.method}
                            </td>
                            <td className="px-4 py-3">
                              {formatMinorUnits(payment.amount_cents)}
                            </td>
                            <td className="px-4 py-3">
                              {payment.note ?? "—"}
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                ) : (
                  <p className="text-sm text-zinc-500">
                    No payments recorded yet.
                  </p>
                )}
              </div>
            </div>
          ) : billId ? (
            <p className="text-sm text-zinc-500">Loading invoice…</p>
          ) : null}
          <div className="flex flex-wrap gap-2">
            <Button
              type="button"
              variant="secondary"
              disabled={!billId || busy === "issue"}
              onClick={() => void issue()}
            >
              {busy === "issue" ? "Issuing…" : "Issue invoice"}
            </Button>
            <Button
              type="button"
              variant="ghost"
              disabled={!billDoc.data}
              onClick={() => window.print()}
            >
              Print view
            </Button>
          </div>
          <div className="flex flex-col gap-3 border-t border-zinc-100 pt-4 sm:flex-row sm:items-end">
            <div className="min-w-0 flex-1">
              <label className="mb-1.5 block text-xs font-medium text-zinc-600">
                Payment amount
              </label>
              <Input
                value={payAmount}
                onChange={(e) => setPayAmount(e.target.value)}
                placeholder="e.g. 1250.00"
              />
            </div>
            <div className="min-w-0 flex-1">
              <label className="mb-1.5 block text-xs font-medium text-zinc-600">
                Reference
              </label>
              <Input value={payNote} onChange={(e) => setPayNote(e.target.value)} />
            </div>
            <Button
              type="button"
              variant="secondary"
              disabled={!billId || busy === "pay"}
              onClick={() => void pay()}
            >
              {busy === "pay" ? "Recording…" : "Record payment"}
            </Button>
          </div>
        </CardBody>
      </Card>
    </div>
  );
}
