"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { gatewayJson } from "@/lib/client-fetch";
import { formatMinorUnits } from "@/lib/format-currency";
import type { MISSummary } from "@/types/api";
import { useWorkspace } from "@/context/workspace-context";
import { Card, CardBody, CardHeader } from "@/components/ui/card";
import { PageHeader } from "@/components/app/page-header";

export default function ReportsPage() {
  const ws = useWorkspace();
  const hid = ws.hospitalId;

  const mis = useQuery({
    queryKey: ["mis", hid],
    enabled: !!hid,
    queryFn: () =>
      gatewayJson<MISSummary>(`v1/hospitals/${hid}/mis/summary`),
  });

  if (!hid) {
    return (
      <div className="space-y-8">
        <PageHeader
          eyebrow="Intelligence"
          title="Operations intelligence"
          description="Hospital-wide KPIs aggregate encounters, capacity, ancillary queues, revenue drafts, and payer exposure."
        />
        <Card>
          <CardBody className="text-sm text-[var(--muted)]">
            Pick a facility in the workspace bar to load MIS aggregates.
          </CardBody>
        </Card>
      </div>
    );
  }

  const m = mis.data;

  return (
    <div className="space-y-10">
      <PageHeader
        eyebrow="Intelligence"
        title="Operations intelligence"
        description={`Unified pulse for ${ws.hospitalName ?? "this hospital"} — beds, labs, pharmacy, billing drafts, insurance exposure, and today’s ambulatory footprint.`}
      />

      {mis.isLoading ? (
        <p className="text-sm text-[var(--muted)]">Loading MIS…</p>
      ) : mis.isError ? (
        <p className="text-sm text-red-600">
          Could not load summary. Confirm your role includes clinical staff
          access.
        </p>
      ) : m ? (
        <>
          <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
            <Kpi
              label="Open encounters"
              value={m.open_encounters}
              hint="Admissions not yet discharged"
            />
            <Kpi
              label="Bed occupancy"
              value={`${m.beds_occupied} / ${m.beds_total}`}
              hint={`${m.beds_available} beds available`}
            />
            <Kpi
              label="Labs pending"
              value={m.lab_orders_pending}
              hint="Orders in ordered state"
            />
            <Kpi
              label="Pharmacy queue"
              value={m.pharmacy_orders_queued}
              hint="Ordered + verified"
            />
            <Kpi
              label="Draft bills"
              value={m.draft_bills}
              hint="Revenue desk attention"
            />
            <Kpi
              label="Outstanding claims"
              value={formatMinorUnits(Number(m.outstanding_claims_cents))}
              hint="Draft + submitted claim amounts"
            />
            <Kpi
              label="OPD today"
              value={m.opd_appointments_today}
              hint="Visit blocks starting today (UTC)"
            />
          </div>

          <div className="grid gap-6 lg:grid-cols-3">
            <Card className="lg:col-span-2">
              <CardHeader>
                <p className="text-sm font-semibold text-[var(--ink)]">
                  How to use this layer
                </p>
              </CardHeader>
              <CardBody className="space-y-3 text-sm leading-relaxed text-[var(--muted)]">
                <p>
                  This MIS snapshot is designed for shift huddles and executive
                  review: it intentionally blends clinical throughput with revenue
                  risk so operational and finance leaders share one narrative.
                </p>
                <p>
                  Drill into{" "}
                  <Link
                    href="/app/clinical"
                    className="link-accent"
                  >
                    Clinical
                  </Link>
                  ,{" "}
                  <Link
                    href="/app/opd"
                    className="link-accent"
                  >
                    OPD
                  </Link>
                  ,{" "}
                  <Link
                    href="/app/billing"
                    className="link-accent"
                  >
                    Billing
                  </Link>
                  , and{" "}
                  <Link
                    href="/app/insurance"
                    className="link-accent"
                  >
                    Claims
                  </Link>{" "}
                  for remediation workflows.
                </p>
              </CardBody>
            </Card>
            <Card>
              <CardHeader>
                <p className="text-sm font-semibold text-[var(--ink)]">
                  Interoperability
                </p>
              </CardHeader>
              <CardBody className="text-sm leading-relaxed text-[var(--muted)]">
                <p>
                  A read-only FHIR façade is exposed for integration testing:{" "}
                  <code className="rounded bg-black/[0.05] px-1 py-0.5 font-mono text-xs">
                    GET /fhir/metadata
                  </code>{" "}
                  and patient reads scoped per hospital query parameter.
                </p>
              </CardBody>
            </Card>
          </div>
        </>
      ) : null}
    </div>
  );
}

function Kpi({
  label,
  value,
  hint,
}: {
  label: string;
  value: string | number;
  hint: string;
}) {
  return (
    <div className="rounded-xl border border-[var(--line)] bg-[var(--surface-elevated)]/80 px-5 py-5 shadow-[var(--shadow-panel)]">
      <p className="text-[0.62rem] font-semibold uppercase tracking-[0.16em] text-[var(--muted)]">
        {label}
      </p>
      <p className="mt-2 text-2xl font-semibold tabular-nums tracking-tight text-[var(--ink)]">
        {value}
      </p>
      <p className="mt-1 text-xs text-[var(--muted)]">{hint}</p>
    </div>
  );
}
