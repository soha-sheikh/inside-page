"use client";

import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useMemo, useState } from "react";
import Link from "next/link";
import { PatientSearchField } from "@/components/app/patient-search-field";
import { gatewayJson, gatewayMutate } from "@/lib/client-fetch";
import { formatMinorUnits } from "@/lib/format-currency";
import type {
  AuthUser,
  InsuranceClaim,
  InsurancePayer,
  Patient,
} from "@/types/api";
import { useWorkspace } from "@/context/workspace-context";
import { Card, CardBody, CardHeader } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { SelectField } from "@/components/ui/select-field";
import { PageHeader } from "@/components/app/page-header";

const CLAIM_STATUSES = [
  "draft",
  "submitted",
  "approved",
  "denied",
  "paid",
] as const;

function canBillingDesk(me: AuthUser | undefined) {
  const r = me?.role?.toLowerCase();
  return r === "admin" || r === "billing";
}

export default function InsurancePage() {
  const ws = useWorkspace();
  const hid = ws.hospitalId;
  const qc = useQueryClient();
  const me = useQuery({
    queryKey: ["me"],
    queryFn: () => gatewayJson<AuthUser>("v1/auth/me"),
  });

  const billing = canBillingDesk(me.data);

  const [payerName, setPayerName] = useState("");
  const [payerCode, setPayerCode] = useState("");
  const [claimPatient, setClaimPatient] = useState<Patient | null>(null);
  const [claimPayer, setClaimPayer] = useState("");
  const [claimAmount, setClaimAmount] = useState("");
  const [claimBill, setClaimBill] = useState("");
  const [claimNotes, setClaimNotes] = useState("");
  const [claimFilter, setClaimFilter] = useState("");
  const [busy, setBusy] = useState<string | null>(null);
  const [msg, setMsg] = useState<string | null>(null);

  const payers = useQuery({
    queryKey: ["insurance-payers", hid],
    enabled: !!hid,
    queryFn: () =>
      gatewayJson<InsurancePayer[]>(`v1/hospitals/${hid}/insurance/payers`),
  });

  const claimsQ = new URLSearchParams({ limit: "100" });
  if (claimFilter.trim()) claimsQ.set("status", claimFilter.trim());

  const claims = useQuery({
    queryKey: ["insurance-claims", hid, claimFilter],
    enabled: !!hid,
    queryFn: () =>
      gatewayJson<InsuranceClaim[]>(
        `v1/hospitals/${hid}/insurance/claims?${claimsQ}`,
      ),
  });

  useEffect(() => {
    setClaimPatient(null);
  }, [hid]);

  const payerOptions = useMemo(
    () =>
      payers.data?.map((p) => ({
        value: p.id,
        label: `${p.name} (${p.code})`,
      })) ?? [],
    [payers.data],
  );

  async function addPayer() {
    if (!hid || !billing) return;
    setBusy("payer");
    setMsg(null);
    try {
      await gatewayMutate(`v1/hospitals/${hid}/insurance/payers`, {
        method: "POST",
        body: JSON.stringify({
          name: payerName.trim(),
          code: payerCode.trim().toUpperCase(),
        }),
      });
      setPayerName("");
      setPayerCode("");
      await qc.invalidateQueries({ queryKey: ["insurance-payers", hid] });
    } catch (e) {
      setMsg(e instanceof Error ? e.message : "Could not create payer.");
    } finally {
      setBusy(null);
    }
  }

  async function addClaim() {
    if (!hid || !billing || !claimPatient || !claimPayer) return;
    setBusy("claim");
    setMsg(null);
    try {
      const major = Number(claimAmount);
      if (!Number.isFinite(major) || major <= 0) {
        setMsg("Enter a positive claim amount.");
        return;
      }
      const cents = Math.round(major * 100);
      await gatewayMutate(`v1/hospitals/${hid}/insurance/claims`, {
        method: "POST",
        body: JSON.stringify({
          patient_id: claimPatient.id,
          payer_id: claimPayer,
          claim_amount_cents: cents,
          bill_id: claimBill.trim() || undefined,
          notes: claimNotes.trim() || undefined,
        }),
      });
      setClaimAmount("");
      setClaimBill("");
      setClaimNotes("");
      setClaimPatient(null);
      await qc.invalidateQueries({ queryKey: ["insurance-claims", hid] });
      await qc.invalidateQueries({ queryKey: ["mis", hid] });
    } catch (e) {
      setMsg(e instanceof Error ? e.message : "Could not create claim.");
    } finally {
      setBusy(null);
    }
  }

  async function patchClaim(id: string, status: string) {
    if (!hid || !billing) return;
    setBusy(id);
    try {
      await gatewayMutate(
        `v1/hospitals/${hid}/insurance/claims/${id}`,
        {
          method: "PATCH",
          body: JSON.stringify({ status }),
        },
      );
      await qc.invalidateQueries({ queryKey: ["insurance-claims", hid] });
      await qc.invalidateQueries({ queryKey: ["mis", hid] });
    } finally {
      setBusy(null);
    }
  }

  if (!hid) {
    return (
      <div className="space-y-8">
        <PageHeader
          eyebrow="Revenue cycle"
          title="TPA & insurance claims"
          description="Register payers, originate claims, and track adjudication states alongside billing."
        />
        <Card>
          <CardBody className="text-sm text-[var(--muted)]">
            Choose a hospital in the workspace bar to manage insurance for that
            site, or visit{" "}
            <Link
              href="/app/hospitals"
              className="link-accent"
            >
              Network
            </Link>
            .
          </CardBody>
        </Card>
      </div>
    );
  }

  return (
    <div className="space-y-10">
      <PageHeader
        eyebrow="Revenue cycle"
        title="TPA & claims"
        description={`Payers and claim workflow for ${ws.hospitalName ?? "this facility"}. Creation requires billing or administrator privileges.`}
      />

      {msg ? (
        <p className="text-sm text-red-600">{msg}</p>
      ) : null}

      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <p className="text-sm font-semibold text-[var(--ink)]">
              Registered payers
            </p>
            <p className="mt-1 text-xs text-[var(--muted)]">
              Codes should mirror insurer master data (TPA / corporate tie-ups).
            </p>
          </CardHeader>
          <CardBody className="space-y-4">
            {billing ? (
              <>
                <div>
                  <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
                    Payer name
                  </p>
                  <Input
                    value={payerName}
                    onChange={(e) => setPayerName(e.target.value)}
                  />
                </div>
                <div>
                  <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
                    Short code
                  </p>
                  <Input
                    value={payerCode}
                    onChange={(e) => setPayerCode(e.target.value)}
                    placeholder="e.g. NHCX"
                  />
                </div>
                <Button
                  type="button"
                  disabled={!!busy || !payerName.trim() || !payerCode.trim()}
                  onClick={() => void addPayer()}
                >
                  {busy === "payer" ? "Saving…" : "Add payer"}
                </Button>
              </>
            ) : (
              <p className="text-sm text-[var(--muted)]">
                You can view payers. Ask billing or an administrator to register
                new contracts.
              </p>
            )}
            <ul className="divide-y divide-[var(--line)] border-t border-[var(--line)] pt-4">
              {payers.data?.map((p) => (
                <li
                  key={p.id}
                  className="flex items-center justify-between py-2 text-sm"
                >
                  <span className="font-medium text-[var(--ink)]">{p.name}</span>
                  <span className="rounded-md bg-black/[0.04] px-2 py-0.5 font-mono text-xs text-[var(--muted)]">
                    {p.code}
                  </span>
                </li>
              ))}
              {!payers.data?.length && !payers.isLoading ? (
                <li className="py-3 text-sm text-[var(--muted)]">
                  No payers yet.
                </li>
              ) : null}
            </ul>
          </CardBody>
        </Card>

        <Card>
          <CardHeader>
            <p className="text-sm font-semibold text-[var(--ink)]">
              New claim
            </p>
            <p className="mt-1 text-xs text-[var(--muted)]">
              Amounts use major currency units (converted to minor units for the
              API).
            </p>
          </CardHeader>
          <CardBody className="space-y-4">
            {billing ? (
              <>
                <PatientSearchField
                  hospitalId={hid}
                  selected={claimPatient}
                  onSelect={setClaimPatient}
                  label="Patient"
                />
                <SelectField
                  label="Payer"
                  value={claimPayer}
                  onChange={(e) => setClaimPayer(e.target.value)}
                  placeholder="Select payer"
                  options={payerOptions}
                />
                <div>
                  <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
                    Claim amount
                  </p>
                  <Input
                    type="number"
                    step="0.01"
                    min={0}
                    value={claimAmount}
                    onChange={(e) => setClaimAmount(e.target.value)}
                  />
                </div>
                <div>
                  <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
                    Bill ID (optional)
                  </p>
                  <Input
                    value={claimBill}
                    onChange={(e) => setClaimBill(e.target.value)}
                    placeholder="UUID from billing"
                  />
                </div>
                <div>
                  <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
                    Notes
                  </p>
                  <Input
                    value={claimNotes}
                    onChange={(e) => setClaimNotes(e.target.value)}
                  />
                </div>
                <Button
                  type="button"
                  disabled={
                    !!busy || !claimPatient || !claimPayer || !claimAmount
                  }
                  onClick={() => void addClaim()}
                >
                  {busy === "claim" ? "Submitting…" : "Create claim"}
                </Button>
              </>
            ) : (
              <p className="text-sm text-[var(--muted)]">
                Claim intake is limited to billing desk roles.
              </p>
            )}
          </CardBody>
        </Card>
      </div>

      <Card className="overflow-hidden">
        <CardHeader className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
          <div>
            <p className="text-sm font-semibold text-[var(--ink)]">
              Claims ledger
            </p>
            <p className="mt-1 text-xs text-[var(--muted)]">
              Outstanding draft and submitted amounts roll into the MIS
              dashboard.
            </p>
          </div>
          <div className="w-full max-w-xs">
            <SelectField
              label="Filter status"
              value={claimFilter}
              onChange={(e) => setClaimFilter(e.target.value)}
              placeholder="All statuses"
              options={CLAIM_STATUSES.map((s) => ({
                value: s,
                label: s,
              }))}
            />
          </div>
        </CardHeader>
        <CardBody className="max-h-[480px] overflow-auto p-0">
          {claims.isLoading ? (
            <p className="px-5 py-6 text-sm text-[var(--muted)]">Loading…</p>
          ) : !claims.data?.length ? (
            <p className="px-5 py-6 text-sm text-[var(--muted)]">
              No claims match this filter.
            </p>
          ) : (
            <table className="w-full min-w-[720px] text-left text-sm">
              <thead className="sticky top-0 bg-[var(--surface-elevated)]/95 text-[0.65rem] font-semibold uppercase tracking-wide text-[var(--muted)] backdrop-blur">
                <tr>
                  <th className="px-4 py-3">Created</th>
                  <th className="px-4 py-3">Amount</th>
                  <th className="px-4 py-3">Status</th>
                  <th className="px-4 py-3">Patient</th>
                  <th className="px-4 py-3"> </th>
                </tr>
              </thead>
              <tbody className="divide-y divide-[var(--line)]">
                {claims.data.map((c) => (
                  <tr key={c.id}>
                    <td className="whitespace-nowrap px-4 py-3 text-[var(--muted)]">
                      {new Date(c.created_at).toLocaleString(undefined, {
                        dateStyle: "short",
                        timeStyle: "short",
                      })}
                    </td>
                    <td className="px-4 py-3 tabular-nums font-medium text-[var(--ink)]">
                      {formatMinorUnits(c.claim_amount_cents)}
                    </td>
                    <td className="px-4 py-3">
                      <span className="rounded-full bg-violet-500/10 px-2 py-0.5 text-xs font-medium text-violet-800">
                        {c.status}
                      </span>
                    </td>
                    <td className="max-w-[180px] truncate px-4 py-3 font-mono text-xs text-[var(--muted)]">
                      {c.patient_id.slice(0, 8)}…
                    </td>
                    <td className="px-4 py-3">
                      {billing ? (
                        <select
                          className="w-full max-w-[140px] rounded-lg border border-[var(--line)] bg-[var(--surface-elevated)] px-2 py-1.5 text-xs"
                          value={c.status}
                          disabled={busy === c.id}
                          onChange={(e) =>
                            void patchClaim(c.id, e.target.value)
                          }
                        >
                          {CLAIM_STATUSES.map((s) => (
                            <option key={s} value={s}>
                              {s}
                            </option>
                          ))}
                        </select>
                      ) : (
                        <span className="text-xs text-[var(--muted)]">—</span>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </CardBody>
      </Card>
    </div>
  );
}
