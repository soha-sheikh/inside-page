"use client";

import Link from "next/link";
import { useCurrentUser } from "@/context/current-user-context";
import { useHospitalPermissions } from "@/lib/hospital-access";
import {
  canAccessModule,
  defaultAppHrefForRole,
  moduleLabel,
  type AppModule,
} from "@/lib/app-access";

export function ModuleAccessGuard({
  module,
  children,
}: {
  module: AppModule;
  children?: React.ReactNode;
}) {
  const user = useCurrentUser();
  const myPermissions = useHospitalPermissions(user.id);

  if (canAccessModule(user.role, module, myPermissions.data?.permission_keys)) {
    return <>{children}</>;
  }

  const homeHref = defaultAppHrefForRole(user.role);

  return (
    <div className="rounded-xl border border-amber-200 bg-amber-50 px-5 py-6 text-sm text-amber-950">
      <p className="font-medium">Restricted area</p>
      <p className="mt-2 text-amber-900/85">
        Your role does not have access to <strong>{moduleLabel(module)}</strong>.
        Admin users keep full access; other operator views are limited to the
        modules needed for their job.
      </p>
      <Link
        href={homeHref}
        className="mt-4 inline-flex text-sm font-medium text-amber-950 underline-offset-2 hover:underline"
      >
        Open your workspace
      </Link>
    </div>
  );
}
