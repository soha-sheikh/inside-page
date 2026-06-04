"use client";

import { useEffect, useMemo, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { gatewayJson } from "@/lib/client-fetch";
import { gatewayUrl } from "@/lib/gateway-url";
import { useWorkspace } from "@/context/workspace-context";
import type { ImportBatchStatus } from "@/types/api";
import { Card, CardBody, CardHeader } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { SelectField } from "@/components/ui/select-field";
import { Badge } from "@/components/ui/badge";
import { PageHeader } from "@/components/app/page-header";

const STATUS_OPTIONS = [
  { value: "", label: "All statuses" },
  { value: "pending", label: "Pending" },
  { value: "processing", label: "Processing" },
  { value: "completed", label: "Completed" },
  { value: "failed", label: "Failed" },
];

function statusTone(status: string) {
  switch (status) {
    case "completed":
      return "emerald";
    case "processing":
      return "sky";
    case "pending":
      return "amber";
    case "failed":
      return "rose";
    default:
      return "neutral";
  }
}

function formatTs(value?: string | null) {
  if (!value) return "—";
  return new Date(value).toLocaleString();
}

function isActiveBatchStatus(status: string) {
  return status === "pending" || status === "processing";
}

type ImportSubmitResponse = {
  batch_id?: string;
  status?: string;
  row_inserted?: number;
  row_failed?: number;
  row_skipped?: number;
};

export default function ImportsPage() {
  const ws = useWorkspace();
  const hid = ws.hospitalId;
  const [status, setStatus] = useState("");
  const [selectedBatchId, setSelectedBatchId] = useState("");
  const [customId, setCustomId] = useState("");
  const [uploadFile, setUploadFile] = useState<File | null>(null);
  const [uploadMode, setUploadMode] = useState<"async" | "sync">("async");
  const [uploadBusy, setUploadBusy] = useState(false);
  const [uploadMsg, setUploadMsg] = useState<string | null>(null);
  const [uploadErr, setUploadErr] = useState<string | null>(null);

  const listQuery = useMemo(() => {
    const q = new URLSearchParams({ limit: "100" });
    if (status) q.set("status", status);
    return q.toString();
  }, [status]);

  const batches = useQuery({
    queryKey: ["import-batches", hid, status],
    enabled: !!hid,
    queryFn: () =>
      gatewayJson<ImportBatchStatus[]>(
        `v1/hospitals/${hid}/import-batches?${listQuery}`,
      ),
    refetchInterval: (query) =>
      query.state.data?.some((batch) => isActiveBatchStatus(batch.status))
        ? 4000
        : false,
  });

  useEffect(() => {
    if (selectedBatchId || customId.trim()) return;
    const first = batches.data?.[0]?.id;
    if (first) setSelectedBatchId(first);
  }, [batches.data, selectedBatchId, customId]);

  const effectiveId = customId.trim() || selectedBatchId;

  const detail = useQuery({
    queryKey: ["import-batch-detail", effectiveId],
    enabled: !!effectiveId,
    queryFn: () => gatewayJson<ImportBatchStatus>(`v1/import-batches/${effectiveId}`),
    refetchInterval: (query) =>
      query.state.data && isActiveBatchStatus(query.state.data.status)
        ? 3000
        : false,
  });

  async function uploadCsv() {
    if (!hid || !uploadFile) return;
    setUploadBusy(true);
    setUploadMsg(null);
    setUploadErr(null);
    try {
      const form = new FormData();
      form.append("file", uploadFile);
      if (uploadMode === "async") form.append("async", "1");
      const suffix = uploadMode === "async" ? "?async=1" : "";
      const res = await fetch(
        gatewayUrl(`v1/hospitals/${hid}/patients/import-csv${suffix}`),
        {
          method: "POST",
          body: form,
          credentials: "include",
          headers: { Accept: "application/json" },
        },
      );
      const text = await res.text();
      let payload: ImportSubmitResponse | { error?: string; detail?: string } = {};
      if (text) {
        try {
          payload = JSON.parse(text) as ImportSubmitResponse;
        } catch {
          payload = {};
        }
      }
      if (!res.ok) {
        const errPayload = payload as { error?: string; detail?: string };
        const message =
          errPayload.detail ?? errPayload.error ?? text ?? "Upload failed";
        throw new Error(message);
      }

      const successPayload = payload as ImportSubmitResponse;
      const batchId = typeof successPayload.batch_id === "string"
        ? successPayload.batch_id
        : "";
      if (batchId) {
        setSelectedBatchId(batchId);
        setCustomId("");
      }
      setUploadMsg(
        uploadMode === "async"
          ? "CSV queued for processing. Live batch tracking started."
          : `CSV imported. Inserted ${successPayload.row_inserted ?? 0}, skipped ${successPayload.row_skipped ?? 0}, failed ${successPayload.row_failed ?? 0}.`,
      );
      setUploadFile(null);
      const fileInput = document.getElementById("import-file") as HTMLInputElement | null;
      if (fileInput) fileInput.value = "";
      await batches.refetch();
    } catch (e: unknown) {
      setUploadErr(e instanceof Error ? e.message : "Upload failed");
    } finally {
      setUploadBusy(false);
    }
  }

  if (!hid) {
    return (
      <div className="space-y-8">
        <PageHeader
          eyebrow="Data operations"
          title="Bulk intake"
          description="Track patient-import runs, parse failures, and batch lifecycle state for the selected facility."
        />
        <Card>
          <CardBody className="text-sm text-[var(--muted)]">
            Pick a facility in the workspace bar to load import batches for that
            hospital.
          </CardBody>
        </Card>
      </div>
    );
  }

  const presetOptions = (batches.data ?? []).map((batch) => ({
    value: batch.id,
    label: `${batch.original_filename ?? batch.id} · ${batch.status}`,
  }));

  return (
    <div className="space-y-10">
      <PageHeader
        eyebrow="Data operations"
        title="Bulk intake"
        description={`Import batches for ${ws.hospitalName ?? "this facility"} with seeded examples across pending, processing, completed, and failed states.`}
      />

      <Card>
        <CardHeader className="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
          <div>
            <h2 className="text-sm font-semibold text-[var(--ink)]">
              Upload CSV
            </h2>
            <p className="mt-1 text-xs text-[var(--muted)]">
              Queue a new intake run or execute it synchronously for smaller files.
            </p>
          </div>
          <div className="w-full sm:max-w-[14rem]">
            <SelectField
              label="Execution mode"
              options={[
                { value: "async", label: "Queue in background" },
                { value: "sync", label: "Run inline" },
              ]}
              value={uploadMode}
              onChange={(e) =>
                setUploadMode(e.target.value === "sync" ? "sync" : "async")
              }
              showBlankOption={false}
            />
          </div>
        </CardHeader>
        <CardBody className="space-y-4">
          <div>
            <label className="mb-1.5 block text-xs font-medium text-zinc-600">
              CSV file
            </label>
            <Input
              id="import-file"
              type="file"
              accept=".csv,text/csv"
              onChange={(e) => setUploadFile(e.target.files?.[0] ?? null)}
            />
            <p className="mt-1 text-xs text-zinc-500">
              Supports the existing EMR patient import endpoint. Background mode is
              recommended for larger onboarding sheets.
            </p>
          </div>
          <div className="flex flex-wrap gap-2">
            <Button
              type="button"
              disabled={!uploadFile || uploadBusy}
              onClick={() => void uploadCsv()}
            >
              {uploadBusy
                ? "Submitting…"
                : uploadMode === "async"
                  ? "Queue import"
                  : "Run import now"}
            </Button>
            <Button
              type="button"
              variant="secondary"
              disabled={batches.isFetching}
              onClick={() => void batches.refetch()}
            >
              {batches.isFetching ? "Refreshing…" : "Refresh batches"}
            </Button>
          </div>
          {uploadMsg ? (
            <p className="surface-highlight text-sm">
              {uploadMsg}
            </p>
          ) : null}
          {uploadErr ? (
            <p className="rounded-lg border border-red-200/70 bg-red-50/80 px-3 py-2 text-sm text-red-800">
              {uploadErr}
            </p>
          ) : null}
        </CardBody>
      </Card>

      <div className="grid gap-6 xl:grid-cols-[1.35fr_1fr]">
        <Card>
          <CardHeader className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
            <div>
              <h2 className="text-sm font-semibold text-[var(--ink)]">
                Recent batches
              </h2>
              <p className="mt-1 text-xs text-[var(--muted)]">
                Select a row to inspect its lifecycle counters and timestamps. The
                list auto-refreshes while active batches are still running.
              </p>
            </div>
            <div className="w-full sm:max-w-[14rem]">
              <SelectField
                label="Status filter"
                options={STATUS_OPTIONS}
                value={status}
                onChange={(e) => {
                  setStatus(e.target.value);
                  setSelectedBatchId("");
                }}
                showBlankOption={false}
              />
            </div>
          </CardHeader>
          <CardBody className="p-0">
            {batches.isLoading ? (
              <p className="px-5 py-6 text-sm text-zinc-500">Loading batches…</p>
            ) : null}
            {batches.error ? (
              <p className="px-5 py-6 text-sm text-red-600">{String(batches.error)}</p>
            ) : null}
            {!batches.isLoading && !batches.error && (batches.data?.length ?? 0) === 0 ? (
              <p className="px-5 py-6 text-sm text-zinc-500">
                No batches match this filter.
              </p>
            ) : null}
            {batches.data?.length ? (
              <div className="overflow-x-auto">
                <table className="w-full min-w-[760px] text-left text-sm">
                  <thead className="border-b border-zinc-100 bg-zinc-50/90 text-xs font-semibold uppercase tracking-wide text-zinc-500">
                    <tr>
                      <th className="px-5 py-3.5">File</th>
                      <th className="px-5 py-3.5">Status</th>
                      <th className="px-5 py-3.5">Rows</th>
                      <th className="px-5 py-3.5">Started</th>
                      <th className="px-5 py-3.5">Finished</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-zinc-100">
                    {batches.data.map((batch) => {
                      const active = effectiveId === batch.id;
                      return (
                        <tr
                          key={batch.id}
                          className="cursor-pointer transition hover:bg-zinc-50/70"
                          onClick={() => {
                            setCustomId("");
                            setSelectedBatchId(batch.id);
                          }}
                        >
                          <td className="px-5 py-4">
                            <p className="font-medium text-zinc-900">
                              {batch.original_filename ?? "Unnamed batch"}
                            </p>
                            <p className="mt-0.5 font-mono text-[0.65rem] text-zinc-400">
                              {batch.id}
                            </p>
                            {active ? (
                              <p className="mt-1 text-[0.7rem] font-medium text-[var(--accent)]">
                                Selected
                              </p>
                            ) : null}
                          </td>
                          <td className="px-5 py-4">
                            <Badge tone={statusTone(batch.status)}>{batch.status}</Badge>
                          </td>
                          <td className="px-5 py-4 text-zinc-600">
                            {batch.row_inserted} inserted · {batch.row_skipped} skipped
                            · {batch.row_failed} failed · {batch.row_total} total
                          </td>
                          <td className="px-5 py-4 text-zinc-600">
                            {formatTs(batch.started_at ?? batch.created_at)}
                          </td>
                          <td className="px-5 py-4 text-zinc-600">
                            {formatTs(batch.completed_at)}
                          </td>
                        </tr>
                      );
                    })}
                  </tbody>
                </table>
              </div>
            ) : null}
          </CardBody>
        </Card>

        <Card>
          <CardHeader>
            <h2 className="text-sm font-semibold text-[var(--ink)]">
              Batch detail
            </h2>
            <p className="mt-1 text-xs text-[var(--muted)]">
              Use a recent batch or enter a UUID from operations.
            </p>
          </CardHeader>
          <CardBody className="space-y-4">
            <SelectField
              label="Recent batch"
              options={presetOptions.length ? presetOptions : [{ value: "", label: "No recent batches" }]}
              value={selectedBatchId}
              onChange={(e) => {
                setSelectedBatchId(e.target.value);
                setCustomId("");
              }}
              showBlankOption={!presetOptions.length}
            />
            <div>
              <label className="mb-1.5 block text-xs font-medium text-zinc-600">
                Manual batch id
              </label>
              <Input
                value={customId}
                onChange={(e) => setCustomId(e.target.value)}
                placeholder="Paste import batch UUID"
                className="font-mono text-xs"
              />
            </div>
            <div className="flex gap-2">
              <Button
                type="button"
                variant="secondary"
                disabled={detail.isFetching}
                onClick={() => void detail.refetch()}
              >
                {detail.isFetching ? "Refreshing…" : "Refresh detail"}
              </Button>
              <Button
                type="button"
                variant="ghost"
                onClick={() => {
                  setCustomId("");
                  setSelectedBatchId(batches.data?.[0]?.id ?? "");
                }}
              >
                Reset
              </Button>
            </div>
            {detail.error ? (
              <p className="text-sm text-red-600">{String(detail.error)}</p>
            ) : null}
            {detail.data ? (
              <dl className="grid gap-3 border-t border-zinc-100 pt-4 text-sm sm:grid-cols-2">
                <div>
                  <dt className="text-zinc-500">Status</dt>
                  <dd className="mt-1">
                    <Badge tone={statusTone(detail.data.status)}>
                      {detail.data.status}
                    </Badge>
                  </dd>
                </div>
                <div>
                  <dt className="text-zinc-500">File</dt>
                  <dd className="mt-1 font-medium">
                    {detail.data.original_filename ?? "—"}
                  </dd>
                </div>
                <div>
                  <dt className="text-zinc-500">Rows</dt>
                  <dd className="mt-1">
                    {detail.data.row_inserted} inserted · {detail.data.row_skipped} skipped
                    · {detail.data.row_failed} failed · {detail.data.row_total} total
                  </dd>
                </div>
                <div>
                  <dt className="text-zinc-500">Parse errors</dt>
                  <dd className="mt-1">{detail.data.parse_errors}</dd>
                </div>
                <div>
                  <dt className="text-zinc-500">Created</dt>
                  <dd className="mt-1">{formatTs(detail.data.created_at)}</dd>
                </div>
                <div>
                  <dt className="text-zinc-500">Started</dt>
                  <dd className="mt-1">{formatTs(detail.data.started_at)}</dd>
                </div>
                <div>
                  <dt className="text-zinc-500">Completed</dt>
                  <dd className="mt-1">{formatTs(detail.data.completed_at)}</dd>
                </div>
                {detail.data.error_summary ? (
                  <div className="sm:col-span-2">
                    <dt className="text-zinc-500">Notes</dt>
                    <dd className="mt-1 text-red-700">
                      {detail.data.error_summary}
                    </dd>
                  </div>
                ) : null}
              </dl>
            ) : (
              <p className="text-sm text-zinc-500">
                Select a batch to inspect its counters and lifecycle timestamps.
              </p>
            )}
          </CardBody>
        </Card>
      </div>
    </div>
  );
}
