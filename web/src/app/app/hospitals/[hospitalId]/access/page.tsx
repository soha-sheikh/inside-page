"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { useParams } from "next/navigation";
import { useMemo, useState } from "react";
import { gatewayJson, gatewayMutate } from "@/lib/client-fetch";
import type {
  AuthUser,
  HospitalRBACAssignmentRow,
  HospitalRBACPermissionCatalogItem,
  HospitalRBACRole,
  Patient,
} from "@/types/api";
import { PatientSearchField } from "@/components/app/patient-search-field";
import { PageHeader } from "@/components/app/page-header";
import { Card, CardBody, CardHeader } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { SelectField } from "@/components/ui/select-field";

export default function HospitalAccessPage() {
  const { hospitalId } = useParams<{ hospitalId: string }>();
  const qc = useQueryClient();

  const me = useQuery({
    queryKey: ["me"],
    queryFn: () => gatewayJson<AuthUser>("v1/auth/me"),
  });

  const catalog = useQuery({
    queryKey: ["rbac-catalog", hospitalId],
    enabled: !!hospitalId,
    queryFn: () =>
      gatewayJson<{ permissions: HospitalRBACPermissionCatalogItem[] }>(
        `v1/hospitals/${hospitalId}/rbac/permissions-catalog`,
      ),
  });

  const roles = useQuery({
    queryKey: ["rbac-roles", hospitalId],
    enabled: !!hospitalId,
    queryFn: () =>
      gatewayJson<HospitalRBACRole[]>(`v1/hospitals/${hospitalId}/rbac/roles`),
  });

  const assignments = useQuery({
    queryKey: ["rbac-assignments", hospitalId],
    queryFn: () =>
      gatewayJson<{ assignments: HospitalRBACAssignmentRow[] }>(
        `v1/hospitals/${hospitalId}/rbac/assignments`,
      ),
    enabled: !!hospitalId && !!me.data,
    retry: false,
  });

  const [newName, setNewName] = useState("");
  const [newSlug, setNewSlug] = useState("");
  const [newDesc, setNewDesc] = useState("");
  const [newPerms, setNewPerms] = useState<string[]>([]);
  const [editingRoleId, setEditingRoleId] = useState<string>("");
  const [editingPerms, setEditingPerms] = useState<string[]>([]);
  const [selectedPatient, setSelectedPatient] = useState<Patient | null>(null);
  const [manualOperatorUserId, setManualOperatorUserId] = useState("");
  const [assignRoleIds, setAssignRoleIds] = useState<string[]>([]);
  const [msg, setMsg] = useState<string | null>(null);

  const permOptions = useMemo(
    () =>
      catalog.data?.permissions.map((p) => ({
        value: p.key,
        label: `${p.key} — ${p.label}`,
      })) ?? [],
    [catalog.data],
  );

  const roleOptions =
    roles.data?.map((r) => ({
      value: r.id,
      label: `${r.name}${r.is_system ? " (system)" : ""}`,
    })) ?? [];

  const grants = useQuery({
    queryKey: ["rbac-role-grants", hospitalId, editingRoleId],
    enabled: !!hospitalId && !!editingRoleId,
    queryFn: () =>
      gatewayJson<{ permission_keys: string[] }>(
        `v1/hospitals/${hospitalId}/rbac/roles/${editingRoleId}/grants`,
      ),
  });

  const assignTargetUserId =
    manualOperatorUserId.trim() ||
    (selectedPatient?.auth_user_id?.trim() ?? "");

  const createRole = useMutation({
    mutationFn: () =>
      gatewayJson<HospitalRBACRole>(`v1/hospitals/${hospitalId}/rbac/roles`, {
        method: "POST",
        body: JSON.stringify({
          name: newName.trim(),
          slug: newSlug.trim(),
          description: newDesc.trim(),
          permission_keys: newPerms,
        }),
      }),
    onSuccess: () => {
      setMsg("Role created.");
      setNewName("");
      setNewSlug("");
      setNewDesc("");
      setNewPerms([]);
      void qc.invalidateQueries({ queryKey: ["rbac-roles", hospitalId] });
    },
    onError: (e: Error) => setMsg(e.message),
  });

  const saveAssignments = useMutation({
    mutationFn: () =>
      gatewayMutate(
        `v1/hospitals/${hospitalId}/rbac/users/${assignTargetUserId}/roles`,
        {
          method: "PUT",
          body: JSON.stringify({ role_ids: assignRoleIds }),
        },
      ),
    onSuccess: () => {
      setMsg("Assignments updated.");
      void qc.invalidateQueries({ queryKey: ["rbac-assignments", hospitalId] });
    },
    onError: (e: Error) => setMsg(e.message),
  });

  const patchRole = useMutation({
    mutationFn: async () => {
      if (!hospitalId || !editingRoleId) return;
      await gatewayMutate(
        `v1/hospitals/${hospitalId}/rbac/roles/${editingRoleId}`,
        { method: "PATCH", body: JSON.stringify({ permission_keys: editingPerms }) },
      );
    },
    onSuccess: async () => {
      setMsg("Role permissions updated.");
      await qc.invalidateQueries({ queryKey: ["rbac-roles", hospitalId] });
      await qc.invalidateQueries({
        queryKey: ["rbac-role-grants", hospitalId, editingRoleId],
      });
    },
    onError: (e: Error) => setMsg(e.message),
  });

  if (me.isLoading || !hospitalId) {
    return <p className="text-sm text-zinc-500">Loading…</p>;
  }

  const assignmentsErr = String(
    (assignments.error as Error)?.message ?? "",
  ).toLowerCase();
  const assignmentsForbidden =
    assignments.isError &&
    /forbidden|hospital access administrator|require_hospital_rbac_manage/.test(
      assignmentsErr,
    );

  const canManage = !assignmentsForbidden;

  return (
    <div className="space-y-10">
      <PageHeader
        eyebrow="Governance"
        title="Hospital access & roles"
        description="Define site-specific roles (permission bundles) and bind them to operator accounts. Platform administrators have full control; hospital masters hold core.rbac_manage at this site (demo: hospital_master on MAIN for admin@demo.local)."
        actions={
          <Link
            href="/app/hospitals"
            className="text-sm link-accent"
          >
            ← Hospitals
          </Link>
        }
      />

      {msg ? (
        <p className="rounded-lg border border-zinc-200 bg-zinc-50 px-4 py-2 text-sm text-zinc-800">
          {msg}
        </p>
      ) : null}

      {assignmentsForbidden ? (
        <Card>
          <CardBody className="text-sm text-amber-900">
            You do not have <code className="font-mono">core.rbac_manage</code>{" "}
            at this hospital (and are not a platform administrator). Ask an
            admin to grant you the <strong>Hospital master administrator</strong>{" "}
            role for this site, or use the demo admin account on MAIN.
          </CardBody>
        </Card>
      ) : null}

      <Card>
        <CardHeader>
          <h2 className="text-sm font-semibold text-[var(--ink)]">
            Permission catalog
          </h2>
          <p className="mt-1 text-xs text-[var(--muted)]">
            Each custom role is a subset of these keys.
          </p>
        </CardHeader>
        <CardBody>
          {catalog.isLoading ? (
            <p className="text-sm text-[var(--muted)]">Loading…</p>
          ) : (
            <ul className="space-y-2 text-sm">
              {catalog.data?.permissions.map((p) => (
                <li key={p.key} className="border-b border-[var(--line)] pb-2">
                  <span className="font-mono text-xs text-[var(--accent)]">
                    {p.key}
                  </span>
                  <p className="mt-0.5 text-[var(--muted)]">{p.label}</p>
                </li>
              ))}
            </ul>
          )}
        </CardBody>
      </Card>

      <Card>
        <CardHeader>
          <h2 className="text-sm font-semibold text-[var(--ink)]">Roles</h2>
        </CardHeader>
        <CardBody className="space-y-3">
          {roles.isLoading ? (
            <p className="text-sm text-[var(--muted)]">Loading…</p>
          ) : (
            <ul className="divide-y divide-[var(--line)] text-sm">
              {roles.data?.map((r) => (
                <li key={r.id} className="py-2">
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <div>
                      <span className="font-medium text-[var(--ink)]">
                        {r.name}
                      </span>{" "}
                      <span className="font-mono text-xs text-[var(--muted)]">
                        {r.slug}
                      </span>
                      {r.is_system ? (
                        <span className="ml-2 text-xs text-violet-600">
                          system
                        </span>
                      ) : null}
                    </div>
                    {canManage ? (
                      <Button
                        type="button"
                        variant="secondary"
                        className="py-1.5"
                        disabled={patchRole.isPending}
                        onClick={() => {
                          setMsg(null);
                          setEditingRoleId(r.id);
                          setEditingPerms([]);
                        }}
                      >
                        Edit permissions
                      </Button>
                    ) : null}
                  </div>
                  {r.is_system ? (
                    <span className="ml-2 text-xs text-violet-600">
                      system
                    </span>
                  ) : null}
                </li>
              ))}
            </ul>
          )}

          {canManage && editingRoleId ? (
            <div className="rounded-xl border border-[var(--line)] bg-[var(--surface-elevated)] p-4">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <p className="text-sm font-semibold text-[var(--ink)]">
                  Edit role grants
                </p>
                <Button
                  type="button"
                  variant="ghost"
                  onClick={() => {
                    setEditingRoleId("");
                    setEditingPerms([]);
                  }}
                >
                  Close
                </Button>
              </div>

              {grants.isLoading ? (
                <p className="mt-3 text-sm text-[var(--muted)]">Loading…</p>
              ) : grants.error ? (
                <p className="mt-3 text-sm text-red-600">
                  {String(grants.error)}
                </p>
              ) : (
                <>
                  <p className="mt-2 text-xs text-[var(--muted)]">
                    Select permissions for this role.
                  </p>
                  <div className="mt-3 grid gap-2 sm:grid-cols-2">
                    {(catalog.data?.permissions ?? []).map((p) => {
                      const fromApi =
                        editingPerms.length > 0
                          ? editingPerms
                          : (grants.data?.permission_keys ?? []);
                      const checked = fromApi.includes(p.key);
                      return (
                        <label
                          key={p.key}
                          className="flex items-start gap-2 rounded-lg border border-[var(--line)] bg-[var(--surface)] px-3 py-2 text-xs"
                        >
                          <input
                            type="checkbox"
                            className="mt-0.5"
                            checked={checked}
                            onChange={(e) => {
                              const nextChecked = e.target.checked;
                              setEditingPerms((prev) => {
                                const base =
                                  prev.length > 0
                                    ? prev
                                    : (grants.data?.permission_keys ?? []);
                                if (nextChecked) {
                                  return base.includes(p.key)
                                    ? base
                                    : [...base, p.key];
                                }
                                return base.filter((x) => x !== p.key);
                              });
                            }}
                          />
                          <span className="min-w-0">
                            <span className="block font-mono text-[0.65rem] text-[var(--accent)]">
                              {p.key}
                            </span>
                            <span className="mt-0.5 block text-[var(--muted)]">
                              {p.label}
                            </span>
                          </span>
                        </label>
                      );
                    })}
                  </div>
                  <div className="mt-4 flex flex-wrap gap-2">
                    <Button
                      type="button"
                      disabled={patchRole.isPending}
                      onClick={() => void patchRole.mutateAsync()}
                    >
                      {patchRole.isPending ? "Saving…" : "Save permissions"}
                    </Button>
                    <Button
                      type="button"
                      variant="secondary"
                      disabled={patchRole.isPending}
                      onClick={() => {
                        setEditingPerms(grants.data?.permission_keys ?? []);
                      }}
                    >
                      Reset to current
                    </Button>
                  </div>
                </>
              )}
            </div>
          ) : null}
        </CardBody>
      </Card>

      {canManage ? (
        <Card>
          <CardHeader>
            <h2 className="text-sm font-semibold text-[var(--ink)]">
              Create custom role
            </h2>
            <p className="mt-1 text-xs text-[var(--muted)]">
              Slug: lowercase letters, digits, hyphen, underscore (2–63 chars).
            </p>
          </CardHeader>
          <CardBody className="space-y-4">
            <div>
              <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
                Name
              </p>
              <Input
                value={newName}
                onChange={(e) => setNewName(e.target.value)}
                placeholder="e.g. Registration supervisor"
              />
            </div>
            <div>
              <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
                Slug
              </p>
              <Input
                value={newSlug}
                onChange={(e) => setNewSlug(e.target.value)}
                placeholder="e.g. registration_supervisor"
              />
            </div>
            <div>
              <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
                Description
              </p>
              <Input
                value={newDesc}
                onChange={(e) => setNewDesc(e.target.value)}
              />
            </div>
            <SelectField
              label="Add permission"
              value=""
              placeholder="Pick a permission…"
              options={permOptions}
              onChange={(e) => {
                const v = e.target.value;
                if (!v) return;
                setNewPerms((prev) =>
                  prev.includes(v) ? prev : [...prev, v],
                );
              }}
            />
            {newPerms.length > 0 ? (
              <ul className="flex flex-wrap gap-2 text-xs">
                {newPerms.map((p) => (
                  <li
                    key={p}
                    className="rounded-full bg-[var(--accent-soft)] px-2 py-1 font-mono text-[var(--accent)]"
                  >
                    {p}{" "}
                    <button
                      type="button"
                      className="text-red-600 hover:underline"
                      onClick={() =>
                        setNewPerms((prev) => prev.filter((x) => x !== p))
                      }
                    >
                      ×
                    </button>
                  </li>
                ))}
              </ul>
            ) : null}
            <Button
              type="button"
              disabled={
                createRole.isPending ||
                !newName.trim() ||
                !newSlug.trim() ||
                newPerms.length === 0
              }
              onClick={() => void createRole.mutateAsync()}
            >
              {createRole.isPending ? "Saving…" : "Create role"}
            </Button>
          </CardBody>
        </Card>
      ) : null}

      {canManage ? (
        <Card>
          <CardHeader>
            <h2 className="text-sm font-semibold text-[var(--ink)]">
              Assign roles to operator
            </h2>
            <p className="mt-1 text-xs text-[var(--muted)]">
              Search a patient record that has a linked login: hospital RBAC is
              stored against the operator&apos;s auth user id. Replaces all role
              bindings for that user at this hospital. Platform admins may assign{" "}
              <code>hospital_master</code>; hospital masters cannot (API enforced).
            </p>
          </CardHeader>
          <CardBody className="space-y-4">
            <PatientSearchField
              hospitalId={hospitalId}
              selected={selectedPatient}
              onSelect={(p) => {
                setSelectedPatient(p);
                if (p) setManualOperatorUserId("");
              }}
              label="Search patient (linked account)"
              hint="Type at least 2 characters (name, MRN, phone, or email). The patient must have a linked login to receive roles."
            />
            {selectedPatient ? (
              <div className="rounded-lg border border-[var(--line)] bg-[var(--surface-elevated)]/60 px-3 py-2 text-xs">
                {selectedPatient.auth_user_id ? (
                  <p className="text-[var(--muted)]">
                    <span className="font-medium text-[var(--ink)]">
                      Linked operator id
                    </span>{" "}
                    <span className="font-mono text-[var(--ink)]">
                      {selectedPatient.auth_user_id}
                    </span>
                  </p>
                ) : (
                  <p className="text-amber-800">
                    This patient has no linked login. Link an account from the
                    patient record (platform admin), or enter an operator UUID
                    below.
                  </p>
                )}
              </div>
            ) : null}
            <div>
              <p className="mb-1.5 text-xs font-medium text-[var(--muted)]">
                Or paste operator UUID
              </p>
              <Input
                value={manualOperatorUserId}
                onChange={(e) => {
                  const v = e.target.value;
                  setManualOperatorUserId(v);
                  if (v.trim()) setSelectedPatient(null);
                }}
                placeholder="xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
                className="font-mono text-xs"
              />
              <p className="mt-1 text-xs text-[var(--muted)]">
                Use when the person has no patient row here, or is not linked yet.
              </p>
            </div>
            <SelectField
              label="Add role"
              value=""
              placeholder="Pick a role to attach…"
              options={roleOptions}
              onChange={(e) => {
                const v = e.target.value;
                if (!v) return;
                setAssignRoleIds((prev) =>
                  prev.includes(v) ? prev : [...prev, v],
                );
              }}
            />
            {assignRoleIds.length > 0 ? (
              <ul className="flex flex-wrap gap-2 text-xs">
                {assignRoleIds.map((id) => (
                  <li
                    key={id}
                    className="rounded-full bg-violet-500/15 px-2 py-1 font-mono text-violet-900"
                  >
                    {id.slice(0, 8)}…{" "}
                    <button
                      type="button"
                      className="text-red-600 hover:underline"
                      onClick={() =>
                        setAssignRoleIds((prev) => prev.filter((x) => x !== id))
                      }
                    >
                      ×
                    </button>
                  </li>
                ))}
              </ul>
            ) : null}
            <Button
              type="button"
              disabled={
                saveAssignments.isPending ||
                !assignTargetUserId ||
                assignRoleIds.length === 0
              }
              onClick={() => void saveAssignments.mutateAsync()}
            >
              {saveAssignments.isPending ? "Saving…" : "Save assignments"}
            </Button>
          </CardBody>
        </Card>
      ) : null}

      {assignments.data ? (
        <Card>
          <CardHeader>
            <h2 className="text-sm font-semibold text-[var(--ink)]">
              Current bindings
            </h2>
          </CardHeader>
          <CardBody>
            <ul className="space-y-1 font-mono text-xs text-[var(--muted)]">
              {assignments.data.assignments.map((a) => (
                <li key={`${a.auth_user_id}-${a.role_id}`}>
                  {a.auth_user_id} → {a.role_slug} ({a.role_name})
                </li>
              ))}
              {!assignments.data.assignments.length ? (
                <li>No assignments yet.</li>
              ) : null}
            </ul>
          </CardBody>
        </Card>
      ) : null}
    </div>
  );
}
