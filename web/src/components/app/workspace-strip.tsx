"use client";

import { useQuery, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useMemo } from "react";
import { gatewayJson } from "@/lib/client-fetch";
import { useWorkspace } from "@/context/workspace-context";
import { allowedTenantSlugs, tenantCookieName } from "@/lib/env";
import type { Hospital, HospitalChain, Tenant } from "@/types/api";
import { SelectField } from "@/components/ui/select-field";

export function WorkspaceStrip() {
  const router = useRouter();
  const qc = useQueryClient();
  const { chainId, hospitalId, setChain, setHospital } = useWorkspace();
  const tenantChoices = allowedTenantSlugs();

  const tenant = useQuery({
    queryKey: ["tenant-public"],
    queryFn: () => gatewayJson<Tenant>("v1/tenant"),
  });

  const chains = useQuery({
    queryKey: ["chains"],
    queryFn: () => gatewayJson<HospitalChain[]>("v1/chains"),
  });

  const hospitals = useQuery({
    queryKey: ["hospitals", chainId],
    enabled: !!chainId,
    queryFn: () =>
      gatewayJson<Hospital[]>(`v1/chains/${chainId}/hospitals`),
  });

  const chainOptions = useMemo(
    () =>
      (chains.data ?? []).map((c) => ({
        value: c.id,
        label: c.name,
      })),
    [chains.data],
  );

  const hospitalOptions = useMemo(
    () =>
      (hospitals.data ?? []).map((h) => ({
        value: h.id,
        label: h.name,
      })),
    [hospitals.data],
  );

  const tenantOptions = useMemo(
    () =>
      tenantChoices.map((slug) => ({
        value: slug,
        label:
          tenant.data?.tenant_slug === slug
            ? tenant.data.name
            : slug.replace(/[-_]/g, " "),
      })),
    [tenantChoices, tenant.data],
  );

  useEffect(() => {
    if (!chains.data?.length || chainId) return;
    const first = chains.data[0];
    setChain(first.id, first.name);
    router.replace(`/app/hospitals?chain=${first.id}`);
  }, [chains.data, chainId, setChain, router]);

  return (
    <div className="relative mb-10 overflow-hidden rounded-xl border border-[var(--line)] bg-[var(--surface-elevated)] px-4 py-5 shadow-[var(--shadow-panel)] sm:px-6">
      <div
        className="pointer-events-none absolute inset-x-0 top-0 h-px bg-gradient-to-r from-transparent via-[var(--accent)]/35 to-transparent"
        aria-hidden
      />
      <div className="mb-4 flex flex-wrap items-center justify-between gap-2">
        <div>
          <p className="text-[0.65rem] font-semibold uppercase tracking-[0.18em] text-[var(--muted)]">
            Execution context
          </p>
          <p className="mt-1 text-xs text-[var(--muted)]">
            Tenant {tenant.data?.name ?? tenant.data?.tenant_slug ?? "loading"}
            {chainId ? ` · system in scope` : ""}
            {hospitalId ? ` · facility selected` : ""}
          </p>
        </div>
        <span className="badge-live">Live</span>
      </div>
      <div className="flex flex-col gap-4 sm:flex-row sm:items-end">
        {tenantOptions.length > 1 ? (
          <SelectField
            label="Tenant"
            options={tenantOptions}
            value={tenant.data?.tenant_slug ?? tenantOptions[0]?.value ?? ""}
            onChange={(e) => {
              const next = e.target.value;
              document.cookie = `${tenantCookieName}=${encodeURIComponent(next)}; path=/; max-age=${60 * 60 * 24 * 30}; samesite=lax`;
              setChain(null);
              void qc.invalidateQueries();
              router.replace("/app/hospitals");
              router.refresh();
            }}
            disabled={tenant.isLoading}
          />
        ) : null}
        <SelectField
          label="Health system"
          options={chainOptions}
          value={chainId ?? ""}
          onChange={(e) => {
            const id = e.target.value || null;
            const name = chainOptions.find((o) => o.value === id)?.label;
            setChain(id, name ?? undefined);
            if (id) router.replace(`/app/hospitals?chain=${id}`);
            else router.replace("/app/hospitals");
          }}
          disabled={chains.isLoading}
        />
        <SelectField
          label="Facility"
          options={hospitalOptions}
          value={hospitalId ?? ""}
          onChange={(e) => {
            const id = e.target.value || null;
            const name = hospitalOptions.find((o) => o.value === id)?.label;
            setHospital(id, name);
            if (id) router.push(`/app/hospitals/${id}`);
          }}
          disabled={!chainId || hospitals.isLoading}
        />
        {hospitalId ? (
          <div className="flex flex-col justify-end pb-0.5 sm:min-w-[10rem]">
            <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
              Governance
            </p>
            <Link
              href={`/app/hospitals/${hospitalId}/access`}
              className="link-accent text-sm"
            >
              Roles &amp; access →
            </Link>
          </div>
        ) : null}
      </div>
    </div>
  );
}
