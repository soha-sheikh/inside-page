"use client";

import type { AuthUser } from "@/types/api";
import { CurrentUserProvider } from "@/context/current-user-context";
import { WorkspaceProvider } from "@/context/workspace-context";
import { AppShell } from "@/components/app/app-shell";

export function AppWorkspace({
  user,
  children,
}: {
  user: AuthUser;
  children: React.ReactNode;
}) {
  return (
    <CurrentUserProvider user={user}>
      <WorkspaceProvider>
        <AppShell user={user}>{children}</AppShell>
      </WorkspaceProvider>
    </CurrentUserProvider>
  );
}
