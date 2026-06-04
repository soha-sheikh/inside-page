"use client";

import { useQuery, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { useParams } from "next/navigation";
import { useMemo, useState } from "react";
import { gatewayJson, gatewayMutate } from "@/lib/client-fetch";
import type {
  EncounterLocationEvent,
  LabOrder,
  Patient,
  PatientBillHeader,
  PatientEncounter,
  PharmacyOrder,
  ServiceCatalogItem,
} from "@/types/api";
import { PatientRecordHeader } from "@/components/app/patient-record-header";
import { Card, CardBody, CardHeader } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { SelectField } from "@/components/ui/select-field";

export default function PatientDetailPage() {
  const { hospitalId, patientId } = useParams<{
    hospitalId: string;
    patientId: string;
  }>();
  const qc = useQueryClient();
  const [drugName, setDrugName] = useState("");
  const [drugBusy, setDrugBusy] = useState(false);
  const [expandedEncounterId, setExpandedEncounterId] = useState<string | null>(
    null,
  );
  const [labCatalogId, setLabCatalogId] = useState("");
  const [labEncounterId, setLabEncounterId] = useState("");
  const [labBusy, setLabBusy] = useState(false);
  const [labErr, setLabErr] = useState<string | null>(null);
  const [labFreeCode, setLabFreeCode] = useState("");
  const [labFreeName, setLabFreeName] = useState("");
  const [labFreeBusy, setLabFreeBusy] = useState(false);
  const [rxCatalogId, setRxCatalogId] = useState("");
  const [rxQty, setRxQty] = useState("1");
  const [rxEncounterId, setRxEncounterId] = useState("");
  const [rxBusy, setRxBusy] = useState(false);

  const patient = useQuery({
    queryKey: ["patient", hospitalId, patientId],
    queryFn: () =>
      gatewayJson<Patient>(
        `v1/hospitals/${hospitalId}/patients/${patientId}`,
      ),
  });

  const encounters = useQuery({
    queryKey: ["encounters", hospitalId, patientId],
    queryFn: () =>
      gatewayJson<PatientEncounter[]>(
        `v1/hospitals/${hospitalId}/patients/${patientId}/encounters`,
      ),
  });

  const locationEvents = useQuery({
    queryKey: ["location-events", hospitalId, expandedEncounterId],
    enabled: !!hospitalId && !!expandedEncounterId,
    queryFn: () =>
      gatewayJson<EncounterLocationEvent[]>(
        `v1/hospitals/${hospitalId}/encounters/${expandedEncounterId}/location-events`,
      ),
  });

  const labCatalog = useQuery({
    queryKey: ["service-catalog", hospitalId, "lab", patientId],
    enabled: !!hospitalId && !!patientId,
    queryFn: () =>
      gatewayJson<ServiceCatalogItem[]>(
        `v1/hospitals/${hospitalId}/service-catalog?catalog_kind=lab&patient_id=${encodeURIComponent(patientId)}`,
      ),
  });

  const medicineCatalog = useQuery({
    queryKey: ["service-catalog", hospitalId, "medicine", patientId],
    enabled: !!hospitalId && !!patientId,
    queryFn: () =>
      gatewayJson<ServiceCatalogItem[]>(
        `v1/hospitals/${hospitalId}/service-catalog?catalog_kind=medicine&patient_id=${encodeURIComponent(patientId)}`,
      ),
  });

  const labs = useQuery({
    queryKey: ["labs", hospitalId, patientId],
    queryFn: () =>
      gatewayJson<LabOrder[]>(
        `v1/hospitals/${hospitalId}/patients/${patientId}/lab-orders`,
      ),
  });

  const bills = useQuery({
    queryKey: ["patient-bills", hospitalId, patientId],
    queryFn: () =>
      gatewayJson<PatientBillHeader[]>(
        `v1/hospitals/${hospitalId}/patients/${patientId}/bills`,
      ),
  });

  const pharmacy = useQuery({
    queryKey: ["pharmacy-patient", hospitalId, patientId],
    queryFn: () =>
      gatewayJson<PharmacyOrder[]>(
        `v1/hospitals/${hospitalId}/patients/${patientId}/pharmacy-orders`,
      ),
  });

  const labOptions = useMemo(
    () =>
      labCatalog.data?.map((x) => ({
        value: x.id,
        label: `${x.code} — ${x.name} (stock ${x.stock_on_hand ?? "—"})`,
      })) ?? [],
    [labCatalog.data],
  );

  const rxOptions = useMemo(
    () =>
      medicineCatalog.data?.map((x) => ({
        value: x.id,
        label: `${x.code} — ${x.name} (stock ${x.stock_on_hand ?? "—"})`,
      })) ?? [],
    [medicineCatalog.data],
  );

  const encounterOptions = useMemo(
    () =>
      encounters.data?.map((e) => ({
        value: e.id,
        label: `${e.id.slice(0, 8)}… ${e.discharged_at ? "(closed)" : "(open)"}`,
      })) ?? [],
    [encounters.data],
  );

  async function addDrug() {
    if (!drugName.trim()) return;
    setDrugBusy(true);
    try {
      await gatewayMutate(
        `v1/hospitals/${hospitalId}/patients/${patientId}/pharmacy-orders`,
        {
          method: "POST",
          body: JSON.stringify({ drug_name: drugName.trim() }),
        },
      );
      setDrugName("");
      await qc.invalidateQueries({
        queryKey: ["pharmacy-patient", hospitalId, patientId],
      });
      await qc.invalidateQueries({
        queryKey: ["pharmacy-queue", hospitalId],
      });
    } finally {
      setDrugBusy(false);
    }
  }

  async function placeLabFromCatalog() {
    if (!labCatalogId) return;
    setLabErr(null);
    setLabBusy(true);
    try {
      const body: Record<string, string> = {
        service_catalog_id: labCatalogId,
      };
      if (labEncounterId) body.encounter_id = labEncounterId;
      await gatewayJson<LabOrder>(
        `v1/hospitals/${hospitalId}/patients/${patientId}/lab-orders`,
        { method: "POST", body: JSON.stringify(body) },
      );
      setLabCatalogId("");
      await qc.invalidateQueries({ queryKey: ["labs", hospitalId, patientId] });
    } catch (e: unknown) {
      setLabErr(e instanceof Error ? e.message : "Lab order failed");
    } finally {
      setLabBusy(false);
    }
  }

  async function placeLabFreeText() {
    const code = labFreeCode.trim();
    const name = labFreeName.trim();
    if (!code || !name) return;
    setLabErr(null);
    setLabFreeBusy(true);
    try {
      const body: Record<string, string> = {
        test_code: code,
        test_name: name,
      };
      if (labEncounterId) body.encounter_id = labEncounterId;
      await gatewayJson<LabOrder>(
        `v1/hospitals/${hospitalId}/patients/${patientId}/lab-orders`,
        { method: "POST", body: JSON.stringify(body) },
      );
      setLabFreeCode("");
      setLabFreeName("");
      await qc.invalidateQueries({ queryKey: ["labs", hospitalId, patientId] });
    } catch (e: unknown) {
      setLabErr(e instanceof Error ? e.message : "Lab order failed");
    } finally {
      setLabFreeBusy(false);
    }
  }

  async function placeRxFromCatalog() {
    if (!rxCatalogId) return;
    const q = Number(rxQty) || 1;
    setRxBusy(true);
    try {
      const body: Record<string, string | number> = {
        service_catalog_id: rxCatalogId,
        quantity_ordered: q,
      };
      if (rxEncounterId) body.encounter_id = rxEncounterId;
      await gatewayJson<PharmacyOrder>(
        `v1/hospitals/${hospitalId}/patients/${patientId}/pharmacy-orders`,
        { method: "POST", body: JSON.stringify(body) },
      );
      setRxCatalogId("");
      setRxQty("1");
      await qc.invalidateQueries({
        queryKey: ["pharmacy-patient", hospitalId, patientId],
      });
      await qc.invalidateQueries({
        queryKey: ["pharmacy-queue", hospitalId],
      });
      await qc.invalidateQueries({
        queryKey: ["service-catalog", hospitalId, "medicine", patientId],
      });
    } finally {
      setRxBusy(false);
    }
  }

  if (patient.isLoading) {
    return <p className="text-sm text-zinc-500">Loading patient…</p>;
  }
  if (patient.error || !patient.data) {
    return (
      <p className="text-sm text-red-600">
        {patient.error ? String(patient.error) : "Not found"}
      </p>
    );
  }

  const p = patient.data;

  const patientMeta = [
    p.gender,
    p.date_of_birth ? `DOB ${p.date_of_birth.slice(0, 10)}` : null,
    p.phone_norm,
    p.external_registration_no ? `MRN ${p.external_registration_no}` : null,
  ]
    .filter(Boolean)
    .join(" · ");

  return (
    <div className="space-y-8">
      <PatientRecordHeader
        name={p.display_name}
        meta={patientMeta || p.id}
        backHref={`/app/hospitals/${hospitalId}/patients`}
        backLabel="← Patients"
      />

      <div className="grid gap-6 lg:grid-cols-2 xl:grid-cols-3">
        <Card>
          <CardHeader>
            <h2 className="text-sm font-semibold">Demographics</h2>
          </CardHeader>
          <CardBody>
            <dl className="space-y-2 text-sm">
              <Row k="MRN" v={p.external_registration_no ?? "—"} />
              <Row k="Phone" v={p.phone_norm ?? "—"} />
              <Row k="DOB" v={p.date_of_birth?.slice(0, 10) ?? "—"} />
              <Row k="Gender" v={p.gender ?? "—"} />
              <Row
                k="Location"
                v={
                  [p.city_name, p.state_name, p.country_name]
                    .filter(Boolean)
                    .join(", ") || "—"
                }
              />
            </dl>
          </CardBody>
        </Card>

        <Card>
          <CardHeader>
            <h2 className="text-sm font-semibold">Encounters</h2>
          </CardHeader>
          <CardBody>
            {encounters.isLoading && (
              <p className="text-sm text-zinc-500">Loading…</p>
            )}
            <ul className="space-y-3 text-sm">
              {encounters.data?.map((e) => {
                const open = expandedEncounterId === e.id;
                return (
                  <li
                    key={e.id}
                    className="rounded-lg border border-zinc-100"
                  >
                    <div className="flex flex-wrap items-start justify-between gap-2 px-3 py-2">
                      <div className="min-w-0">
                        <p className="font-mono text-xs text-zinc-500">{e.id}</p>
                        <p className="text-zinc-600">
                          {new Date(e.admitted_at).toLocaleString()}
                          {e.discharged_at
                            ? ` → ${new Date(e.discharged_at).toLocaleString()}`
                            : " · open"}
                        </p>
                        {!e.discharged_at &&
                        (e.current_care_unit_code || e.current_care_unit_name) ? (
                          <p className="mt-1 text-xs text-[var(--accent)]">
                            {e.current_care_unit_code}
                            {e.current_care_unit_name
                              ? ` · ${e.current_care_unit_name}`
                              : ""}
                            {e.current_care_unit_type ? (
                              <span className="text-zinc-500">
                                {" "}
                                ({e.current_care_unit_type})
                              </span>
                            ) : null}
                          </p>
                        ) : null}
                      </div>
                      <div className="flex shrink-0 flex-wrap gap-2">
                        {e.discharged_at ? (
                          <Link
                            href={`/app/hospitals/${hospitalId}/encounters/${e.id}/discharge-summary`}
                            className="inline-flex h-8 items-center justify-center rounded-lg border border-zinc-200 bg-white px-2 text-xs font-medium text-zinc-800 shadow-sm transition hover:bg-zinc-50"
                          >
                            Discharge summary
                          </Link>
                        ) : null}
                        <Button
                          type="button"
                          variant="secondary"
                          className="h-8 shrink-0 px-2 text-xs"
                          onClick={() =>
                            setExpandedEncounterId(open ? null : e.id)
                          }
                        >
                          {open ? "Hide detail" : "Explore episode"}
                        </Button>
                      </div>
                    </div>
                    {open ? (
                      <div className="space-y-4 border-t border-zinc-100 bg-zinc-50/50 px-3 py-3 text-xs">
                        <div>
                          <p className="mb-1 font-semibold text-zinc-700">
                            ADT transfer log
                          </p>
                          {locationEvents.isLoading ? (
                            <p className="text-zinc-500">Loading movements…</p>
                          ) : (
                            <ul className="space-y-1.5">
                              {locationEvents.data?.length ? (
                                locationEvents.data.map((ev) => (
                                  <li
                                    key={ev.id}
                                    className="rounded border border-zinc-200/80 bg-white px-2 py-1.5"
                                  >
                                    <span className="text-zinc-600">
                                      {ev.from_care_unit_code ?? "—"} →{" "}
                                      {ev.to_care_unit_code}
                                    </span>
                                    <span className="ml-2 text-zinc-400">
                                      {new Date(ev.occurred_at).toLocaleString()}
                                    </span>
                                    {ev.note ? (
                                      <span className="ml-2 text-zinc-500">
                                        {ev.note}
                                      </span>
                                    ) : null}
                                  </li>
                                ))
                              ) : (
                                <p className="text-zinc-500">
                                  No transfers recorded for this encounter.
                                </p>
                              )}
                            </ul>
                          )}
                        </div>
                        <div>
                          <p className="mb-1 font-semibold text-zinc-700">
                            Labs on this encounter
                          </p>
                          <ul className="space-y-1">
                            {(labs.data?.filter((l) => l.encounter_id === e.id) ??
                              []).length ? (
                              labs.data
                                ?.filter((l) => l.encounter_id === e.id)
                                .map((l) => (
                                  <li key={l.id} className="text-zinc-600">
                                    {l.test_name}{" "}
                                    <span className="text-zinc-400">
                                      ({l.status})
                                    </span>
                                  </li>
                                ))
                            ) : (
                              <li className="text-zinc-500">None linked.</li>
                            )}
                          </ul>
                        </div>
                        <div>
                          <p className="mb-1 font-semibold text-zinc-700">
                            Pharmacy on this encounter
                          </p>
                          <ul className="space-y-1">
                            {(pharmacy.data?.filter((o) => o.encounter_id === e.id) ??
                              []).length ? (
                              pharmacy.data
                                ?.filter((o) => o.encounter_id === e.id)
                                .map((o) => (
                                  <li key={o.id} className="text-zinc-600">
                                    {o.drug_name}{" "}
                                    <span className="text-zinc-400">
                                      ({o.status})
                                    </span>
                                  </li>
                                ))
                            ) : (
                              <li className="text-zinc-500">None linked.</li>
                            )}
                          </ul>
                        </div>
                      </div>
                    ) : null}
                  </li>
                );
              })}
            </ul>
          </CardBody>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <h2 className="text-sm font-semibold">Order laboratory tests</h2>
        </CardHeader>
        <CardBody className="space-y-4">
          <p className="text-xs text-zinc-500">
            From the charge master when available, or by code and name for ad-hoc
            demo orders. Optionally link an encounter for episode context.
          </p>
          {labCatalog.isError ? (
            <p className="rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-xs text-red-800">
              Could not load lab catalog:{" "}
              {labCatalog.error instanceof Error
                ? labCatalog.error.message
                : String(labCatalog.error)}
            </p>
          ) : null}
          {!labCatalog.isLoading &&
          !labCatalog.isError &&
          labOptions.length === 0 ? (
            <p className="rounded-lg border border-amber-200/80 bg-amber-50/80 px-3 py-2 text-xs text-amber-950">
              No lab rows in the charge master for this hospital (demo panels are
              seeded for the site with code{" "}
              <span className="font-mono">MAIN</span> after migration 000012). Use
              quick order below, switch to that facility, or add lab SKUs under
              Revenue / catalog management.
            </p>
          ) : null}
          {labErr ? (
            <p className="rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-xs text-red-800">
              {labErr}
            </p>
          ) : null}
          <SelectField
            label="Catalog test"
            options={labOptions}
            value={labCatalogId}
            onChange={(e) => {
              setLabCatalogId(e.target.value);
              setLabErr(null);
            }}
            placeholder={
              labCatalog.isLoading
                ? "Loading catalog…"
                : "Select a lab panel or analyte…"
            }
            disabled={labCatalog.isLoading}
          />
          <SelectField
            label="Encounter (optional)"
            options={encounterOptions}
            value={labEncounterId}
            onChange={(e) => {
              setLabEncounterId(e.target.value);
              setLabErr(null);
            }}
            placeholder="Any episode…"
          />
          <Button
            type="button"
            disabled={!labCatalogId || labBusy}
            onClick={() => void placeLabFromCatalog()}
          >
            {labBusy ? "Ordering…" : "Place lab order (catalog)"}
          </Button>

          <div className="border-t border-zinc-100 pt-4">
            <p className="mb-2 text-xs font-medium text-zinc-600">
              Quick order (no catalog row)
            </p>
            <p className="mb-3 text-xs text-zinc-500">
              Uses API fields <span className="font-mono">test_code</span> and{" "}
              <span className="font-mono">test_name</span> — works even when this
              site has no lab charge master yet.
            </p>
            <div className="grid gap-3 sm:grid-cols-2">
              <div>
                <label className="mb-1.5 block text-xs font-medium text-zinc-600">
                  Test code
                </label>
                <Input
                  value={labFreeCode}
                  onChange={(e) => {
                    setLabFreeCode(e.target.value);
                    setLabErr(null);
                  }}
                  placeholder="e.g. LAB-CBC"
                  className="font-mono text-xs"
                />
              </div>
              <div>
                <label className="mb-1.5 block text-xs font-medium text-zinc-600">
                  Test name
                </label>
                <Input
                  value={labFreeName}
                  onChange={(e) => {
                    setLabFreeName(e.target.value);
                    setLabErr(null);
                  }}
                  placeholder="e.g. Complete blood count"
                />
              </div>
            </div>
            <Button
              type="button"
              className="mt-3"
              variant="secondary"
              disabled={
                labFreeBusy ||
                !labFreeCode.trim() ||
                !labFreeName.trim()
              }
              onClick={() => void placeLabFreeText()}
            >
              {labFreeBusy ? "Ordering…" : "Place quick lab order"}
            </Button>
          </div>
        </CardBody>
      </Card>

      <Card>
        <CardHeader>
          <h2 className="text-sm font-semibold">Invoices</h2>
        </CardHeader>
        <CardBody>
          {bills.isLoading ? (
            <p className="text-sm text-zinc-500">Loading…</p>
          ) : bills.data?.length === 0 ? (
            <p className="text-sm text-zinc-500">No bills yet.</p>
          ) : (
            <ul className="space-y-2 text-sm">
              {bills.data?.map((b) => (
                <li key={b.id}>
                  <Link
                    href={`/app/billing?bill=${encodeURIComponent(b.id)}`}
                    className="font-mono text-xs link-accent"
                  >
                    {b.bill_no}
                  </Link>
                  <span className="ml-2 text-zinc-600">
                    {b.status} · {b.total_cents}{" "}
                    {b.issued_at
                      ? `· ${new Date(b.issued_at).toLocaleDateString()}`
                      : ""}
                  </span>
                  <span className="ml-2 font-mono text-[0.65rem] text-zinc-400">
                    {b.id}
                  </span>
                </li>
              ))}
            </ul>
          )}
          <p className="mt-3 text-xs text-zinc-500">
            Open{" "}
            <Link href="/app/billing" className="link-accent">
              Revenue
            </Link>{" "}
            for issue and settlement.
          </p>
        </CardBody>
      </Card>

      <Card>
        <CardHeader>
          <h2 className="text-sm font-semibold">Pharmacy</h2>
        </CardHeader>
        <CardBody className="space-y-6">
          <div className="space-y-3">
            <p className="text-xs font-medium text-zinc-600">
              Formulary (catalog) — stock decrements on dispensary “dispense”
            </p>
            <div className="grid gap-3 sm:grid-cols-2">
              <SelectField
                label="Medicine"
                options={rxOptions}
                value={rxCatalogId}
                onChange={(e) => setRxCatalogId(e.target.value)}
                placeholder="Select formulary item…"
              />
              <div>
                <label className="mb-1.5 block text-xs font-medium text-zinc-600">
                  Quantity
                </label>
                <Input
                  value={rxQty}
                  onChange={(e) => setRxQty(e.target.value)}
                  className="font-mono text-sm"
                />
              </div>
            </div>
            <SelectField
              label="Encounter (optional)"
              options={encounterOptions}
              value={rxEncounterId}
              onChange={(e) => setRxEncounterId(e.target.value)}
              placeholder="Link to episode…"
            />
            <Button
              type="button"
              disabled={!rxCatalogId || rxBusy}
              onClick={() => void placeRxFromCatalog()}
            >
              {rxBusy ? "Ordering…" : "Order from formulary"}
            </Button>
          </div>

          <div className="border-t border-zinc-100 pt-4">
            <p className="mb-2 text-xs font-medium text-zinc-600">
              Free-text order
            </p>
            <div className="flex flex-col gap-2 sm:flex-row sm:items-end">
              <div className="min-w-0 flex-1">
                <Input
                  value={drugName}
                  onChange={(e) => setDrugName(e.target.value)}
                  placeholder="e.g. Ceftriaxone 1g IV (not in catalog)"
                />
              </div>
              <Button
                type="button"
                variant="secondary"
                disabled={drugBusy || !drugName.trim()}
                onClick={() => void addDrug()}
              >
                {drugBusy ? "Ordering…" : "Place order"}
              </Button>
            </div>
          </div>

          {pharmacy.isLoading ? (
            <p className="text-sm text-zinc-500">Loading…</p>
          ) : (
            <ul className="divide-y divide-zinc-100 text-sm">
              {pharmacy.data?.map((o) => (
                <li key={o.id} className="py-2">
                  <span className="font-medium">{o.drug_name}</span>
                  <span className="ml-2 text-zinc-500">
                    {o.quantity_ordered} {o.unit} · {o.status}
                  </span>
                  {o.encounter_id ? (
                    <span className="ml-2 font-mono text-[0.65rem] text-zinc-400">
                      enc {o.encounter_id.slice(0, 8)}…
                    </span>
                  ) : null}
                </li>
              ))}
            </ul>
          )}
        </CardBody>
      </Card>

      <Card>
        <CardHeader>
          <h2 className="text-sm font-semibold">Lab orders</h2>
        </CardHeader>
        <CardBody>
          {labs.isLoading && <p className="text-sm text-zinc-500">Loading…</p>}
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead className="text-xs uppercase text-zinc-500">
                <tr>
                  <th className="py-2">Test</th>
                  <th className="py-2">Encounter</th>
                  <th className="py-2">Status</th>
                  <th className="py-2">Result</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-zinc-100">
                {labs.data?.map((l) => (
                  <tr key={l.id}>
                    <td className="py-2">
                      <span className="font-medium">{l.test_name}</span>
                      <span className="ml-2 font-mono text-xs text-zinc-400">
                        {l.test_code}
                      </span>
                    </td>
                    <td className="py-2 font-mono text-xs text-zinc-500">
                      {l.encounter_id
                        ? `${l.encounter_id.slice(0, 8)}…`
                        : "—"}
                    </td>
                    <td className="py-2 text-zinc-600">{l.status}</td>
                    <td className="max-w-md truncate py-2 text-zinc-500">
                      {l.result_text ?? "—"}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </CardBody>
      </Card>
    </div>
  );
}

function Row({ k, v }: { k: string; v: string }) {
  return (
    <div className="flex justify-between gap-4">
      <dt className="text-zinc-500">{k}</dt>
      <dd className="text-right text-zinc-900">{v}</dd>
    </div>
  );
}
