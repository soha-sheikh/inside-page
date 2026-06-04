"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import clsx from "clsx";
import { useMemo, useState } from "react";
import { PatientSearchField } from "@/components/app/patient-search-field";
import { Button } from "@/components/ui/button";
import { Card, CardBody, CardHeader } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { SelectField } from "@/components/ui/select-field";
import { useWorkspace } from "@/context/workspace-context";
import { gatewayJson, gatewayMutate } from "@/lib/client-fetch";
import type {
  Bed,
  BedOccupancySummary,
  CareUnit,
  OTUtilization,
  Patient,
  PatientEncounter,
} from "@/types/api";

function bedVisualClass(status: Bed["status"]) {
  switch (status) {
    case "occupied":
      return "border-rose-400/80 bg-rose-500/10 text-rose-950";
    case "maintenance":
      return "border-amber-400/70 bg-amber-500/10 text-amber-950";
    default:
      return "border-[var(--success)]/40 bg-[var(--success-soft)] text-[var(--success-text)]";
  }
}

export default function CensusPage() {
  const ws = useWorkspace();
  const hid = ws.hospitalId;
  const qc = useQueryClient();
  const [patient, setPatient] = useState<Patient | null>(null);
  const [encounterId, setEncounterId] = useState("");
  const [toUnitId, setToUnitId] = useState("");
  const [transferNote, setTransferNote] = useState("");
  const [msg, setMsg] = useState<string | null>(null);
  const [newBedUnitId, setNewBedUnitId] = useState("");
  const [newBedNumber, setNewBedNumber] = useState("");

  const occupancy = useQuery({
    queryKey: ["bed-occupancy", hid],
    enabled: !!hid,
    queryFn: () =>
      gatewayJson<BedOccupancySummary[]>(`v1/hospitals/${hid}/bed-occupancy`),
  });

  const beds = useQuery({
    queryKey: ["beds-board", hid],
    enabled: !!hid,
    queryFn: () => gatewayJson<Bed[]>(`v1/hospitals/${hid}/beds`),
  });

  const otUtil = useQuery({
    queryKey: ["ot-utilization", hid],
    enabled: !!hid,
    queryFn: () =>
      gatewayJson<OTUtilization[]>(`v1/hospitals/${hid}/ot-utilization`),
  });

  const careUnits = useQuery({
    queryKey: ["care-units", hid],
    enabled: !!hid,
    queryFn: () => gatewayJson<CareUnit[]>(`v1/hospitals/${hid}/care-units`),
  });

  const encounters = useQuery({
    queryKey: ["encounters", hid, patient?.id],
    enabled: !!hid && !!patient?.id,
    queryFn: () =>
      gatewayJson<PatientEncounter[]>(
        `v1/hospitals/${hid}/patients/${patient!.id}/encounters`,
      ),
  });

  const wardBedsByUnit = useMemo(() => {
    const list = beds.data?.filter(
      (b) => b.unit_type === "ward" || b.unit_type === "icu",
    );
    const m = new Map<
      string,
      { label: string; unitType: string; rows: Bed[] }
    >();
    for (const b of list ?? []) {
      const key = b.care_unit_id;
      const prev = m.get(key);
      const label = `${b.care_unit_code ?? "?"} · ${b.care_unit_name ?? "Unit"}`;
      if (!prev) {
        m.set(key, { label, unitType: b.unit_type ?? "", rows: [b] });
      } else {
        prev.rows.push(b);
      }
    }
    return m;
  }, [beds.data]);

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

  const assignBed = useMutation({
    mutationFn: (bedId: string) =>
      gatewayMutate(
        `v1/hospitals/${hid}/encounters/${encounterId}/bed-assignment`,
        {
          method: "POST",
          body: JSON.stringify({ bed_id: bedId }),
        },
      ),
    onSuccess: async () => {
      setMsg("Patient attached to bed.");
      await qc.invalidateQueries({ queryKey: ["beds-board", hid] });
      await qc.invalidateQueries({ queryKey: ["bed-occupancy", hid] });
      if (patient?.id) {
        await qc.invalidateQueries({
          queryKey: ["encounters", hid, patient.id],
        });
      }
    },
    onError: (e: Error) => setMsg(e.message),
  });

  const releaseBed = useMutation({
    mutationFn: () =>
      gatewayMutate(
        `v1/hospitals/${hid}/encounters/${encounterId}/bed-assignment`,
        { method: "DELETE" },
      ),
    onSuccess: async () => {
      setMsg("Bed released.");
      await qc.invalidateQueries({ queryKey: ["beds-board", hid] });
      await qc.invalidateQueries({ queryKey: ["bed-occupancy", hid] });
      if (patient?.id) {
        await qc.invalidateQueries({
          queryKey: ["encounters", hid, patient.id],
        });
      }
    },
    onError: (e: Error) => setMsg(e.message),
  });

  const transfer = useMutation({
    mutationFn: () =>
      gatewayMutate(
        `v1/hospitals/${hid}/encounters/${encounterId}/transfer`,
        {
          method: "POST",
          body: JSON.stringify({
            to_care_unit_id: toUnitId,
            note: transferNote.trim() || undefined,
          }),
        },
      ),
    onSuccess: async () => {
      setMsg("Transfer recorded (bed cleared if one was assigned).");
      setTransferNote("");
      await qc.invalidateQueries({ queryKey: ["beds-board", hid] });
      await qc.invalidateQueries({ queryKey: ["bed-occupancy", hid] });
      await qc.invalidateQueries({ queryKey: ["ot-utilization", hid] });
      if (patient?.id) {
        await qc.invalidateQueries({
          queryKey: ["encounters", hid, patient.id],
        });
      }
    },
    onError: (e: Error) => setMsg(e.message),
  });

  const createBed = useMutation({
    mutationFn: async () => {
      if (!hid || !newBedUnitId.trim() || !newBedNumber.trim()) return;
      await gatewayMutate(
        `v1/hospitals/${hid}/care-units/${newBedUnitId}/beds`,
        {
          method: "POST",
          body: JSON.stringify({ bed_number: newBedNumber.trim() }),
        },
      );
    },
    onSuccess: async () => {
      setMsg("Bed created.");
      setNewBedNumber("");
      await qc.invalidateQueries({ queryKey: ["beds-board", hid] });
      await qc.invalidateQueries({ queryKey: ["bed-occupancy", hid] });
    },
    onError: (e: Error) => setMsg(e.message),
  });

  const patchBedStatus = useMutation({
    mutationFn: async ({ bedId, status }: { bedId: string; status: Bed["status"] }) => {
      if (!hid) return;
      await gatewayMutate(`v1/hospitals/${hid}/beds/${bedId}/status`, {
        method: "PATCH",
        body: JSON.stringify({ status }),
      });
    },
    onSuccess: async () => {
      setMsg("Bed status updated.");
      await qc.invalidateQueries({ queryKey: ["beds-board", hid] });
      await qc.invalidateQueries({ queryKey: ["bed-occupancy", hid] });
    },
    onError: (e: Error) => setMsg(e.message),
  });

  if (!hid) {
    return (
      <p className="text-sm text-zinc-500">
        Choose a facility in the workspace bar to open the bed and OT census
        board.
      </p>
    );
  }

  return (
    <div className="space-y-10">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight text-zinc-900">
          Bed &amp; OT census
        </h1>
        <p className="mt-1 text-sm text-zinc-500">
          Ward and ICU beds show live occupancy from the bed master and open
          encounters. OT suites show how many cases are currently placed in
          each theatre unit. Nursing can attach a patient to a free bed,
          release a bed, or transfer to another unit.
        </p>
      </div>

      {msg ? (
        <p className="rounded-lg border border-zinc-200 bg-zinc-50 px-4 py-2 text-sm text-zinc-800">
          {msg}
        </p>
      ) : null}

      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {occupancy.isLoading ? (
          <p className="text-sm text-zinc-500">Loading occupancy…</p>
        ) : (
          occupancy.data?.map((o) => (
            <Card key={o.care_unit_id}>
              <CardBody className="text-sm">
                <p className="text-xs font-medium uppercase tracking-wide text-zinc-500">
                  {o.unit_type}
                </p>
                <p className="mt-1 font-semibold text-zinc-900">
                  {o.care_unit_code}{" "}
                  <span className="font-normal text-zinc-600">
                    {o.care_unit_name}
                  </span>
                </p>
                <div className="mt-3 flex flex-wrap gap-2 text-xs">
                  <span className="rounded-full bg-[var(--success-soft)] px-2 py-0.5 text-[var(--success-text)]">
                    Free {o.available}
                  </span>
                  <span className="rounded-full bg-rose-500/15 px-2 py-0.5 text-rose-900">
                    Occ {o.occupied}
                  </span>
                  {o.maintenance > 0 ? (
                    <span className="rounded-full bg-amber-500/15 px-2 py-0.5 text-amber-900">
                      Mnt {o.maintenance}
                    </span>
                  ) : null}
                  <span className="text-zinc-500">of {o.total_beds} beds</span>
                </div>
              </CardBody>
            </Card>
          ))
        )}
      </div>

      <Card>
        <CardHeader>
          <h2 className="text-sm font-semibold text-zinc-900">
            Operating theatre load
          </h2>
          <p className="mt-1 text-xs text-zinc-500">
            Counts open encounters whose current location is each OT suite (
            <code className="font-mono">unit_type = ot</code>). Capacity is the
            optional <code className="font-mono">bed_capacity</code> on the
            care unit when configured.
          </p>
        </CardHeader>
        <CardBody>
          {otUtil.isLoading ? (
            <p className="text-sm text-zinc-500">Loading…</p>
          ) : !otUtil.data?.length ? (
            <p className="text-sm text-zinc-500">
              No OT suites registered for this hospital yet. Add one from ADT
              → Register a unit → Type OT.
            </p>
          ) : (
            <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
              {otUtil.data.map((ot) => {
                const cap =
                  ot.capacity != null && ot.capacity > 0 ? ot.capacity : null;
                const pct =
                  cap != null
                    ? Math.min(100, (ot.active_encounters / cap) * 100)
                    : null;
                return (
                  <div
                    key={ot.care_unit_id}
                    className="rounded-xl border border-violet-200/80 bg-gradient-to-br from-violet-50/90 to-white p-4 shadow-sm"
                  >
                    <p className="font-mono text-xs text-violet-700">
                      {ot.code}
                    </p>
                    <p className="mt-1 text-sm font-semibold text-zinc-900">
                      {ot.name}
                    </p>
                    <p className="mt-2 text-2xl font-semibold tabular-nums text-zinc-900">
                      {ot.active_encounters}
                      <span className="text-sm font-normal text-zinc-500">
                        {" "}
                        active
                        {cap != null ? ` / ${cap} capacity` : ""}
                      </span>
                    </p>
                    {pct != null ? (
                      <div className="mt-3 h-2 overflow-hidden rounded-full bg-zinc-200">
                        <div
                          className="h-full rounded-full bg-violet-500 transition-[width]"
                          style={{ width: `${pct}%` }}
                        />
                      </div>
                    ) : (
                      <p className="mt-2 text-xs text-zinc-500">
                        Set capacity on the care unit to show a utilisation bar.
                      </p>
                    )}
                  </div>
                );
              })}
            </div>
          )}
        </CardBody>
      </Card>

      <div className="space-y-8">
        <h2 className="text-lg font-semibold text-zinc-900">
          Ward &amp; ICU bed grid
        </h2>
        <Card>
          <CardHeader>
            <h3 className="text-sm font-semibold text-zinc-900">Add bed</h3>
            <p className="mt-1 text-xs text-zinc-500">
              Create a bed under an existing care unit (ward / ICU / OT).
            </p>
          </CardHeader>
          <CardBody className="flex flex-col gap-3 sm:flex-row sm:items-end">
            <div className="min-w-0 flex-1">
              <SelectField
                label="Care unit"
                options={unitOptions}
                value={newBedUnitId}
                onChange={(e) => setNewBedUnitId(e.target.value)}
                placeholder={careUnits.isLoading ? "Loading…" : "Select unit"}
                disabled={careUnits.isLoading || !unitOptions.length}
              />
            </div>
            <div className="min-w-0 flex-1">
              <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
                Bed number
              </p>
              <Input
                value={newBedNumber}
                onChange={(e) => setNewBedNumber(e.target.value)}
                placeholder="e.g. A-12"
              />
            </div>
            <Button
              type="button"
              disabled={
                createBed.isPending || !newBedUnitId.trim() || !newBedNumber.trim()
              }
              onClick={() => void createBed.mutateAsync()}
            >
              {createBed.isPending ? "Creating…" : "Add bed"}
            </Button>
          </CardBody>
        </Card>
        {beds.isLoading ? (
          <p className="text-sm text-zinc-500">Loading beds…</p>
        ) : wardBedsByUnit.size === 0 ? (
          <p className="text-sm text-zinc-500">
            No ward/ICU beds yet. Create care units and beds from ADT.
          </p>
        ) : (
          Array.from(wardBedsByUnit.entries()).map(([unitId, group]) => (
            <section key={unitId} className="space-y-3">
              <div className="flex flex-wrap items-baseline justify-between gap-2">
                <h3 className="text-sm font-medium text-zinc-800">
                  {group.label}
                </h3>
                <span className="text-xs uppercase text-zinc-500">
                  {group.unitType}
                </span>
              </div>
              <div className="flex flex-wrap gap-2">
                {group.rows.map((b) => (
                  <div
                    key={b.id}
                    className={clsx(
                      "flex min-h-[4.5rem] min-w-[5.5rem] flex-col rounded-xl border-2 px-2.5 py-2 text-left text-xs transition",
                      bedVisualClass(b.status),
                    )}
                  >
                    <div className="flex items-start justify-between gap-2">
                      <span className="font-mono text-[0.65rem] opacity-80">
                        {b.bed_number}
                      </span>
                      <select
                        className="rounded-md border border-zinc-200 bg-white/70 px-1.5 py-0.5 text-[0.65rem] text-zinc-700"
                        value={b.status}
                        title="Update bed status"
                        onClick={(e) => e.stopPropagation()}
                        onChange={(e) => {
                          const next = e.target.value as Bed["status"];
                          void patchBedStatus.mutateAsync({
                            bedId: b.id,
                            status: next,
                          });
                        }}
                        disabled={patchBedStatus.isPending}
                      >
                        <option value="available">available</option>
                        <option value="occupied">occupied</option>
                        <option value="maintenance">maintenance</option>
                      </select>
                    </div>
                    <button
                      type="button"
                      disabled={
                        assignBed.isPending ||
                        !encounterId ||
                        b.status !== "available"
                      }
                      title={
                        b.status === "available" && encounterId
                          ? "Assign selected encounter to this bed"
                          : b.occupant_display_name ?? b.status
                      }
                      onClick={() => {
                        if (b.status !== "available" || !encounterId) return;
                        void assignBed.mutateAsync(b.id);
                      }}
                      className={clsx(
                        "mt-1 line-clamp-2 rounded-md text-left text-[0.7rem] font-medium leading-snug transition",
                        b.status === "available" && encounterId
                          ? "cursor-pointer hover:underline"
                          : "cursor-default",
                      )}
                    >
                      {b.status === "occupied"
                        ? b.occupant_display_name ?? "Occupied"
                        : b.status === "maintenance"
                          ? "Maintenance"
                          : "Empty"}
                    </button>
                  </div>
                ))}
              </div>
            </section>
          ))
        )}
      </div>

      <Card>
        <CardHeader>
          <h2 className="text-sm font-semibold text-zinc-900">
            Nursing: attach, release, transfer
          </h2>
          <p className="mt-1 text-xs text-zinc-500">
            Search a patient, pick an open encounter, then click a{" "}
            <strong>green empty</strong> bed to assign. Transfer moves the case
            to another unit and clears any bed (re-allocate from the grid).
          </p>
        </CardHeader>
        <CardBody className="space-y-5">
          <PatientSearchField
            hospitalId={hid}
            selected={patient}
            onSelect={(p) => {
              setPatient(p);
              setEncounterId("");
              setMsg(null);
            }}
            label="Patient"
            hint="Search by name, phone, or MRN, then choose the row."
          />
          {patient ? (
            <>
              <SelectField
                label="Open encounter"
                value={encounterId}
                onChange={(e) => setEncounterId(e.target.value)}
                placeholder="Select an active episode…"
                options={openEncounters.map((e) => ({
                  value: e.id,
                  label: `${new Date(e.admitted_at).toLocaleString()} · ${e.current_care_unit_code ?? "unplaced"}${e.current_bed_number ? ` · bed ${e.current_bed_number}` : ""}`,
                }))}
                showBlankOption
              />
              {encounterId ? (
                <div className="flex flex-wrap gap-2">
                  <Button
                    type="button"
                    variant="secondary"
                    disabled={
                      releaseBed.isPending ||
                      !openEncounters.find((e) => e.id === encounterId)
                        ?.current_bed_id
                    }
                    onClick={() => void releaseBed.mutateAsync()}
                  >
                    {releaseBed.isPending ? "…" : "Release bed only"}
                  </Button>
                </div>
              ) : null}
              <div className="border-t border-zinc-200 pt-4">
                <p className="mb-2 text-xs font-medium text-zinc-600">
                  Transfer to another care unit
                </p>
                <div className="flex flex-col gap-3 sm:flex-row sm:items-end">
                  <div className="min-w-0 flex-1">
                    <SelectField
                      label="Destination"
                      options={unitOptions}
                      value={toUnitId}
                      onChange={(e) => setToUnitId(e.target.value)}
                      placeholder="Ward, ICU, or OT…"
                    />
                  </div>
                  <Input
                    value={transferNote}
                    onChange={(e) => setTransferNote(e.target.value)}
                    placeholder="Handover note (optional)"
                    className="sm:max-w-xs"
                  />
                  <Button
                    type="button"
                    disabled={
                      transfer.isPending || !encounterId || !toUnitId.trim()
                    }
                    onClick={() => void transfer.mutateAsync()}
                  >
                    {transfer.isPending ? "Saving…" : "Transfer"}
                  </Button>
                </div>
              </div>
            </>
          ) : null}
        </CardBody>
      </Card>
    </div>
  );
}
