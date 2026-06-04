"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useParams } from "next/navigation";
import { gatewayJson } from "@/lib/client-fetch";
import { useWorkspace } from "@/context/workspace-context";
import { formatMinorUnits } from "@/lib/format-currency";
import type { DischargeSummary } from "@/types/api";
import { PageHeader } from "@/components/app/page-header";
import { Card, CardBody, CardHeader } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";

function orderTone(status: string) {
  switch (status) {
    case "completed":
    case "dispensed":
    case "paid":
      return "emerald";
    case "processing":
    case "issued":
      return "sky";
    case "pending":
    case "queued":
      return "amber";
    case "failed":
    case "cancelled":
      return "rose";
    default:
      return "neutral";
  }
}

function formatTimestamp(value?: string | null) {
  if (!value) return "—";
  return new Date(value).toLocaleString();
}

export default function DischargeSummaryPage() {
  const { hospitalId, encounterId } = useParams<{
    hospitalId: string;
    encounterId: string;
  }>();
  const ws = useWorkspace();

  const summary = useQuery({
    queryKey: ["discharge-summary-page", hospitalId, encounterId],
    queryFn: () =>
      gatewayJson<DischargeSummary>(
        `v1/hospitals/${hospitalId}/encounters/${encounterId}/discharge-summary`,
      ),
  });

  if (summary.isLoading) {
    return <p className="text-sm text-zinc-500">Loading discharge document…</p>;
  }

  if (summary.error || !summary.data) {
    return (
      <p className="text-sm text-red-600">
        {summary.error ? String(summary.error) : "Unable to load discharge summary."}
      </p>
    );
  }

  const data = summary.data;
  const latestVitals = data.vitals.slice(0, 5);
  const pendingLabs = data.lab_orders.filter((lab) => lab.status !== "completed");
  const activeMeds = data.pharmacy_orders.filter(
    (order) => order.status !== "dispensed" && order.status !== "cancelled",
  );
  const openBills = data.bills.filter((bill) => bill.status !== "paid");
  const openBillTotal = openBills.reduce((sum, bill) => sum + bill.total_cents, 0);
  const isFinal = !!data.encounter.discharged_at;

  return (
    <div className="space-y-8">
      <PageHeader
        eyebrow={isFinal ? "Discharge document" : "Discharge preview"}
        title={`${data.patient.display_name} discharge summary`}
        description={
          isFinal
            ? `Final discharge packet for ${ws.hospitalName ?? "the selected facility"}, including encounter movement, clinical worklists, vitals, and linked revenue records.`
            : "This encounter is still open. Review the document before closing the episode, then return here for the final printable version."
        }
        actions={
          <>
            <Button type="button" variant="secondary" onClick={() => window.print()}>
              Print
            </Button>
            <Link
              href={`/app/hospitals/${hospitalId}/patients/${data.patient.id}`}
              className="inline-flex items-center justify-center rounded-lg border border-zinc-200 bg-white px-4 py-2.5 text-sm font-medium text-zinc-800 shadow-sm transition hover:bg-zinc-50"
            >
              Patient record
            </Link>
            <Link
              href="/app/clinical"
              className="inline-flex items-center justify-center rounded-lg px-4 py-2.5 text-sm font-medium text-zinc-700 transition hover:bg-zinc-100"
            >
              Clinical workspace
            </Link>
          </>
        }
      />

      <div className="flex flex-wrap gap-2">
        <Badge tone={isFinal ? "emerald" : "amber"}>
          {isFinal ? "finalized" : "preview"}
        </Badge>
        <Badge tone="neutral">{data.encounter.admission_type}</Badge>
        {data.encounter.current_care_unit_code ? (
          <Badge tone="sky">
            {data.encounter.current_care_unit_code}
            {data.encounter.current_bed_number
              ? ` · Bed ${data.encounter.current_bed_number}`
              : ""}
          </Badge>
        ) : null}
      </div>

      <div className="grid gap-6 xl:grid-cols-[1.15fr_0.85fr]">
        <Card>
          <CardHeader>
            <h2 className="text-sm font-semibold">Encounter disposition</h2>
          </CardHeader>
          <CardBody className="space-y-4 text-sm">
            <div className="grid gap-4 sm:grid-cols-2">
              <div>
                <p className="text-xs font-medium uppercase tracking-wide text-zinc-500">
                  Patient
                </p>
                <p className="mt-1 font-medium text-zinc-900">
                  {data.patient.display_name}
                </p>
                <p className="mt-1 text-zinc-500">
                  {[
                    data.patient.external_registration_no
                      ? `MRN ${data.patient.external_registration_no}`
                      : null,
                    data.patient.phone_norm ? `Phone ${data.patient.phone_norm}` : null,
                    data.patient.gender ?? null,
                  ]
                    .filter(Boolean)
                    .join(" · ") || "No demographic extras recorded"}
                </p>
              </div>
              <div>
                <p className="text-xs font-medium uppercase tracking-wide text-zinc-500">
                  Admission window
                </p>
                <p className="mt-1 text-zinc-900">
                  Admitted {formatTimestamp(data.encounter.admitted_at)}
                </p>
                <p className="mt-1 text-zinc-500">
                  {isFinal
                    ? `Discharged ${formatTimestamp(data.encounter.discharged_at)}`
                    : "Encounter still active"}
                </p>
              </div>
            </div>

            <div className="rounded-xl border border-zinc-100 bg-zinc-50/80 p-4">
              <p className="text-xs font-medium uppercase tracking-wide text-zinc-500">
                Clinical closing note
              </p>
              <p className="mt-2 whitespace-pre-wrap text-zinc-700">
                {data.encounter.clinical_notes?.trim() ||
                  "No final disposition note was captured on the encounter."}
              </p>
            </div>

            <div>
              <p className="text-xs font-medium uppercase tracking-wide text-zinc-500">
                Transfer timeline
              </p>
              {data.location_events.length ? (
                <ol className="mt-3 space-y-2">
                  {data.location_events.map((event) => (
                    <li
                      key={event.id}
                      className="rounded-lg border border-zinc-100 px-3 py-3"
                    >
                      <p className="font-medium text-zinc-900">
                        {event.from_care_unit_code ?? "Admission"}
                        {" -> "}
                        {event.to_care_unit_code}
                      </p>
                      <p className="mt-1 text-xs text-zinc-500">
                        {formatTimestamp(event.occurred_at)}
                        {event.note ? ` · ${event.note}` : ""}
                      </p>
                    </li>
                  ))}
                </ol>
              ) : (
                <p className="mt-2 text-zinc-500">
                  No transfer events were recorded for this encounter.
                </p>
              )}
            </div>
          </CardBody>
        </Card>

        <Card>
          <CardHeader>
            <h2 className="text-sm font-semibold">Release checklist</h2>
          </CardHeader>
          <CardBody className="space-y-4 text-sm">
            <div className="rounded-xl border border-zinc-100 bg-zinc-50/80 p-4">
              <p className="text-xs font-medium uppercase tracking-wide text-zinc-500">
                Current summary
              </p>
              <ul className="mt-3 space-y-2 text-zinc-700">
                <li>{data.vitals.length} vital snapshot(s) captured</li>
                <li>{data.lab_orders.length} lab order(s) linked</li>
                <li>{data.pharmacy_orders.length} medication order(s) linked</li>
                <li>{data.bills.length} bill(s) linked</li>
              </ul>
            </div>

            {pendingLabs.length || activeMeds.length || openBills.length ? (
              <div className="rounded-xl border border-amber-200/80 bg-amber-50/90 p-4 text-amber-950">
                <p className="font-medium">Outstanding attention items</p>
                <ul className="mt-2 space-y-1">
                  {pendingLabs.length ? (
                    <li>{pendingLabs.length} lab order(s) still unresolved.</li>
                  ) : null}
                  {activeMeds.length ? (
                    <li>
                      {activeMeds.length} medication order(s) still active.
                    </li>
                  ) : null}
                  {openBills.length ? (
                    <li>
                      {openBills.length} bill(s) still open for{" "}
                      {formatMinorUnits(openBillTotal)}.
                    </li>
                  ) : null}
                </ul>
              </div>
            ) : (
              <div className="rounded-xl border border-[var(--accent)]/20 bg-[var(--accent-soft)] p-4 text-[var(--ink)]">
                <p className="font-medium">No unresolved items flagged</p>
                <p className="mt-2">
                  Labs, medication queue, and linked bills do not show open exceptions
                  in the current dataset.
                </p>
              </div>
            )}

            {latestVitals.length ? (
              <div>
                <p className="text-xs font-medium uppercase tracking-wide text-zinc-500">
                  Latest vitals
                </p>
                <ul className="mt-3 space-y-2">
                  {latestVitals.map((vital) => (
                    <li
                      key={vital.id}
                      className="rounded-lg border border-zinc-100 px-3 py-3"
                    >
                      <p className="text-xs text-zinc-500">
                        {formatTimestamp(vital.recorded_at)}
                      </p>
                      <p className="mt-1 text-zinc-900">
                        {[
                          vital.temperature_c != null
                            ? `${vital.temperature_c} C`
                            : null,
                          vital.pulse_bpm != null ? `Pulse ${vital.pulse_bpm}` : null,
                          vital.bp_systolic != null && vital.bp_diastolic != null
                            ? `BP ${vital.bp_systolic}/${vital.bp_diastolic}`
                            : null,
                          vital.spo2_percent != null
                            ? `SpO2 ${vital.spo2_percent}%`
                            : null,
                          vital.respiratory_rate != null
                            ? `RR ${vital.respiratory_rate}`
                            : null,
                        ]
                          .filter(Boolean)
                          .join(" · ")}
                      </p>
                      {vital.notes ? (
                        <p className="mt-1 text-xs text-zinc-500">{vital.notes}</p>
                      ) : null}
                    </li>
                  ))}
                </ul>
              </div>
            ) : null}
          </CardBody>
        </Card>
      </div>

      <div className="grid gap-6 lg:grid-cols-3">
        <Card>
          <CardHeader>
            <h2 className="text-sm font-semibold">Laboratory</h2>
          </CardHeader>
          <CardBody className="space-y-2 text-sm">
            {data.lab_orders.length ? (
              data.lab_orders.map((lab) => (
                <div
                  key={lab.id}
                  className="rounded-lg border border-zinc-100 px-3 py-3"
                >
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <p className="font-medium text-zinc-900">
                      {lab.test_name}
                    </p>
                    <Badge tone={orderTone(lab.status)}>{lab.status}</Badge>
                  </div>
                  {lab.result_text ? (
                    <p className="mt-2 text-zinc-700">
                      {lab.result_text}
                    </p>
                  ) : null}
                </div>
              ))
            ) : (
              <p className="text-zinc-500">No lab orders linked to this stay.</p>
            )}
          </CardBody>
        </Card>

        <Card>
          <CardHeader>
            <h2 className="text-sm font-semibold">Medication</h2>
          </CardHeader>
          <CardBody className="space-y-2 text-sm">
            {data.pharmacy_orders.length ? (
              data.pharmacy_orders.map((order) => (
                <div
                  key={order.id}
                  className="rounded-lg border border-zinc-100 px-3 py-3"
                >
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <p className="font-medium text-zinc-900">
                      {order.drug_name}
                    </p>
                    <Badge tone={orderTone(order.status)}>{order.status}</Badge>
                  </div>
                  <p className="mt-1 text-xs text-zinc-500">
                    Ordered {formatTimestamp(order.ordered_at)}
                    {" · "}
                    {[
                      order.dose ?? null,
                      order.route ?? null,
                      order.frequency ?? null,
                      order.quantity_ordered != null
                        ? `Qty ${order.quantity_ordered}${order.unit ? ` ${order.unit}` : ""}`
                        : null,
                    ]
                      .filter(Boolean)
                      .join(" · ") || "No prescribing metadata"}
                  </p>
                  {order.pharmacist_note ? (
                    <p className="mt-2 text-zinc-700">
                      {order.pharmacist_note}
                    </p>
                  ) : null}
                </div>
              ))
            ) : (
              <p className="text-zinc-500">No medication orders linked to this stay.</p>
            )}
          </CardBody>
        </Card>

        <Card>
          <CardHeader>
            <h2 className="text-sm font-semibold">Billing</h2>
          </CardHeader>
          <CardBody className="space-y-2 text-sm">
            {data.bills.length ? (
              data.bills.map((bill) => (
                <div
                  key={bill.id}
                  className="rounded-lg border border-zinc-100 px-3 py-3"
                >
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <p className="font-medium text-zinc-900">
                      {bill.bill_no}
                    </p>
                    <Badge tone={orderTone(bill.status)}>{bill.status}</Badge>
                  </div>
                  <p className="mt-1 text-xs text-zinc-500">
                    {formatMinorUnits(bill.total_cents)}
                    {bill.issued_at ? ` · issued ${formatTimestamp(bill.issued_at)}` : ""}
                    {bill.paid_at ? ` · paid ${formatTimestamp(bill.paid_at)}` : ""}
                  </p>
                  <Link
                    href={`/app/billing?bill=${bill.id}`}
                    className="mt-2 inline-block text-xs link-accent"
                  >
                    Open bill document
                  </Link>
                </div>
              ))
            ) : (
              <p className="text-zinc-500">No bills linked to this stay.</p>
            )}
          </CardBody>
        </Card>
      </div>
    </div>
  );
}
