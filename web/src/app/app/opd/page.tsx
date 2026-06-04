"use client";

import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import Link from "next/link";
import { gatewayJson, gatewayMutate } from "@/lib/client-fetch";
import type { OPDAppointment, Patient } from "@/types/api";
import { useWorkspace } from "@/context/workspace-context";
import { PatientSearchField } from "@/components/app/patient-search-field";
import { Card, CardBody, CardHeader } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { PageHeader } from "@/components/app/page-header";

const OPD_STATUSES = [
  "scheduled",
  "checked_in",
  "completed",
  "cancelled",
  "no_show",
] as const;

function dayBoundsISO() {
  const start = new Date();
  start.setHours(0, 0, 0, 0);
  const end = new Date();
  end.setHours(23, 59, 59, 999);
  return { from: start.toISOString(), to: end.toISOString() };
}

export default function OpdPage() {
  const ws = useWorkspace();
  const hid = ws.hospitalId;
  const qc = useQueryClient();
  const [scope, setScope] = useState<"today" | "recent">("today");
  const [selectedPatient, setSelectedPatient] = useState<Patient | null>(null);
  const [scheduledLocal, setScheduledLocal] = useState("");
  const [duration, setDuration] = useState("30");
  const [chief, setChief] = useState("");
  const [dept, setDept] = useState("");
  const [provider, setProvider] = useState("");
  const [busy, setBusy] = useState<string | null>(null);
  const [msg, setMsg] = useState<string | null>(null);

  const patientId = selectedPatient?.id ?? "";

  const appointments = useQuery({
    queryKey: ["opd", hid, scope],
    enabled: !!hid,
    queryFn: () => {
      if (scope === "today") {
        const { from, to } = dayBoundsISO();
        const q = new URLSearchParams({
          from,
          to,
          limit: "200",
        });
        return gatewayJson<OPDAppointment[]>(
          `v1/hospitals/${hid}/opd/appointments?${q}`,
        );
      }
      return gatewayJson<OPDAppointment[]>(
        `v1/hospitals/${hid}/opd/appointments?limit=200`,
      );
    },
  });

  useEffect(() => {
    setSelectedPatient(null);
    setScheduledLocal("");
    setChief("");
    setDept("");
    setProvider("");
  }, [hid]);

  async function book() {
    if (!hid || !scheduledLocal) return;
    setBusy("book");
    setMsg(null);
    try {
      const when = new Date(scheduledLocal);
      if (Number.isNaN(when.getTime())) {
        setMsg("Choose a valid date and time.");
        return;
      }
      await gatewayMutate(`v1/hospitals/${hid}/opd/appointments`, {
        method: "POST",
        body: JSON.stringify({
          patient_id: patientId || undefined,
          scheduled_at: when.toISOString(),
          duration_minutes: Number(duration) || 30,
          chief_complaint: chief.trim() || undefined,
          department: dept.trim() || undefined,
          provider_name: provider.trim() || undefined,
        }),
      });
      await qc.invalidateQueries({ queryKey: ["opd", hid] });
      setChief("");
      setDept("");
      setProvider("");
    } catch (e) {
      setMsg(e instanceof Error ? e.message : "Could not book.");
    } finally {
      setBusy(null);
    }
  }

  async function patchStatus(id: string, status: string) {
    if (!hid) return;
    setBusy(id);
    try {
      await gatewayMutate(
        `v1/hospitals/${hid}/opd/appointments/${id}`,
        {
          method: "PATCH",
          body: JSON.stringify({ status }),
        },
      );
      await qc.invalidateQueries({ queryKey: ["opd", hid] });
      await qc.invalidateQueries({ queryKey: ["mis", hid] });
    } finally {
      setBusy(null);
    }
  }

  if (!hid) {
    return (
      <div className="space-y-8">
        <PageHeader
          eyebrow="Ambulatory"
          title="Outpatient schedule"
          description="Book visits, manage tokens, and transition patients into inpatient care when clinically indicated."
        />
        <Card>
          <CardBody className="text-sm text-[var(--muted)]">
            Select a facility from the workspace bar or open a{" "}
            <Link
              href="/app/hospitals"
              className="link-accent"
            >
              hospital profile
            </Link>{" "}
            to load OPD data.
          </CardBody>
        </Card>
      </div>
    );
  }

  return (
    <div className="space-y-10">
      <PageHeader
        eyebrow="Ambulatory"
        title="Outpatient (OPD)"
        description={`Token queue and appointments for ${ws.hospitalName ?? "this site"}. Times are stored in UTC; entries below show your local timezone.`}
        actions={
          <div className="flex flex-wrap gap-2">
            <Button
              type="button"
              variant={scope === "today" ? "primary" : "secondary"}
              onClick={() => setScope("today")}
            >
              Today
            </Button>
            <Button
              type="button"
              variant={scope === "recent" ? "primary" : "secondary"}
              onClick={() => setScope("recent")}
            >
              Recent (200)
            </Button>
          </div>
        }
      />

      {msg ? (
        <p className="text-sm text-red-600">{msg}</p>
      ) : null}

      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <p className="text-sm font-semibold text-[var(--ink)]">
              New appointment
            </p>
            <p className="mt-1 text-xs text-[var(--muted)]">
              Walk-ins may omit patient until registration catches up.
            </p>
          </CardHeader>
          <CardBody className="space-y-4">
            <PatientSearchField
              hospitalId={hid}
              selected={selectedPatient}
              onSelect={setSelectedPatient}
              label="Patient (optional)"
              hint="Search by name, phone, or MRN, or leave blank for a walk-in / not yet registered case."
            />
            <div>
              <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
                When
              </p>
              <Input
                type="datetime-local"
                value={scheduledLocal}
                onChange={(e) => setScheduledLocal(e.target.value)}
              />
            </div>
            <div>
              <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
                Duration (minutes)
              </p>
              <Input
                type="number"
                min={5}
                max={240}
                value={duration}
                onChange={(e) => setDuration(e.target.value)}
              />
            </div>
            <div>
              <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
                Chief complaint
              </p>
              <Input
                value={chief}
                onChange={(e) => setChief(e.target.value)}
                placeholder="e.g. Persistent cough"
              />
            </div>
            <div>
              <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
                Department
              </p>
              <Input
                value={dept}
                onChange={(e) => setDept(e.target.value)}
              />
            </div>
            <div>
              <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
                Provider
              </p>
              <Input
                value={provider}
                onChange={(e) => setProvider(e.target.value)}
              />
            </div>
            <Button
              type="button"
              disabled={!!busy || !scheduledLocal}
              onClick={() => void book()}
            >
              {busy === "book" ? "Booking…" : "Book slot"}
            </Button>
          </CardBody>
        </Card>

        <Card className="overflow-hidden">
          <CardHeader>
            <p className="text-sm font-semibold text-[var(--ink)]">
              Queue & schedule
            </p>
            <p className="mt-1 text-xs text-[var(--muted)]">
              Token numbers reset daily per site logic on the server.
            </p>
          </CardHeader>
          <CardBody className="max-h-[520px] overflow-auto p-0">
            {appointments.isLoading ? (
              <p className="px-5 py-6 text-sm text-[var(--muted)]">Loading…</p>
            ) : !appointments.data?.length ? (
              <p className="px-5 py-6 text-sm text-[var(--muted)]">
                No appointments in this view.
              </p>
            ) : (
              <table className="w-full min-w-[640px] text-left text-sm">
                <thead className="sticky top-0 bg-[var(--surface-elevated)]/95 text-[0.65rem] font-semibold uppercase tracking-wide text-[var(--muted)] backdrop-blur">
                  <tr>
                    <th className="px-4 py-3">Token</th>
                    <th className="px-4 py-3">When</th>
                    <th className="px-4 py-3">Complaint</th>
                    <th className="px-4 py-3">Status</th>
                    <th className="px-4 py-3"> </th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-[var(--line)]">
                  {appointments.data.map((a) => (
                    <tr key={a.id} className="text-[var(--ink)]">
                      <td className="px-4 py-3 tabular-nums font-medium">
                        {a.token_no ?? "—"}
                      </td>
                      <td className="px-4 py-3 text-[var(--muted)]">
                        {new Date(a.scheduled_at).toLocaleString(undefined, {
                          dateStyle: "short",
                          timeStyle: "short",
                        })}
                      </td>
                      <td className="max-w-[200px] truncate px-4 py-3 text-[var(--muted)]">
                        {a.chief_complaint ?? "—"}
                      </td>
                      <td className="px-4 py-3">
                        <span className="rounded-full bg-[var(--accent-soft)] px-2 py-0.5 text-xs font-medium text-[var(--accent)]">
                          {a.status}
                        </span>
                      </td>
                      <td className="px-4 py-3">
                        <select
                          className="w-full max-w-[140px] rounded-lg border border-[var(--line)] bg-[var(--surface-elevated)] px-2 py-1.5 text-xs text-[var(--ink)]"
                          value={a.status}
                          disabled={busy === a.id}
                          onChange={(e) =>
                            void patchStatus(a.id, e.target.value)
                          }
                        >
                          {OPD_STATUSES.map((s) => (
                            <option key={s} value={s}>
                              {s.replace("_", " ")}
                            </option>
                          ))}
                        </select>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
          </CardBody>
        </Card>
      </div>
    </div>
  );
}
