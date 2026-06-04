"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { gatewayJson } from "@/lib/client-fetch";
import { useHospitalPermissions } from "@/lib/hospital-access";
import { canAccessModule, type AppModule } from "@/lib/app-access";
import { formatMinorUnits } from "@/lib/format-currency";
import type { AuthUser, Hospital, HospitalChain, MISSummary } from "@/types/api";
import { Card, CardBody } from "@/components/ui/card";
import { useWorkspace } from "@/context/workspace-context";
import { PageHeader } from "@/components/app/page-header";

export default function DashboardPage() {
  const ws = useWorkspace();
  const me = useQuery({
    queryKey: ["me"],
    queryFn: () => gatewayJson<AuthUser>("v1/auth/me"),
  });
  const chains = useQuery({
    queryKey: ["chains"],
    queryFn: () => gatewayJson<HospitalChain[]>("v1/chains"),
  });
  const hospitals = useQuery({
    queryKey: ["hospitals", ws.chainId],
    enabled: !!ws.chainId,
    queryFn: () =>
      gatewayJson<Hospital[]>(`v1/chains/${ws.chainId}/hospitals`),
  });

  const mis = useQuery({
    queryKey: ["mis", ws.hospitalId],
    enabled: !!ws.hospitalId,
    queryFn: () =>
      gatewayJson<MISSummary>(
        `v1/hospitals/${ws.hospitalId}/mis/summary`,
      ),
  });

  const systems = chains.data?.length ?? 0;
  const sites = hospitals.data?.length ?? 0;
  const myPermissions = useHospitalPermissions(me.data?.id);
  const shortcutCards = [
    {
      href: "/app/hospitals",
      title: "Network",
      subtitle: "Systems, facilities, patient index",
      module: "network",
    },
    {
      href: "/app/clinical",
      title: "Clinical",
      subtitle: "Encounters, diagnostics, outcomes",
      module: "clinical",
    },
    {
      href: "/app/opd",
      title: "OPD",
      subtitle: "Ambulatory visits & tokens",
      module: "opd",
    },
    {
      href: "/app/nursing",
      title: "Nursing",
      subtitle: "Bedside documentation",
      module: "nursing",
    },
    {
      href: "/app/billing",
      title: "Revenue",
      subtitle: "Invoices, issuance, settlement",
      module: "billing",
    },
    {
      href: "/app/insurance",
      title: "Claims",
      subtitle: "TPA workflows",
      module: "insurance",
    },
    {
      href: "/app/reports",
      title: "Intelligence",
      subtitle: "MIS & operational KPIs",
      module: "reports",
    },
    {
      href: "/app/imports",
      title: "Imports",
      subtitle: "Bulk intake monitoring",
      module: "imports",
    },
  ] satisfies {
    href: string;
    title: string;
    subtitle: string;
    module: AppModule;
  }[];
  const visibleShortcutCards = shortcutCards.filter((card) =>
    canAccessModule(
      me.data?.role,
      card.module,
      myPermissions.data?.permission_keys,
    ),
  );

  return (
    <div className="space-y-10">
      <PageHeader
        eyebrow="Command overview"
        title={`Good ${new Date().getHours() < 12 ? "morning" : "afternoon"}${
          me.data?.email
            ? `, ${me.data.email.split("@")[0]}`
            : ""
        }`}
        description={
          ws.hospitalName && ws.chainName
            ? `Active workspace: ${ws.hospitalName} within ${ws.chainName}. KPIs refresh from live API aggregates when a facility is selected.`
            : "Select a health system and facility in the workspace bar to align downstream clinical and revenue actions."
        }
      />

      <div className="grid gap-4 sm:grid-cols-3">
        <StatTile
          label="Integrated systems"
          value={systems}
          hint="Chains on this tenant"
        />
        <StatTile
          label="Sites in view"
          value={ws.chainId ? sites : "—"}
          hint={ws.chainId ? "Facilities under selected system" : "Pick a system"}
        />
        <StatTile
          label="Your role"
          value={me.data?.role ?? "—"}
          hint="Controls privileged actions"
        />
      </div>

      {ws.hospitalId ? (
        <section className="space-y-4">
          <div className="flex flex-wrap items-end justify-between gap-3">
            <div>
              <p className="text-[0.62rem] font-semibold uppercase tracking-[0.18em] text-[var(--muted)]">
                Facility pulse
              </p>
              <h2 className="text-lg font-semibold text-[var(--ink)]">
                {ws.hospitalName ?? "Selected hospital"}
              </h2>
            </div>
            <Link
              href="/app/reports"
              className="text-sm link-accent"
            >
              Open full MIS →
            </Link>
          </div>
          {mis.isLoading ? (
            <p className="text-sm text-[var(--muted)]">Loading facility metrics…</p>
          ) : mis.isError ? (
            <p className="text-sm text-red-600">
              Could not load MIS for this site.
            </p>
          ) : mis.data ? (
            <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
              <Pulse
                label="Open IPD"
                value={mis.data.open_encounters}
              />
              <Pulse
                label="Beds available"
                value={mis.data.beds_available}
                sub={`${mis.data.beds_occupied} occupied / ${mis.data.beds_total} total`}
              />
              <Pulse
                label="Labs pending"
                value={mis.data.lab_orders_pending}
              />
              <Pulse
                label="Pharmacy queue"
                value={mis.data.pharmacy_orders_queued}
              />
              <Pulse
                label="Draft bills"
                value={mis.data.draft_bills}
              />
              <Pulse
                label="Claim exposure"
                value={formatMinorUnits(
                  Number(mis.data.outstanding_claims_cents),
                )}
              />
              <Pulse
                label="OPD today"
                value={mis.data.opd_appointments_today}
              />
            </div>
          ) : null}
        </section>
      ) : null}

      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {visibleShortcutCards.map((card) => (
          <LinkCard
            key={card.href}
            href={card.href}
            title={card.title}
            subtitle={card.subtitle}
          />
        ))}
      </div>

      <Card className="border-[var(--line)]">
        <CardBody className="text-sm leading-relaxed text-[var(--muted)]">
          <p className="font-medium text-[var(--ink)]">
            Segregation of duty
          </p>
          <p className="mt-2">
            Revenue and catalog mutations require billing or administrator
            privileges. Identity changes are confined to the{" "}
            <Link
              href="/app/admin/users"
              className="link-accent"
            >
              Identity & access
            </Link>{" "}
            console for administrators.
          </p>
          {me.data?.role === "admin" ? (
            <p className="mt-3">
              Provision new systems and sites in{" "}
              <Link href="/app/admin/network" className="link-accent">
                Network admin
              </Link>
              .
            </p>
          ) : null}
        </CardBody>
      </Card>
    </div>
  );
}

