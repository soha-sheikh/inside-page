"use client";

import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { gatewayJson, gatewayMutate } from "@/lib/client-fetch";
import { formatMinorUnits } from "@/lib/format-currency";
import type {
  CareUnit,
  DischargeSummary,
  LabOrder,
  Patient,
  PatientEncounter,
} from "@/types/api";
import { useWorkspace } from "@/context/workspace-context";
import { useDebouncedValue } from "@/hooks/use-debounced-value";
import { PageHeader } from "@/components/app/page-header";
import { Card, CardBody, CardHeader } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { SelectField } from "@/components/ui/select-field";

export default function ClinicalPage() {
  const ws = useWorkspace();
  const qc = useQueryClient();
  const router = useRouter();
  const hid = ws.hospitalId;
  const [patientId, setPatientId] = useState("");
  const [patientQuery, setPatientQuery] = useState("");
  const [selectedPatient, setSelectedPatient] = useState<Patient | null>(
    null,
  );
  const debouncedPatientQuery = useDebouncedValue(patientQuery.trim(), 350);
  const [notes, setNotes] = useState("");
  const [labResult, setLabResult] = useState("");
  const [labTarget, setLabTarget] = useState("");
  const [careUnitId, setCareUnitId] = useState("");
  const [busy, setBusy] = useState<string | null>(null);
  const [dischargeModalId, setDischargeModalId] = useState<string | null>(null);
  const [dischargeClinicalNotes, setDischargeClinicalNotes] = useState("");

  const patients = useQuery({
    queryKey: ["patients", hid, debouncedPatientQuery],
    enabled: !!hid,
    queryFn: () => {
      const q = encodeURIComponent(debouncedPatientQuery);
      const suffix = debouncedPatientQuery ? `&q=${q}` : "";
      return gatewayJson<Patient[]>(
        `v1/hospitals/${hid}/patients?limit=50${suffix}`,
      );
    },
  });

  useEffect(() => {
    setPatientId("");
    setPatientQuery("");
    setSelectedPatient(null);
  }, [hid]);

  const encounters = useQuery({
    queryKey: ["encounters", hid, patientId],
    enabled: !!hid && !!patientId,
    queryFn: () =>
      gatewayJson<PatientEncounter[]>(
        `v1/hospitals/${hid}/patients/${patientId}/encounters`,
      ),
  });

  const dischargePreview = useQuery({
    queryKey: ["discharge-summary", hid, dischargeModalId],
    enabled: !!hid && !!dischargeModalId,
    queryFn: () =>
      gatewayJson<DischargeSummary>(
        `v1/hospitals/${hid}/encounters/${dischargeModalId}/discharge-summary`,
      ),
  });

  const careUnits = useQuery({
    queryKey: ["care-units", hid],
    enabled: !!hid,
    queryFn: () => gatewayJson<CareUnit[]>(`v1/hospitals/${hid}/care-units`),
  });

  const labs = useQuery({
    queryKey: ["labs", hid, patientId],
    enabled: !!hid && !!patientId,
    queryFn: () =>
      gatewayJson<LabOrder[]>(
        `v1/hospitals/${hid}/patients/${patientId}/lab-orders`,
      ),
  });

  const careUnitOptions =
    careUnits.data?.map((u) => ({
      value: u.id,
      label: `${u.code} — ${u.name} (${u.unit_type})`,
    })) ?? [];

  const labOptions =
    labs.data
      ?.filter((l) => l.status !== "completed")
      .map((l) => ({
        value: l.id,
        label: `${l.test_name} (${l.status})`,
      })) ?? [];

  async function admit() {
    if (!hid || !patientId) return;
    setBusy("admit");
    try {
      await gatewayJson<PatientEncounter>(
        `v1/hospitals/${hid}/patients/${patientId}/encounters`,
        {
          method: "POST",
          body: JSON.stringify({
            clinical_notes: notes || undefined,
            care_unit_id: careUnitId || undefined,
          }),
        },
      );
      setNotes("");
      await qc.invalidateQueries({ queryKey: ["encounters", hid, patientId] });
    } finally {
      setBusy(null);
    }
  }

  async function confirmDischarge() {
    if (!hid || !dischargeModalId) return;
    const encounterId = dischargeModalId;
    setBusy(`dc-${encounterId}`);
    try {
      await gatewayMutate(
        `v1/hospitals/${hid}/encounters/${encounterId}/discharge`,
        {
          method: "POST",
          body: JSON.stringify({
            clinical_notes: dischargeClinicalNotes.trim() || undefined,
          }),
        },
      );
      setDischargeModalId(null);
      setDischargeClinicalNotes("");
      await qc.invalidateQueries({ queryKey: ["encounters", hid, patientId] });
      await qc.invalidateQueries({ queryKey: ["bed-occupancy", hid] });
      await qc.invalidateQueries({ queryKey: ["beds-board", hid] });
      await qc.invalidateQueries({ queryKey: ["ot-utilization", hid] });
      router.push(
        `/app/hospitals/${hid}/encounters/${encounterId}/discharge-summary`,
      );
    } finally {
      setBusy(null);
    }
  }

  async function saveLabResult() {
    if (!hid || !labTarget || !labResult.trim()) return;
    setBusy("lab");
    try {
      await gatewayMutate(
        `v1/hospitals/${hid}/lab-orders/${labTarget}/result`,
        {
          method: "PATCH",
          body: JSON.stringify({ result_text: labResult }),
        },
      );
      setLabResult("");
      setLabTarget("");
      await qc.invalidateQueries({ queryKey: ["labs", hid, patientId] });
    } finally {
      setBusy(null);
    }
  }

  if (!hid) {
    return (
      <p className="text-sm text-zinc-500">
        Choose a facility in the workspace bar to use clinical tools.
      </p>
    );
  }

  const dischargeData = dischargePreview.data;
  const latestVitals = dischargeData?.vitals.slice(0, 3) ?? [];
  const pendingLabs =
    dischargeData?.lab_orders.filter((lab) => lab.status !== "completed") ?? [];
  const activeMeds =
    dischargeData?.pharmacy_orders.filter(
      (order) => order.status !== "dispensed" && order.status !== "cancelled",
    ) ?? [];
  const unsettledBills =
    dischargeData?.bills.filter((bill) => bill.status !== "paid") ?? [];
  const unsettledBillTotal = unsettledBills.reduce(
    (sum, bill) => sum + bill.total_cents,
    0,
  );

  return (
    <div className="space-y-8">
      <PageHeader
        eyebrow="Clinical workspace"
        title="Encounters & diagnostics"
        description="Encounters and laboratory orders for the selected facility."
        actions={
          patientId ? (
            <div className="flex flex-wrap gap-2">
              <Button
                variant="outline"
                onClick={() =>
                  router.push(
                    `/app/hospitals/${hid}/patients/${patientId}`,
                  )
                }
              >
                Open patient records
              </Button>
              <Button
                variant="ghost"
                onClick={() => router.push("/app/census")}
              >
                Bed census
              </Button>
            </div>
          ) : undefined
        }
      />

      <Card>
        <CardHeader>
          <h2 className="text-sm font-semibold">Patient context</h2>
        </CardHeader>
        <CardBody className="space-y-4">
          <div>
            <label className="mb-1.5 block text-xs font-medium text-zinc-600">
              Find patient
            </label>
            <p className="mb-2 text-xs text-zinc-500">
              Search by name, phone, MRN, or email. Pick a row to load encounters
              and labs.
            </p>
            <Input
              value={patientQuery}
              onChange={(e) => setPatientQuery(e.target.value)}
              placeholder="e.g. Sharma, 98765, DEMO-, or name@hospital.org"
              disabled={!!patientId}
              autoComplete="off"
            />
          </div>
          {patientId && selectedPatient ? (
            <div className="surface-highlight flex flex-col gap-2">
              <div>
                <p className="font-medium text-zinc-900">
                  {selectedPatient.display_name}
                </p>
                <p className="mt-0.5 text-xs text-zinc-600">
                  {[
                    selectedPatient.phone_norm
                      ? `Phone ${selectedPatient.phone_norm}`
                      : null,
                    selectedPatient.external_registration_no
                      ? `MRN ${selectedPatient.external_registration_no}`
                      : null,
                    selectedPatient.contact_email
                      ? selectedPatient.contact_email
                      : null,
                  ]
                    .filter(Boolean)
                    .join(" · ") || "No phone / MRN / email on file"}
                </p>
              </div>
              <Button
                type="button"
                variant="secondary"
                className="self-start"
                onClick={() => {
                  setPatientId("");
                  setSelectedPatient(null);
                  setPatientQuery("");
                }}
              >
                Change patient
              </Button>
            </div>
          ) : (
            <div className="max-h-64 overflow-y-auto rounded-lg border border-zinc-200/90">
              {patients.isFetching ? (
                <p className="px-3 py-4 text-sm text-zinc-500">Searching…</p>
              ) : patients.error ? (
                <p className="px-3 py-4 text-sm text-red-600">
                  {String(patients.error)}
                </p>
              ) : !patients.data?.length ? (
                <p className="px-3 py-4 text-sm text-zinc-500">
                  {debouncedPatientQuery
                    ? "No patients match this search."
                    : "No patients at this facility yet."}
                </p>
              ) : (
                <ul className="divide-y divide-zinc-100">
                  {patients.data.map((p) => (
                    <li key={p.id}>
                      <button
                        type="button"
                        className="w-full px-3 py-2.5 text-left text-sm transition hover:bg-zinc-50"
                        onClick={() => {
                          setPatientId(p.id);
                          setSelectedPatient(p);
                          setPatientQuery("");
                        }}
                      >
                        <span className="font-medium text-zinc-900">
                          {p.display_name}
                        </span>
                        <span className="mt-0.5 block text-xs text-zinc-500">
                          {[
                            p.phone_norm ? `Phone ${p.phone_norm}` : null,
                            p.external_registration_no
                              ? `MRN ${p.external_registration_no}`
                              : null,
                            p.contact_email ? p.contact_email : null,
                          ]
                            .filter(Boolean)
                            .join(" · ") || "—"}
                        </span>
                      </button>
                    </li>
                  ))}
                </ul>
              )}
            </div>
          )}
        </CardBody>
      </Card>

      {patientId ? (
        <>
          <Card>
            <CardHeader>
              <h2 className="text-sm font-semibold">Encounters</h2>
            </CardHeader>
            <CardBody className="space-y-4">
              <div className="flex flex-col gap-3 sm:flex-row sm:items-end">
                <div className="min-w-0 flex-1">
                  <label className="mb-1.5 block text-xs font-medium text-zinc-600">
                    Clinical note (optional)
                  </label>
                  <Input
                    value={notes}
                    onChange={(e) => setNotes(e.target.value)}
                    placeholder="Reason for visit or handover"
                  />
                </div>
                <Button
                  type="button"
                  onClick={() => void admit()}
                  disabled={busy === "admit"}
                >
                  {busy === "admit" ? "Opening…" : "Open encounter"}
                </Button>
              </div>
              <SelectField
                label="Initial placement (optional)"
                hint="Ward, ICU, or OT — logged as first ADT movement"
                options={careUnitOptions}
                value={careUnitId}
                onChange={(e) => setCareUnitId(e.target.value)}
                placeholder="Unassigned until transfer…"
              />
              <ul className="divide-y divide-zinc-100">
                {encounters.data?.map((e) => (
                  <li
                    key={e.id}
                    className="flex flex-col gap-2 py-3 sm:flex-row sm:items-center sm:justify-between"
                  >
                    <div>
                      <p className="text-sm text-zinc-800">
                        {e.discharged_at
                          ? "Closed episode"
                          : "Active episode"}
                      </p>
                      <p className="text-xs text-zinc-500">
                        {new Date(e.admitted_at).toLocaleString()}
                        {e.discharged_at
                          ? ` → ${new Date(e.discharged_at).toLocaleString()}`
                          : ""}
                      </p>
                      {!e.discharged_at &&
                      (e.current_care_unit_code || e.current_care_unit_name) ? (
                        <p className="mt-1 text-xs text-[var(--accent)]">
                          {e.current_care_unit_code}
                          {e.current_care_unit_name
                            ? ` · ${e.current_care_unit_name}`
                            : ""}
                          {e.current_bed_number
                            ? ` · Bed ${e.current_bed_number}`
                            : ""}
                        </p>
                      ) : null}
                    </div>
                    <div className="flex shrink-0 flex-wrap gap-2 sm:w-auto">
                      {e.discharged_at ? (
                        <Link
                          href={`/app/hospitals/${hid}/encounters/${e.id}/discharge-summary`}
                          className="inline-flex items-center justify-center rounded-lg border border-zinc-200 bg-white px-4 py-2.5 text-sm font-medium text-zinc-800 shadow-sm transition hover:bg-zinc-50"
                        >
                          Final document
                        </Link>
                      ) : (
                        <Button
                          type="button"
                          variant="secondary"
                          className="shrink-0 sm:w-auto"
                          disabled={busy === `dc-${e.id}`}
                          onClick={() => {
                            setDischargeClinicalNotes("");
                            setDischargeModalId(e.id);
                          }}
                        >
                          Discharge…
                        </Button>
                      )}
                    </div>
                  </li>
                ))}
              </ul>
            </CardBody>
          </Card>

          <Card>
            <CardHeader>
              <h2 className="text-sm font-semibold">Laboratory</h2>
            </CardHeader>
            <CardBody className="space-y-4">
              <SelectField
                label="Order"
                options={labOptions}
                value={labTarget}
                onChange={(e) => setLabTarget(e.target.value)}
                placeholder="Select an open order…"
              />
              <div>
                <label className="mb-1.5 block text-xs font-medium text-zinc-600">
                  Result narrative
                </label>
                <textarea
                  value={labResult}
                  onChange={(e) => setLabResult(e.target.value)}
                  rows={3}
                  className="input-field"
                  placeholder="Findings for the authorised clinician…"
                />
              </div>
              <Button
                type="button"
                variant="secondary"
                disabled={!labTarget || !labResult.trim() || busy === "lab"}
                onClick={() => void saveLabResult()}
              >
                {busy === "lab" ? "Saving…" : "Record result"}
              </Button>
              <ul className="divide-y divide-zinc-100 text-sm">
                {labs.data?.map((l) => (
                  <li key={l.id} className="py-2">
                    <span className="font-medium">{l.test_name}</span>
                    <span className="ml-2 text-zinc-500">{l.status}</span>
                  </li>
                ))}
              </ul>
            </CardBody>
          </Card>
        </>
      ) : null}

      {dischargeModalId ? (
        <div
          className="fixed inset-0 z-50 flex items-end justify-center bg-black/45 p-4 sm:items-center"
          role="dialog"
          aria-modal="true"
          aria-labelledby="discharge-dialog-title"
        >
          <div className="max-h-[90vh] w-full max-w-lg overflow-y-auto rounded-2xl border border-zinc-200 bg-white p-6 shadow-xl">
            <h2
              id="discharge-dialog-title"
              className="text-lg font-semibold text-zinc-900"
            >
              Discharge review
            </h2>
            <p className="mt-1 text-sm text-zinc-500">
              Snapshot for this admission (vitals, orders, movement, billing).
              Add a closing note, then confirm to close the episode and free any
              assigned bed.
            </p>
            {dischargePreview.isLoading ? (
              <p className="mt-4 text-sm text-zinc-500">Loading summary…</p>
            ) : dischargePreview.error ? (
              <p className="mt-4 text-sm text-red-600">
                {String(dischargePreview.error)}
              </p>
            ) : dischargeData ? (
              <div className="mt-4 space-y-4">
                <div className="rounded-lg border border-zinc-100 bg-zinc-50/80 p-3 text-sm">
                  <p className="font-medium text-zinc-900">
                    {dischargeData.patient.display_name}
                  </p>
                  <p className="mt-1 text-xs text-zinc-500">
                    {[
                      dischargeData.patient.external_registration_no
                        ? `MRN ${dischargeData.patient.external_registration_no}`
                        : null,
                      dischargeData.encounter.admission_type
                        ? `Admission ${dischargeData.encounter.admission_type}`
                        : null,
                      dischargeData.encounter.current_care_unit_code
                        ? `${dischargeData.encounter.current_care_unit_code}${
                            dischargeData.encounter.current_bed_number
                              ? ` · Bed ${dischargeData.encounter.current_bed_number}`
                              : ""
                          }`
                        : null,
                    ]
                      .filter(Boolean)
                      .join(" · ")}
                  </p>
                </div>

                {pendingLabs.length || activeMeds.length || unsettledBills.length ? (
                  <div className="rounded-lg border border-amber-200/80 bg-amber-50/90 p-3 text-sm text-amber-950">
                    <p className="font-medium">Discharge attention points</p>
                    <ul className="mt-2 space-y-1 text-amber-900/85">
                      {pendingLabs.length ? (
                        <li>{pendingLabs.length} lab order(s) still unresolved.</li>
                      ) : null}
                      {activeMeds.length ? (
                        <li>
                          {activeMeds.length} medication order(s) not yet dispensed or
                          cancelled.
                        </li>
                      ) : null}
                      {unsettledBills.length ? (
                        <li>
                          {unsettledBills.length} bill(s) still open for{" "}
                          {formatMinorUnits(unsettledBillTotal)}.
                        </li>
                      ) : null}
                    </ul>
                  </div>
                ) : null}

                <div className="grid gap-3 sm:grid-cols-2">
                  <div className="rounded-lg border border-zinc-100 p-3 text-sm">
                    <p className="text-xs font-semibold uppercase tracking-wide text-zinc-500">
                      Latest vitals
                    </p>
                    {latestVitals.length ? (
                      <ul className="mt-2 space-y-2">
                        {latestVitals.map((vital) => (
                          <li key={vital.id} className="rounded border border-zinc-100 bg-zinc-50/80 px-2 py-2">
                            <p className="text-xs text-zinc-500">
                              {new Date(vital.recorded_at).toLocaleString()}
                            </p>
                            <p className="mt-1 text-zinc-800">
                              {[
                                vital.temperature_c != null
                                  ? `${vital.temperature_c} C`
                                  : null,
                                vital.pulse_bpm != null
                                  ? `Pulse ${vital.pulse_bpm}`
                                  : null,
                                vital.bp_systolic != null &&
                                vital.bp_diastolic != null
                                  ? `BP ${vital.bp_systolic}/${vital.bp_diastolic}`
                                  : null,
                                vital.spo2_percent != null
                                  ? `SpO2 ${vital.spo2_percent}%`
                                  : null,
                              ]
                                .filter(Boolean)
                                .join(" · ")}
                            </p>
                            {vital.notes ? (
                              <p className="mt-1 text-xs text-zinc-500">
                                {vital.notes}
                              </p>
                            ) : null}
                          </li>
                        ))}
                      </ul>
                    ) : (
                      <p className="mt-2 text-zinc-500">No vitals captured.</p>
                    )}
                  </div>

                  <div className="rounded-lg border border-zinc-100 p-3 text-sm">
                    <p className="text-xs font-semibold uppercase tracking-wide text-zinc-500">
                      Transfer history
                    </p>
                    {dischargeData.location_events.length ? (
                      <ul className="mt-2 space-y-2">
                        {dischargeData.location_events.map((event) => (
                          <li key={event.id} className="rounded border border-zinc-100 bg-zinc-50/80 px-2 py-2">
                            <p className="text-zinc-800">
                              {event.from_care_unit_code ?? "Admission"} →{" "}
                              {event.to_care_unit_code}
                            </p>
                            <p className="mt-1 text-xs text-zinc-500">
                              {new Date(event.occurred_at).toLocaleString()}
                              {event.note ? ` · ${event.note}` : ""}
                            </p>
                          </li>
                        ))}
                      </ul>
                    ) : (
                      <p className="mt-2 text-zinc-500">
                        No transfer events recorded.
                      </p>
                    )}
                  </div>
                </div>

                <div className="grid gap-3 sm:grid-cols-3">
                  <div className="rounded-lg border border-zinc-100 p-3 text-sm">
                    <p className="text-xs font-semibold uppercase tracking-wide text-zinc-500">
                      Lab orders
                    </p>
                    <ul className="mt-2 space-y-1.5">
                      {dischargeData.lab_orders.length ? (
                        dischargeData.lab_orders.map((lab) => (
                          <li key={lab.id} className="text-zinc-700">
                            {lab.test_name}{" "}
                            <span className="text-zinc-500">({lab.status})</span>
                          </li>
                        ))
                      ) : (
                        <li className="text-zinc-500">No lab orders linked.</li>
                      )}
                    </ul>
                  </div>
                  <div className="rounded-lg border border-zinc-100 p-3 text-sm">
                    <p className="text-xs font-semibold uppercase tracking-wide text-zinc-500">
                      Medications
                    </p>
                    <ul className="mt-2 space-y-1.5">
                      {dischargeData.pharmacy_orders.length ? (
                        dischargeData.pharmacy_orders.map((order) => (
                          <li
                            key={order.id}
                            className="text-zinc-700"
                          >
                            {order.drug_name}{" "}
                            <span className="text-zinc-500">
                              ({order.status})
                            </span>
                          </li>
                        ))
                      ) : (
                        <li className="text-zinc-500">No medication orders linked.</li>
                      )}
                    </ul>
                  </div>
                  <div className="rounded-lg border border-zinc-100 p-3 text-sm">
                    <p className="text-xs font-semibold uppercase tracking-wide text-zinc-500">
                      Billing
                    </p>
                    <ul className="mt-2 space-y-1.5">
                      {dischargeData.bills.length ? (
                        dischargeData.bills.map((bill) => (
                          <li key={bill.id} className="text-zinc-700">
                            {bill.bill_no} · {formatMinorUnits(bill.total_cents)}{" "}
                            <span className="text-zinc-500">
                              ({bill.status})
                            </span>
                          </li>
                        ))
                      ) : (
                        <li className="text-zinc-500">No bills linked to this stay.</li>
                      )}
                    </ul>
                  </div>
                </div>
              </div>
            ) : null}
            <div className="mt-4">
              <label className="mb-1.5 block text-xs font-medium text-zinc-600">
                Discharge / closing note
              </label>
              <textarea
                value={dischargeClinicalNotes}
                onChange={(e) => setDischargeClinicalNotes(e.target.value)}
                rows={3}
                className="input-field"
                placeholder="Condition on discharge, follow-up, or handover…"
              />
            </div>
            <div className="mt-6 flex flex-wrap justify-end gap-2">
              {hid && dischargeModalId ? (
                <Link
                  href={`/app/hospitals/${hid}/encounters/${dischargeModalId}/discharge-summary`}
                  className="inline-flex items-center justify-center rounded-lg px-4 py-2.5 text-sm font-medium text-zinc-700 transition hover:bg-zinc-100"
                >
                  Open full document
                </Link>
              ) : null}
              <Button
                type="button"
                variant="secondary"
                disabled={!!busy}
                onClick={() => {
                  setDischargeModalId(null);
                  setDischargeClinicalNotes("");
                }}
              >
                Cancel
              </Button>
              <Button
                type="button"
                disabled={!dischargeModalId || !!busy}
                onClick={() => void confirmDischarge()}
              >
                {busy?.startsWith("dc-") ? "Closing…" : "Confirm discharge"}
              </Button>
            </div>
          </div>
        </div>
      ) : null}
    </div>
  );
}
