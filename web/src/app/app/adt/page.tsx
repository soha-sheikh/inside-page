"use client";

import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useMemo, useState } from "react";
import Link from "next/link";
import { gatewayJson, gatewayMutate } from "@/lib/client-fetch";
import type {
  CareUnit,
  EncounterLocationEvent,
  Patient,
  PatientEncounter,
} from "@/types/api";
import { useWorkspace } from "@/context/workspace-context";
import { PatientSearchField } from "@/components/app/patient-search-field";
import { Card, CardBody, CardHeader } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { SelectField } from "@/components/ui/select-field";

export default function ADTPage() {
  const ws = useWorkspace();
  const hid = ws.hospitalId;
  const qc = useQueryClient();
  const [selectedPatient, setSelectedPatient] = useState<Patient | null>(null);
  const [encounterId, setEncounterId] = useState("");
  const [toUnitId, setToUnitId] = useState("");
  const [transferNote, setTransferNote] = useState("");
  const [newType, setNewType] = useState("ward");
  const [newName, setNewName] = useState("");
  const [newCode, setNewCode] = useState("");
  const [newBeds, setNewBeds] = useState("");
  const [msg, setMsg] = useState<string | null>(null);
  const [busy, setBusy] = useState<string | null>(null);
  const patientId = selectedPatient?.id ?? "";

  const careUnits = useQuery({
    queryKey: ["care-units", hid],
    enabled: !!hid,
    queryFn: () => gatewayJson<CareUnit[]>(`v1/hospitals/${hid}/care-units`),
  });

  const encounters = useQuery({
    queryKey: ["encounters", hid, patientId],
    enabled: !!hid && !!patientId,
    queryFn: () =>
      gatewayJson<PatientEncounter[]>(
        `v1/hospitals/${hid}/patients/${patientId}/encounters`,
      ),
  });

  const events = useQuery({
    queryKey: ["location-events", hid, encounterId],
    enabled: !!hid && !!encounterId,
    queryFn: () =>
      gatewayJson<EncounterLocationEvent[]>(
        `v1/hospitals/${hid}/encounters/${encounterId}/location-events`,
      ),
  });

  const unitOptions = useMemo(
    () =>
      careUnits.data?.map((u) => ({
        value: u.id,
        label: `${u.code} — ${u.name} (${u.unit_type})`,
      })) ?? [],
    [careUnits.data],
  );

  const openEncounters =
    encounters.data?.filter((e) => !e.discharged_at) ?? [];

  async function transfer() {
    if (!hid || !encounterId || !toUnitId) return;
    setBusy("xfer");
    setMsg(null);
    try {
      await gatewayMutate(
        `v1/hospitals/${hid}/encounters/${encounterId}/transfer`,
        {
          method: "POST",
          body: JSON.stringify({
            to_care_unit_id: toUnitId,
            note: transferNote.trim() || undefined,
          }),
        },
      );
      setMsg("Transfer recorded.");
      setTransferNote("");
      await qc.invalidateQueries({ queryKey: ["encounters", hid, patientId] });
      await qc.invalidateQueries({
        queryKey: ["location-events", hid, encounterId],
      });
    } catch (e: unknown) {
      setMsg(e instanceof Error ? e.message : "Transfer failed");
    } finally {
      setBusy(null);
    }
  }

  async function createUnit() {
    if (!hid || !newName.trim() || !newCode.trim()) return;
    setBusy("unit");
    setMsg(null);
    const beds =
      newBeds.trim() === "" ? undefined : Math.max(0, parseInt(newBeds, 10));
    try {
      await gatewayJson<CareUnit>(`v1/hospitals/${hid}/care-units`, {
        method: "POST",
        body: JSON.stringify({
          unit_type: newType,
          name: newName.trim(),
          code: newCode.trim(),
          bed_capacity:
            Number.isFinite(beds) && newType !== "ot" ? beds : undefined,
        }),
      });
      setMsg("Care unit created.");
      setNewName("");
      setNewCode("");
      setNewBeds("");
      await qc.invalidateQueries({ queryKey: ["care-units", hid] });
    } catch (e: unknown) {
      setMsg(e instanceof Error ? e.message : "Create failed");
    } finally {
      setBusy(null);
    }
  }

  if (!hid) {
    return (
      <p className="text-sm text-zinc-500">
        Choose a facility in the workspace bar to manage wards, ICU, and OT
        placement.
      </p>
    );
  }

  return (
    <div className="space-y-8">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight text-zinc-900">
          ADT
        </h1>
        <p className="mt-1 text-sm text-zinc-500">
          Admission / discharge / transfer: place encounters on wards, ICU, or
          OT suites and audit movement.
        </p>
      </div>

      {msg ? (
        <p className="rounded-lg border border-zinc-200 bg-zinc-50 px-4 py-2 text-sm text-zinc-700">
          {msg}
        </p>
      ) : null}

      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <h2 className="text-sm font-semibold">Care units</h2>
          </CardHeader>
          <CardBody className="space-y-3 text-sm">
            {careUnits.isLoading ? (
              <p className="text-zinc-500">Loading…</p>
            ) : (
              <ul className="max-h-56 space-y-2 overflow-y-auto">
                {careUnits.data?.map((u) => (
                  <li
                    key={u.id}
                    className="rounded-lg border border-zinc-100 px-3 py-2"
                  >
                    <span className="font-mono text-xs text-zinc-500">
                      {u.code}
                    </span>
                    <span className="ml-2 font-medium">{u.name}</span>
                    <span className="ml-2 text-zinc-500">({u.unit_type})</span>
                  </li>
                ))}
              </ul>
            )}
          </CardBody>
        </Card>

        <Card>
          <CardHeader>
            <h2 className="text-sm font-semibold">Register a unit</h2>
          </CardHeader>
          <CardBody className="grid gap-3 sm:grid-cols-2">
            <SelectField
              label="Type"
              options={[
                { value: "ward", label: "Ward" },
                { value: "icu", label: "ICU" },
                { value: "ot", label: "OT" },
              ]}
              value={newType}
              onChange={(e) => setNewType(e.target.value)}
            />
            <div>
              <label className="mb-1.5 block text-xs font-medium text-zinc-600">
                Display name
              </label>
              <Input value={newName} onChange={(e) => setNewName(e.target.value)} />
            </div>
            <div>
              <label className="mb-1.5 block text-xs font-medium text-zinc-600">
                Code (unique)
              </label>
              <Input
                value={newCode}
                onChange={(e) => setNewCode(e.target.value)}
                className="font-mono text-xs"
              />
            </div>
            {newType !== "ot" ? (
              <div>
                <label className="mb-1.5 block text-xs font-medium text-zinc-600">
                  Bed capacity
                </label>
                <Input value={newBeds} onChange={(e) => setNewBeds(e.target.value)} />
              </div>
            ) : null}
            <div className="sm:col-span-2">
              <Button
                type="button"
                disabled={busy === "unit"}
                onClick={() => void createUnit()}
              >
                {busy === "unit" ? "Saving…" : "Create unit"}
              </Button>
            </div>
          </CardBody>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <h2 className="text-sm font-semibold">Transfer</h2>
        </CardHeader>
        <CardBody className="space-y-4">
          <PatientSearchField
            hospitalId={hid}
            selected={selectedPatient}
            onSelect={(patient) => {
              setSelectedPatient(patient);
              setEncounterId("");
              setMsg(null);
            }}
            label="Patient"
            hint="Search by name, phone, or MRN, then choose the row to load open encounters."
          />
          {patientId ? (
            <Link
              href={`/app/hospitals/${hid}/patients/${patientId}`}
              className="link-accent text-sm"
            >
              Open record →
            </Link>
          ) : null}
          <SelectField
            label="Open encounter"
            hint="Only active episodes can be moved"
            options={openEncounters.map((e) => ({
              value: e.id,
              label: `${e.id.slice(0, 8)}… @ ${e.current_care_unit_code ?? "unassigned"}`,
            }))}
            value={encounterId}
            onChange={(e) => setEncounterId(e.target.value)}
            placeholder="Select encounter…"
          />
          <SelectField
            label="Destination unit"
            options={unitOptions}
            value={toUnitId}
            onChange={(e) => setToUnitId(e.target.value)}
            placeholder="Select…"
          />
          <div>
            <label className="mb-1.5 block text-xs font-medium text-zinc-600">
              Note (optional)
            </label>
            <Input
              value={transferNote}
              onChange={(e) => setTransferNote(e.target.value)}
            />
          </div>
          <Button
            type="button"
            variant="secondary"
            disabled={!encounterId || !toUnitId || busy === "xfer"}
            onClick={() => void transfer()}
          >
            {busy === "xfer" ? "Recording…" : "Record transfer"}
          </Button>
        </CardBody>
      </Card>

      {encounterId ? (
        <Card>
          <CardHeader>
            <h2 className="text-sm font-semibold">Movement log</h2>
          </CardHeader>
          <CardBody>
            {events.isLoading ? (
              <p className="text-sm text-zinc-500">Loading…</p>
            ) : (
              <ul className="space-y-2 text-sm">
                {events.data?.map((ev) => (
                  <li
                    key={ev.id}
                    className="rounded-lg border border-zinc-100 px-3 py-2"
                  >
                    <p className="text-zinc-600">
                      {ev.from_care_unit_code ?? "—"} → {ev.to_care_unit_code}
                    </p>
                    <p className="text-xs text-zinc-500">
                      {new Date(ev.occurred_at).toLocaleString()}
                      {ev.note ? ` · ${ev.note}` : ""}
                    </p>
                  </li>
                ))}
              </ul>
            )}
          </CardBody>
        </Card>
      ) : null}
    </div>
  );
}