function StatTile({
  label,
  value,
  hint,
}: {
  label: string;
  value: string | number;
  hint: string;
}) {
  return (
    <div className="rounded-xl border border-[var(--line)] bg-[var(--surface-elevated)]/85 px-5 py-5 shadow-[var(--shadow-panel)]">
      <p className="text-[0.65rem] font-semibold uppercase tracking-[0.14em] text-[var(--muted)]">
        {label}
      </p>
      <p className="mt-2 text-3xl font-semibold tabular-nums tracking-tight text-[var(--ink)]">
        {value}
      </p>
      <p className="mt-1 text-xs text-[var(--muted)]">{hint}</p>
    </div>
  );
}

function Pulse({
  label,
  value,
  sub,
}: {
  label: string;
  value: string | number;
  sub?: string;
}) {
  return (
    <div className="rounded-xl border border-[var(--line)] bg-[var(--surface-elevated)]/70 px-4 py-3">
      <p className="text-[0.58rem] font-semibold uppercase tracking-[0.14em] text-[var(--muted)]">
        {label}
      </p>
      <p className="mt-1 text-xl font-semibold tabular-nums text-[var(--ink)]">
        {value}
      </p>
      {sub ? (
        <p className="mt-0.5 text-[0.7rem] text-[var(--muted)]">{sub}</p>
      ) : null}
    </div>
  );
}

function LinkCard({
  href,
  title,
  subtitle,
}: {
  href: string;
  title: string;
  subtitle: string;
}) {
  return (
    <Link href={href}>
      <Card className="h-full border-[var(--line)] transition hover:border-[var(--accent)]/35 hover:shadow-md">
        <CardBody className="py-5">
          <p className="text-sm font-semibold text-[var(--ink)]">{title}</p>
          <p className="mt-1 text-xs leading-relaxed text-[var(--muted)]">
            {subtitle}
          </p>
        </CardBody>
      </Card>
    </Link>
  );
}
