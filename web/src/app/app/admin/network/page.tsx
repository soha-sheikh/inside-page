"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { useMemo, useState } from "react";
import { gatewayJson, gatewayMutate } from "@/lib/client-fetch";
import type { AuthUser, Hospital, HospitalChain } from "@/types/api";
import { PageHeader } from "@/components/app/page-header";
import { Card, CardBody, CardHeader } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { SelectField } from "@/components/ui/select-field";

export default function NetworkAdminPage() {
  const qc = useQueryClient();
  const me = useQuery({
    queryKey: ["me"],
    queryFn: () => gatewayJson<AuthUser>("v1/auth/me"),
  });

  const chains = useQuery({
    queryKey: ["chains"],
    queryFn: () => gatewayJson<HospitalChain[]>("v1/chains"),
  });

  const [chainId, setChainId] = useState("");
  const hospitals = useQuery({
    queryKey: ["hospitals", chainId],
    enabled: !!chainId,
    queryFn: () => gatewayJson<Hospital[]>(`v1/chains/${chainId}/hospitals`),
  });

  const chainOptions = useMemo(
    () =>
      chains.data?.map((c) => ({
        value: c.id,
        label: `${c.name} (${c.slug})`,
      })) ?? [],
    [chains.data],
  );

  const [newChainSlug, setNewChainSlug] = useState("");
  const [newChainName, setNewChainName] = useState("");
  const [newHospitalName, setNewHospitalName] = useState("");
  const [newHospitalCity, setNewHospitalCity] = useState("");
  const [newHospitalCountry, setNewHospitalCountry] = useState("IN");
  const [newHospitalTimezone, setNewHospitalTimezone] =
    useState("Asia/Kolkata");
  const [msg, setMsg] = useState<string | null>(null);

  const createChain = useMutation({
    mutationFn: async () => {
      await gatewayMutate("v1/chains", {
        method: "POST",
        body: JSON.stringify({
          slug: newChainSlug.trim(),
          name: newChainName.trim(),
        }),
      });
    },
    onSuccess: async () => {
      setMsg("Chain created.");
      setNewChainSlug("");
      setNewChainName("");
      await qc.invalidateQueries({ queryKey: ["chains"] });
    },
    onError: (e: Error) => setMsg(e.message),
  });

  const createHospital = useMutation({
    mutationFn: async () => {
      if (!chainId.trim()) throw new Error("Select a chain first.");
      await gatewayMutate(`v1/chains/${chainId}/hospitals`, {
        method: "POST",
        body: JSON.stringify({
          name: newHospitalName.trim(),
          city: newHospitalCity.trim() || undefined,
          country: newHospitalCountry.trim() || undefined,
          timezone: newHospitalTimezone.trim() || undefined,
        }),
      });
    },
    onSuccess: async () => {
      setMsg("Hospital created.");
      setNewHospitalName("");
      setNewHospitalCity("");
      await qc.invalidateQueries({ queryKey: ["hospitals", chainId] });
    },
    onError: (e: Error) => setMsg(e.message),
  });

  if (me.isLoading) return <p className="text-sm text-[var(--muted)]">Loading…</p>;

  const isAdmin = me.data?.role === "admin";
  if (!isAdmin) {
    return (
      <div className="space-y-8">
        <PageHeader
          eyebrow="Provisioning"
          title="Network admin"
          description="Chain and facility provisioning is restricted to platform administrators."
          actions={
            <Link href="/app/dashboard" className="text-sm link-accent">
              ← Dashboard
            </Link>
          }
        />
        <Card>
          <CardBody className="text-sm text-amber-900">
            You are not a platform administrator.
          </CardBody>
        </Card>
      </div>
    );
  }

  return (
    <div className="space-y-10">
      <PageHeader
        eyebrow="Provisioning"
        title="Network admin"
        description="Create chains and hospitals for this tenant."
        actions={
          <Link href="/app/dashboard" className="text-sm link-accent">
            ← Dashboard
          </Link>
        }
      />

      {msg ? <p className="surface-highlight text-xs">{msg}</p> : null}

      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <h2 className="text-sm font-semibold text-[var(--ink)]">
              Create chain
            </h2>
          </CardHeader>
          <CardBody className="space-y-4">
            <div>
              <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
                Slug
              </p>
              <Input
                value={newChainSlug}
                onChange={(e) => setNewChainSlug(e.target.value)}
                placeholder="e.g. acme-health"
              />
            </div>
            <div>
              <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
                Name
              </p>
              <Input
                value={newChainName}
                onChange={(e) => setNewChainName(e.target.value)}
                placeholder="e.g. ACME Health"
              />
            </div>
            <Button
              type="button"
              disabled={
                createChain.isPending ||
                !newChainSlug.trim() ||
                !newChainName.trim()
              }
              onClick={() => {
                setMsg(null);
                createChain.mutate();
              }}
            >
              {createChain.isPending ? "Saving…" : "Create chain"}
            </Button>
          </CardBody>
        </Card>

        <Card>
          <CardHeader>
            <h2 className="text-sm font-semibold text-[var(--ink)]">
              Create hospital
            </h2>
          </CardHeader>
          <CardBody className="space-y-4">
            <SelectField
              label="Chain"
              options={chainOptions}
              value={chainId}
              onChange={(e) => setChainId(e.target.value)}
              placeholder={chains.isLoading ? "Loading…" : "Select chain"}
            />
            <div>
              <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
                Hospital name
              </p>
              <Input
                value={newHospitalName}
                onChange={(e) => setNewHospitalName(e.target.value)}
                placeholder="e.g. ACME City Hospital"
              />
            </div>
            <div className="grid gap-3 sm:grid-cols-2">
              <div>
                <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
                  City
                </p>
                <Input
                  value={newHospitalCity}
                  onChange={(e) => setNewHospitalCity(e.target.value)}
                  placeholder="e.g. Bengaluru"
                />
              </div>
              <div>
                <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
                  Country
                </p>
                <Input
                  value={newHospitalCountry}
                  onChange={(e) => setNewHospitalCountry(e.target.value)}
                  placeholder="IN"
                />
              </div>
            </div>
            <div>
              <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
                Timezone
              </p>
              <Input
                value={newHospitalTimezone}
                onChange={(e) => setNewHospitalTimezone(e.target.value)}
                placeholder="Asia/Kolkata"
              />
            </div>
            <Button
              type="button"
              disabled={createHospital.isPending || !chainId || !newHospitalName.trim()}
              onClick={() => {
                setMsg(null);
                createHospital.mutate();
              }}
            >
              {createHospital.isPending ? "Saving…" : "Create hospital"}
            </Button>
          </CardBody>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <h2 className="text-sm font-semibold text-[var(--ink)]">Browse</h2>
          <p className="mt-1 text-xs text-[var(--muted)]">
            Select a chain to view hospitals under it.
          </p>
        </CardHeader>
        <CardBody>
          {!chainId ? (
            <p className="text-sm text-[var(--muted)]">Select a chain.</p>
          ) : hospitals.isLoading ? (
            <p className="text-sm text-[var(--muted)]">Loading…</p>
          ) : (
            <ul className="space-y-2 text-sm">
              {hospitals.data?.map((h) => (
                <li
                  key={h.id}
                  className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-[var(--line)] bg-[var(--surface-elevated)]/60 px-4 py-3"
                >
                  <div>
                    <p className="font-medium text-[var(--ink)]">{h.name}</p>
                    <p className="text-xs font-mono text-[var(--muted)]">
                      {h.id}
                    </p>
                  </div>
                  <Link
                    href={`/app/hospitals/${h.id}`}
                    className="text-sm link-accent"
                  >
                    Open →
                  </Link>
                </li>
              ))}
              {!hospitals.data?.length ? (
                <li className="text-sm text-[var(--muted)]">No hospitals yet.</li>
              ) : null}
            </ul>
          )}
        </CardBody>
      </Card>
    </div>
  );
}
