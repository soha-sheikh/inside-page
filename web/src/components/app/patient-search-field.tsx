"use client";

import { useQuery } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { gatewayJson } from "@/lib/client-fetch";
import type { Patient } from "@/types/api";
import { useDebouncedValue } from "@/hooks/use-debounced-value";
import { Input } from "@/components/ui/input";

const MIN_CHARS = 2;

export function PatientSearchField({
  hospitalId,
  selected,
  onSelect,
  disabled,
  label = "Search patients",
  hint = "Type at least 2 characters (name or phone), then choose a match.",
}: {
  hospitalId: string | null;
  selected: Patient | null;
  onSelect: (patient: Patient | null) => void;
  disabled?: boolean;
  label?: string;
  hint?: string;
}) {
  const [q, setQ] = useState("");

  useEffect(() => {
    setQ("");
  }, [hospitalId]);

  const debounced = useDebouncedValue(q.trim(), 350);
  const enabled =
    !!hospitalId && debounced.length >= MIN_CHARS && !disabled && !selected;

  const results = useQuery({
    queryKey: ["patients-search", hospitalId, debounced],
    enabled,
    queryFn: () =>
      gatewayJson<Patient[]>(
        `v1/hospitals/${hospitalId}/patients?limit=40&q=${encodeURIComponent(debounced)}`,
      ),
  });

  return (
    <div className="space-y-2">
      <label className="mb-1.5 block text-xs font-medium text-[var(--muted)]">
        {label}
      </label>
      {selected ? (
        <div className="surface-highlight flex items-center justify-between gap-2">
          <span className="min-w-0 text-sm font-medium text-[var(--ink)]">
            <span className="truncate">{selected.display_name}</span>
            {selected.phone_norm ? (
              <span className="ml-2 font-mono text-xs font-normal text-[var(--muted)]">
                {selected.phone_norm}
              </span>
            ) : null}
          </span>
          <button
            type="button"
            className="shrink-0 text-xs link-accent"
            onClick={() => onSelect(null)}
          >
            Clear
          </button>
        </div>
      ) : (
        <>
          <Input
            value={q}
            onChange={(e) => setQ(e.target.value)}
            placeholder="Name or phone…"
            disabled={disabled || !hospitalId}
            autoComplete="off"
          />
          <p className="text-xs text-[var(--muted)]">{hint}</p>
          {enabled && results.isFetching ? (
            <p className="text-xs text-[var(--muted)]">Searching…</p>
          ) : null}
          {enabled &&
          !results.isFetching &&
          results.data?.length === 0 ? (
            <p className="text-xs text-[var(--muted)]">No matches.</p>
          ) : null}
          {enabled && results.data && results.data.length > 0 ? (
            <ul className="max-h-48 overflow-y-auto rounded-xl border border-[var(--line)] bg-white shadow-[var(--shadow-panel)]">
              {results.data.map((p) => (
                <li key={p.id}>
                  <button
                    type="button"
                    className="w-full px-3 py-2.5 text-left text-sm transition hover:bg-[var(--sidebar)]"
                    onClick={() => {
                      onSelect(p);
                      setQ("");
                    }}
                  >
                    <span className="font-medium text-[var(--ink)]">
                      {p.display_name}
                    </span>
                    {p.phone_norm ? (
                      <span className="ml-2 font-mono text-xs text-[var(--muted)]">
                        {p.phone_norm}
                      </span>
                    ) : null}
                  </button>
                </li>
              ))}
            </ul>
          ) : null}
        </>
      )}
    </div>
  );
}
