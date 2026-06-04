"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import Link from "next/link";
import { gatewayJson, gatewayMutate } from "@/lib/client-fetch";
import type { NursingNote, Patient, PatientEncounter, VitalSign } from "@/types/api";
import { useWorkspace } from "@/context/workspace-context";
import { PatientSearchField } from "@/components/app/patient-search-field";
import { Card, CardBody, CardHeader } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { SelectField } from "@/components/ui/select-field";
import { PageHeader } from "@/components/app/page-header";

const NOTE_TYPES = [
  { value: "general", label: "General" },
  { value: "assessment", label: "Assessment" },
  { value: "handoff", label: "Handoff" },
];

export default function NursingPage() {
  const ws = useWorkspace();
  const hid = ws.hospitalId;
  const qc = useQueryClient();
  const [selectedPatient, setSelectedPatient] = useState<Patient | null>(null);
  const [encounterId, setEncounterId] = useState("");
  const [noteText, setNoteText] = useState("");
  const [noteType, setNoteType] = useState("general");
  const [recordedBy, setRecordedBy] = useState("");
  const [busy, setBusy] = useState(false);
  const [vitalsMsg, setVitalsMsg] = useState<string | null>(null);
  const [vitalsTempC, setVitalsTempC] = useState("");
  const [vitalsPulseBpm, setVitalsPulseBpm] = useState("");
  const [vitalsBpSys, setVitalsBpSys] = useState("");
  const [vitalsBpDia, setVitalsBpDia] = useState("");
  const [vitalsRespRate, setVitalsRespRate] = useState("");
  const [vitalsSpo2, setVitalsSpo2] = useState("");
  const [vitalsWeightKg, setVitalsWeightKg] = useState("");
  const [vitalsSugar, setVitalsSugar] = useState("");
  const [vitalsNotes, setVitalsNotes] = useState("");
  const [vitalsRecordedBy, setVitalsRecordedBy] = useState("");

  const patientId = selectedPatient?.id ?? "";

  const encounters = useQuery({
    queryKey: ["encounters", hid, patientId],
    enabled: !!hid && !!patientId,
    queryFn: () =>
      gatewayJson<PatientEncounter[]>(
        `v1/hospitals/${hid}/patients/${patientId}/encounters`,
      ),
  });

  const notes = useQuery({
    queryKey: ["nursing-notes", hid, encounterId],
    enabled: !!hid && !!encounterId,
    queryFn: () =>
      gatewayJson<NursingNote[]>(
        `v1/hospitals/${hid}/encounters/${encounterId}/nursing-notes?limit=100`,
      ),
  });

  useEffect(() => {
    setSelectedPatient(null);
    setEncounterId("");
  }, [hid]);

  useEffect(() => {
    setEncounterId("");
    setVitalsMsg(null);
  }, [patientId]);

  const encounterPick =
    encounters.data?.map((e) => ({
      value: e.id,
      label: `${new Date(e.admitted_at).toLocaleString(undefined, {
        dateStyle: "short",
        timeStyle: "short",
      })} · ${e.admission_type}${e.discharged_at ? " (closed)" : ""}`,
    })) ?? [];

  async function submitNote() {
    if (!hid || !encounterId || !noteText.trim()) return;
    setBusy(true);
    try {
      await gatewayMutate(
        `v1/hospitals/${hid}/encounters/${encounterId}/nursing-notes`,
        {
          method: "POST",
          body: JSON.stringify({
            note_text: noteText.trim(),
            note_type: noteType,
            recorded_by_display: recordedBy.trim() || undefined,
          }),
        },
      );
      setNoteText("");
      setRecordedBy("");
      await qc.invalidateQueries({
        queryKey: ["nursing-notes", hid, encounterId],
      });
    } finally {
      setBusy(false);
    }
  }

  const vitals = useQuery({
    queryKey: ["vitals", hid, patientId],
    enabled: !!hid && !!patientId,
    queryFn: () =>
      gatewayJson<VitalSign[]>(
        `v1/hospitals/${hid}/patients/${patientId}/vitals?limit=20`,
      ),
  });

  const recordVitals = useMutation({
    mutationFn: async () => {
      if (!hid || !patientId || !encounterId) return;

      const asFloat = (v: string) => {
        const t = v.trim();
        if (!t) return undefined;
        const n = Number(t);
        return Number.isFinite(n) ? n : undefined;
      };
      const asInt = (v: string) => {
        const t = v.trim();
        if (!t) return undefined;
        const n = Number(t);
        if (!Number.isFinite(n)) return undefined;
        return Math.trunc(n);
      };

      await gatewayMutate(`v1/hospitals/${hid}/patients/${patientId}/vitals`, {
        method: "POST",
        body: JSON.stringify({
          encounter_id: encounterId,
          temperature_c: asFloat(vitalsTempC),
          pulse_bpm: asInt(vitalsPulseBpm),
          bp_systolic: asInt(vitalsBpSys),
          bp_diastolic: asInt(vitalsBpDia),
          respiratory_rate: asInt(vitalsRespRate),
          spo2_percent: asFloat(vitalsSpo2),
          weight_kg: asFloat(vitalsWeightKg),
          blood_sugar_mg_dl: asFloat(vitalsSugar),
          notes: vitalsNotes.trim() || undefined,
          recorded_by: vitalsRecordedBy.trim() || undefined,
        }),
      });
    },
    onSuccess: async () => {
      setVitalsMsg("Saved vitals.");
      setVitalsTempC("");
      setVitalsPulseBpm("");
      setVitalsBpSys("");
      setVitalsBpDia("");
      setVitalsRespRate("");
      setVitalsSpo2("");
      setVitalsWeightKg("");
      setVitalsSugar("");
      setVitalsNotes("");
      setVitalsRecordedBy("");
      await qc.invalidateQueries({ queryKey: ["vitals", hid, patientId] });
      await qc.invalidateQueries({
        queryKey: ["discharge-summary", hid, encounterId],
      });
    },
    onError: (e) => setVitalsMsg(String(e)),
  });

  if (!hid) {
    return (
      <div className="space-y-8">
        <PageHeader
          eyebrow="Care documentation"
          title="Nursing notes"
          description="Structured bedside documentation tied to encounters for continuity of care and audit."
        />
        <Card>
          <CardBody className="text-sm text-[var(--muted)]">
            Select a hospital from the workspace bar.{" "}
            <Link
              href="/app/hospitals"
              className="link-accent"
            >
              Open network
            </Link>
          </CardBody>
        </Card>
      </div>
    );
  }

  return (
    <div className="space-y-10">
      <PageHeader
        eyebrow="Care documentation"
        title="Nursing notes"
        description={`Encounter-scoped notes for ${ws.hospitalName ?? "this site"}. Visibility follows the same rules as other clinical views.`}
      />

      <div className="grid gap-6 lg:grid-cols-5">
        <Card className="lg:col-span-2">
          <CardHeader>
            <p className="text-sm font-semibold text-[var(--ink)]">
              Locate encounter
            </p>
            <p className="mt-1 text-xs text-[var(--muted)]">
              Search patients, then choose an admission or visit record.
            </p>
          </CardHeader>
          <CardBody className="space-y-4">
            <PatientSearchField
              hospitalId={hid}
              selected={selectedPatient}
              onSelect={(patient) => {
                setSelectedPatient(patient);
                setEncounterId("");
              }}
              label="Patient"
              hint="Search by name, phone, or MRN, then choose the row."
            />
            <SelectField
              label="Encounter"
              value={encounterId}
              onChange={(e) => setEncounterId(e.target.value)}
              placeholder={
                !patientId
                  ? "Select patient first"
                  : encounters.isLoading
                    ? "Loading…"
                    : "Choose encounter"
              }
              options={encounterPick}
              disabled={!patientId || encounters.isLoading}
            />
            {encounters.data?.find((e) => e.id === encounterId)
              ?.source_opd_appointment_id ? (
              <p className="surface-highlight text-xs">
                Linked OPD appointment:{" "}
                <span className="font-mono">
                  {
                    encounters.data.find((e) => e.id === encounterId)
                      ?.source_opd_appointment_id
                  }
                </span>
              </p>
            ) : null}
          </CardBody>
        </Card>

        <div className="space-y-6 lg:col-span-3">
          <Card>
            <CardHeader>
              <p className="text-sm font-semibold text-[var(--ink)]">Add note</p>
            </CardHeader>
            <CardBody className="space-y-4">
              <SelectField
                label="Note type"
                value={noteType}
                onChange={(e) => setNoteType(e.target.value)}
                options={NOTE_TYPES}
                showBlankOption={false}
                placeholder=""
              />
              <div>
                <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
                  Recorded by (display)
                </p>
                <Input
                  value={recordedBy}
                  onChange={(e) => setRecordedBy(e.target.value)}
                  placeholder="Shift lead name"
                />
              </div>
              <label className="block text-sm font-medium text-[var(--ink)]">
                Narrative
                <textarea
                  className="mt-1.5 min-h-[120px] w-full rounded-lg border border-[var(--line)] bg-[var(--surface-elevated)] px-3 py-2 text-sm text-[var(--ink)] placeholder:text-[var(--muted)] focus:border-[var(--accent)]/50 focus:outline-none focus:ring-2 focus:ring-[var(--accent)]/20"
                  value={noteText}
                  onChange={(e) => setNoteText(e.target.value)}
                  placeholder="Objective findings, interventions, response…"
                />
              </label>
              <Button
                type="button"
                disabled={!encounterId || !noteText.trim() || busy}
                onClick={() => void submitNote()}
              >
                {busy ? "Saving…" : "Append note"}
              </Button>
            </CardBody>
          </Card>

          <Card>
            <CardHeader>
              <p className="text-sm font-semibold text-[var(--ink)]">
                Record vitals
              </p>
              <p className="mt-1 text-xs text-[var(--muted)]">
                Capture observations for the selected patient and encounter.
              </p>
            </CardHeader>
            <CardBody className="space-y-4">
              {!patientId || !encounterId ? (
                <p className="text-sm text-[var(--muted)]">
                  Select a patient and encounter to record vitals.
                </p>
              ) : null}

              {vitalsMsg ? (
                <p className="surface-highlight text-xs">{vitalsMsg}</p>
              ) : null}

              <div className="grid gap-3 sm:grid-cols-2">
                <div>
                  <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
                    Temperature (°C)
                  </p>
                  <Input
                    value={vitalsTempC}
                    onChange={(e) => setVitalsTempC(e.target.value)}
                    inputMode="decimal"
                    placeholder="37.0"
                    disabled={!patientId || !encounterId}
                  />
                </div>
                <div>
                  <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
                    Pulse (bpm)
                  </p>
                  <Input
                    value={vitalsPulseBpm}
                    onChange={(e) => setVitalsPulseBpm(e.target.value)}
                    inputMode="numeric"
                    placeholder="78"
                    disabled={!patientId || !encounterId}
                  />
                </div>
                <div>
                  <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
                    BP systolic
                  </p>
                  <Input
                    value={vitalsBpSys}
                    onChange={(e) => setVitalsBpSys(e.target.value)}
                    inputMode="numeric"
                    placeholder="120"
                    disabled={!patientId || !encounterId}
                  />
                </div>
                <div>
                  <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
                    BP diastolic
                  </p>
                  <Input
                    value={vitalsBpDia}
                    onChange={(e) => setVitalsBpDia(e.target.value)}
                    inputMode="numeric"
                    placeholder="80"
                    disabled={!patientId || !encounterId}
                  />
                </div>
                <div>
                  <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
                    Respiratory rate
                  </p>
                  <Input
                    value={vitalsRespRate}
                    onChange={(e) => setVitalsRespRate(e.target.value)}
                    inputMode="numeric"
                    placeholder="18"
                    disabled={!patientId || !encounterId}
                  />
                </div>
                <div>
                  <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
                    SpO₂ (%)
                  </p>
                  <Input
                    value={vitalsSpo2}
                    onChange={(e) => setVitalsSpo2(e.target.value)}
                    inputMode="decimal"
                    placeholder="98"
                    disabled={!patientId || !encounterId}
                  />
                </div>
                <div>
                  <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
                    Weight (kg)
                  </p>
                  <Input
                    value={vitalsWeightKg}
                    onChange={(e) => setVitalsWeightKg(e.target.value)}
                    inputMode="decimal"
                    placeholder="62"
                    disabled={!patientId || !encounterId}
                  />
                </div>
                <div>
                  <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
                    Blood sugar (mg/dL)
                  </p>
                  <Input
                    value={vitalsSugar}
                    onChange={(e) => setVitalsSugar(e.target.value)}
                    inputMode="decimal"
                    placeholder="110"
                    disabled={!patientId || !encounterId}
                  />
                </div>
              </div>

              <div className="grid gap-3 sm:grid-cols-2">
                <div>
                  <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
                    Recorded by (optional)
                  </p>
                  <Input
                    value={vitalsRecordedBy}
                    onChange={(e) => setVitalsRecordedBy(e.target.value)}
                    placeholder="Nurse name"
                    disabled={!patientId || !encounterId}
                  />
                </div>
                <div>
                  <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
                    Notes (optional)
                  </p>
                  <Input
                    value={vitalsNotes}
                    onChange={(e) => setVitalsNotes(e.target.value)}
                    placeholder="Any observation..."
                    disabled={!patientId || !encounterId}
                  />
                </div>
              </div>

              <div className="flex flex-wrap items-center gap-3">
                <Button
                  type="button"
                  disabled={!patientId || !encounterId || recordVitals.isPending}
                  onClick={() => {
                    setVitalsMsg(null);
                    recordVitals.mutate();
                  }}
                >
                  {recordVitals.isPending ? "Saving…" : "Save vitals"}
                </Button>
                {vitals.isLoading ? (
                  <p className="text-xs text-[var(--muted)]">Loading history…</p>
                ) : null}
              </div>

              <div>
                <p className="text-xs font-semibold uppercase tracking-wide text-[var(--muted)]">
                  Recent vitals
                </p>
                {vitals.error ? (
                  <p className="mt-2 text-sm text-red-600">
                    {String(vitals.error)}
                  </p>
                ) : (vitals.data?.length ?? 0) === 0 ? (
                  <p className="mt-2 text-sm text-[var(--muted)]">
                    No vitals recorded yet.
                  </p>
                ) : (
                  <ul className="mt-3 space-y-2">
                    {[...(vitals.data ?? [])]
                      .sort(
                        (a, b) =>
                          new Date(b.recorded_at).getTime() -
                          new Date(a.recorded_at).getTime(),
                      )
                      .slice(0, 5)
                      .map((v) => (
                        <li
                          key={v.id}
                          className="rounded-xl border border-[var(--line)] bg-[var(--surface-elevated)]/60 px-4 py-3"
                        >
                          <div className="flex flex-wrap items-center gap-2 text-[0.65rem] font-semibold uppercase tracking-wide text-[var(--muted)]">
                            <span>
                              {new Date(v.recorded_at).toLocaleString(
                                undefined,
                                {
                                  dateStyle: "medium",
                                  timeStyle: "short",
                                },
                              )}
                            </span>
                            {v.recorded_by ? (
                              <>
                                <span>·</span>
                                <span>{v.recorded_by}</span>
                              </>
                            ) : null}
                          </div>
                          <div className="mt-2 grid gap-x-4 gap-y-1 text-sm text-[var(--ink)] sm:grid-cols-2">
                            <p>
                              Temp:{" "}
                              <span className="font-medium">
                                {v.temperature_c ?? "—"}
                              </span>
                            </p>
                            <p>
                              Pulse:{" "}
                              <span className="font-medium">
                                {v.pulse_bpm ?? "—"}
                              </span>
                            </p>
                            <p>
                              BP:{" "}
                              <span className="font-medium">
                                {v.bp_systolic ?? "—"}/{v.bp_diastolic ?? "—"}
                              </span>
                            </p>
                            <p>
                              SpO₂:{" "}
                              <span className="font-medium">
                                {v.spo2_percent ?? "—"}
                              </span>
                            </p>
                            <p>
                              RR:{" "}
                              <span className="font-medium">
                                {v.respiratory_rate ?? "—"}
                              </span>
                            </p>
                            <p>
                              Weight:{" "}
                              <span className="font-medium">
                                {v.weight_kg ?? "—"}
                              </span>
                            </p>
                            <p>
                              Sugar:{" "}
                              <span className="font-medium">
                                {v.blood_sugar_mg_dl ?? "—"}
                              </span>
                            </p>
                          </div>
                          {v.notes ? (
                            <p className="mt-2 text-sm text-[var(--muted)]">
                              {v.notes}
                            </p>
                          ) : null}
                        </li>
                      ))}
                  </ul>
                )}
              </div>
            </CardBody>
          </Card>
        </div>
      </div>

      <Card>
        <CardHeader>
          <p className="text-sm font-semibold text-[var(--ink)]">
            Timeline
          </p>
          <p className="mt-1 text-xs text-[var(--muted)]">
            Newest entries appear first.
          </p>
        </CardHeader>
        <CardBody>
          {!encounterId ? (
            <p className="text-sm text-[var(--muted)]">
              Select an encounter to load notes.
            </p>
          ) : notes.isLoading ? (
            <p className="text-sm text-[var(--muted)]">Loading…</p>
          ) : !notes.data?.length ? (
            <p className="text-sm text-[var(--muted)]">No notes yet.</p>
          ) : (
            <ul className="space-y-4">
              {[...notes.data]
                .sort(
                  (a, b) =>
                    new Date(b.created_at).getTime() -
                    new Date(a.created_at).getTime(),
                )
                .map((n) => (
                  <li
                    key={n.id}
                    className="rounded-xl border border-[var(--line)] bg-[var(--surface-elevated)]/60 px-4 py-3"
                  >
                    <div className="flex flex-wrap items-center gap-2 text-[0.65rem] font-semibold uppercase tracking-wide text-[var(--muted)]">
                      <span>{n.note_type}</span>
                      <span>·</span>
                      <span>
                        {new Date(n.created_at).toLocaleString(undefined, {
                          dateStyle: "medium",
                          timeStyle: "short",
                        })}
                      </span>
                      {n.recorded_by_display ? (
                        <>
                          <span>·</span>
                          <span>{n.recorded_by_display}</span>
                        </>
                      ) : null}
                    </div>
                    <p className="mt-2 whitespace-pre-wrap text-sm leading-relaxed text-[var(--ink)]">
                      {n.note_text}
                    </p>
                  </li>
                ))}
            </ul>
          )}
        </CardBody>
      </Card>
    </div>
  );
}
