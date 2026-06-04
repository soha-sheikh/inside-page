"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { gatewayJson, gatewayMutate } from "@/lib/client-fetch";
import type { AuthUser } from "@/types/api";
import { useDebouncedValue } from "@/hooks/use-debounced-value";
import { PageHeader } from "@/components/app/page-header";
import { Card, CardBody, CardHeader } from "@/components/ui/card";
import { SearchField } from "@/components/ui/search-field";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { SelectField } from "@/components/ui/select-field";
import { Badge } from "@/components/ui/badge";

type UserList = {
  items: AuthUser[];
  next_cursor?: string;
  limit: number;
};

const ROLE_OPTIONS = [
  { value: "user", label: "User" },
  { value: "staff", label: "Staff" },
  { value: "billing", label: "Billing" },
  { value: "lab", label: "Laboratory" },
  { value: "admin", label: "Administrator" },
];

function roleTone(
  role: string,
): "neutral" | "emerald" | "violet" | "amber" | "rose" {
  switch (role) {
    case "admin":
      return "violet";
    case "billing":
      return "amber";
    case "lab":
      return "rose";
    case "staff":
      return "emerald";
    default:
      return "neutral";
  }
}

export default function AdminUsersPage() {
  const qc = useQueryClient();
  const [search, setSearch] = useState("");
  const debouncedSearch = useDebouncedValue(search, 320);
  const [showInvite, setShowInvite] = useState(false);
  const [inviteEmail, setInviteEmail] = useState("");
  const [invitePassword, setInvitePassword] = useState("");
  const [inviteRole, setInviteRole] = useState("staff");
  const [inviteErr, setInviteErr] = useState<string | null>(null);

  const me = useQuery({
    queryKey: ["me"],
    queryFn: () => gatewayJson<AuthUser>("v1/auth/me"),
  });

  const users = useQuery({
    queryKey: ["auth-users", debouncedSearch],
    enabled: me.data?.role === "admin",
    queryFn: () => {
      const q = debouncedSearch.trim()
        ? `&q=${encodeURIComponent(debouncedSearch.trim())}`
        : "";
      return gatewayJson<UserList>(`v1/auth/users?limit=80${q}`);
    },
  });

  const patchRole = useMutation({
    mutationFn: async ({ id, role }: { id: string; role: string }) =>
      gatewayJson<AuthUser>(`v1/auth/users/${id}`, {
        method: "PATCH",
        body: JSON.stringify({ role }),
      }),
    onSuccess: () => void qc.invalidateQueries({ queryKey: ["auth-users"] }),
  });

  const deactivate = useMutation({
    mutationFn: async (id: string) =>
      gatewayMutate(`v1/auth/users/${id}`, { method: "DELETE" }),
    onSuccess: () => void qc.invalidateQueries({ queryKey: ["auth-users"] }),
  });

  const createUser = useMutation({
    mutationFn: async () =>
      gatewayJson<AuthUser>("v1/auth/users", {
        method: "POST",
        body: JSON.stringify({
          email: inviteEmail.trim(),
          password: invitePassword,
          role: inviteRole,
        }),
      }),
    onSuccess: () => {
      setInviteErr(null);
      setInviteEmail("");
      setInvitePassword("");
      setInviteRole("staff");
      setShowInvite(false);
      void qc.invalidateQueries({ queryKey: ["auth-users"] });
    },
    onError: (e: Error) => setInviteErr(e.message),
  });

  if (me.isLoading) {
    return <p className="text-sm text-zinc-500">Loading…</p>;
  }

  if (me.data?.role !== "admin") {
    return (
      <div className="rounded-xl border border-amber-200/80 bg-amber-50/90 px-5 py-6 text-sm text-amber-950">
        <p className="font-medium">Restricted area</p>
        <p className="mt-2 text-amber-900/80">
          Identity and access management is limited to platform administrators.
          Sign in with an administrator account to provision operators and
          assign roles.
        </p>
      </div>
    );
  }

  return (
    <div className="space-y-10">
      <PageHeader
        eyebrow="Administration"
        title="Identity & access"
        description="Provision operators, align roles to segregation-of-duty policy, and
          maintain the authoritative directory for this environment. Changes apply on next login for role updates."
        actions={
          <Button type="button" onClick={() => setShowInvite((v) => !v)}>
            {showInvite ? "Close" : "Add operator"}
          </Button>
        }
      />

      {showInvite ? (
        <Card className="border-[var(--accent)]/25">
          <CardHeader>
            <h2 className="text-sm font-semibold text-zinc-900">
              Provision operator
            </h2>
            <p className="text-xs text-zinc-500">
              Creates credentials immediately. Share the password through your
              organisation&apos;s secure channel.
            </p>
          </CardHeader>
          <CardBody className="grid gap-4 sm:grid-cols-2">
            <div className="sm:col-span-2">
              <label className="mb-1.5 block text-xs font-medium text-zinc-600">
                Work email
              </label>
              <Input
                type="email"
                value={inviteEmail}
                onChange={(e) => setInviteEmail(e.target.value)}
                autoComplete="off"
              />
            </div>
            <div>
              <label className="mb-1.5 block text-xs font-medium text-zinc-600">
                Initial password
              </label>
              <Input
                type="password"
                value={invitePassword}
                onChange={(e) => setInvitePassword(e.target.value)}
                autoComplete="new-password"
              />
            </div>
            <SelectField
              label="Role"
              options={ROLE_OPTIONS}
              value={inviteRole}
              onChange={(e) => setInviteRole(e.target.value)}
            />
            {inviteErr ? (
              <p className="sm:col-span-2 text-sm text-red-600">{inviteErr}</p>
            ) : null}
            <div className="flex flex-wrap gap-2 sm:col-span-2">
              <Button
                type="button"
                disabled={
                  createUser.isPending ||
                  !inviteEmail.trim() ||
                  invitePassword.length < 8
                }
                onClick={() => void createUser.mutateAsync()}
              >
                {createUser.isPending ? "Creating…" : "Create account"}
              </Button>
            </div>
          </CardBody>
        </Card>
      ) : null}

      <Card>
        <CardHeader className="flex flex-col gap-4 border-b border-zinc-100 pb-4 sm:flex-row sm:items-end sm:justify-between">
          <div>
            <h2 className="text-sm font-semibold text-zinc-900">
              Directory
            </h2>
            <p className="mt-1 text-xs text-zinc-500">
              {users.data?.items.length ?? 0} accounts
              {debouncedSearch.trim() ? ` · filtered` : ""}
            </p>
          </div>
          <div className="w-full sm:max-w-xs">
            <SearchField
              placeholder="Search by email…"
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              aria-label="Search users"
            />
          </div>
        </CardHeader>
        <CardBody className="p-0">
          {users.isLoading && (
            <p className="px-5 py-6 text-sm text-zinc-500">Loading directory…</p>
          )}
          {users.error && (
            <p className="px-5 py-6 text-sm text-red-600">{String(users.error)}</p>
          )}
          <div className="overflow-x-auto">
            <table className="w-full min-w-[720px] text-left text-sm">
              <thead className="border-b border-zinc-100 bg-zinc-50/90 text-xs font-semibold uppercase tracking-wide text-zinc-500">
                <tr>
                  <th className="px-5 py-3.5">Operator</th>
                  <th className="px-5 py-3.5">Role</th>
                  <th className="px-5 py-3.5">Joined</th>
                  <th className="px-5 py-3.5 text-right">Actions</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-zinc-100">
                {users.data?.items.map((u) => (
                  <tr
                    key={u.id}
                    className="bg-white/40 transition hover:bg-zinc-50/80"
                  >
                    <td className="px-5 py-3.5">
                      <p className="font-medium text-zinc-900">
                        {u.email}
                      </p>
                      <p className="mt-0.5 font-mono text-[0.65rem] text-zinc-400">
                        {u.id}
                      </p>
                    </td>
                    <td className="px-5 py-3.5">
                      {u.id === me.data?.id ? (
                        <Badge tone={roleTone(u.role)}>{u.role}</Badge>
                      ) : (
                        <SelectField
                          id={`role-${u.id}`}
                          className="max-w-[11rem]"
                          options={ROLE_OPTIONS}
                          value={u.role}
                          onChange={(e) => {
                            const next = e.target.value;
                            if (next === u.role) return;
                            void patchRole.mutateAsync({ id: u.id, role: next });
                          }}
                          disabled={patchRole.isPending}
                        />
                      )}
                    </td>
                    <td className="whitespace-nowrap px-5 py-3.5 text-zinc-600">
                      {new Date(u.created_at).toLocaleDateString(undefined, {
                        year: "numeric",
                        month: "short",
                        day: "numeric",
                      })}
                    </td>
                    <td className="px-5 py-3.5 text-right">
                      {u.id !== me.data?.id ? (
                        <button
                          type="button"
                          className="text-xs font-medium text-red-700 underline-offset-2 hover:underline"
                          disabled={deactivate.isPending}
                          onClick={() => {
                            if (
                              !window.confirm(
                                `Deactivate ${u.email}? They will no longer be able to sign in.`,
                              )
                            )
                              return;
                            void deactivate.mutateAsync(u.id);
                          }}
                        >
                          Deactivate
                        </button>
                      ) : (
                        <span className="text-xs text-zinc-400">You</span>
                      )}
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
