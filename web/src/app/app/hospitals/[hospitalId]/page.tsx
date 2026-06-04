"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useParams, usePathname } from "next/navigation";
import { clsx } from "clsx";
import { useCurrentUser } from "@/context/current-user-context";
import { useHospitalPermissions } from "@/lib/hospital-access";
import { canAccessModule, type AppModule } from "@/lib/app-access";
import { gatewayJson } from "@/lib/client-fetch";
import { Card, CardBody } from "@/components/ui/card";

type HospitalBundle = {
  hospital: { id: string; chain_id: string; name: string; code: string };
  chain: { id: string; slug: string; name: string };
};

export default function HospitalDetailPage() {
  const pathname = usePathname();
  const { hospitalId } = useParams<{ hospitalId: string }>();
  const user = useCurrentUser();
  const myPermissions = useHospitalPermissions(user.id);
  const bundle = useQuery({
    queryKey: ["hospital", hospitalId],
    queryFn: () => gatewayJson<HospitalBundle>(`v1/hospitals/${hospitalId}`),
  });

  if (bundle.isLoading) {
    return <p className="text-sm text-zinc-500">Loading…</p>;
  }
  if (bundle.error || !bundle.data) {
    return (
      <p className="text-sm text-red-600">
        {bundle.error ? String(bundle.error) : "Not found"}
      </p>
    );
  }

  const { hospital, chain } = bundle.data;

  const tabs = [
    {
      href: `/app/hospitals/${hospitalId}/patients`,
      label: "Patients",
      module: "network",
    },
    {
      href: `/app/hospitals/${hospitalId}/catalog`,
      label: "Charge master",
      module: "billing",
    },
    {
      href: `/app/hospitals/${hospitalId}/access`,
      label: "Hospital access",
      module: "adminUsers",
    },
  ] satisfies { href: string; label: string; module: AppModule }[];
  const visibleTabs = tabs.filter((tab) =>
    canAccessModule(user.role, tab.module, myPermissions.data?.permission_keys),
  );

  return (
    <div className="space-y-8">
      <div>
        <p className="text-xs font-medium uppercase tracking-wide text-zinc-500">
          {chain.name}
        </p>
        <h1 className="mt-1 text-2xl font-semibold tracking-tight text-zinc-900">
          {hospital.name}
        </h1>
        <p className="mt-1 text-sm text-zinc-500">{hospital.code}</p>
      </div>

      <nav className="flex flex-wrap gap-2 border-b border-zinc-200 pb-3">
        {visibleTabs.map((t) => {
          const active =
            pathname === t.href || pathname.startsWith(t.href + "/");
          return (
            <Link
              key={t.href}
              href={t.href}
              className={clsx(
                "rounded-lg px-3 py-1.5 text-sm transition",
                active
                  ? "bg-zinc-900 text-white"
                  : "text-zinc-600 hover:bg-zinc-100",
              )}
            >
              {t.label}
            </Link>
          );
        })}
      </nav>

      <Card>
        <CardBody className="text-sm text-zinc-600">
          Use <strong className="font-medium text-zinc-800">Patients</strong>{" "}
          for registration and longitudinal record, or{" "}
          <strong className="font-medium text-zinc-800">
            Charge master
          </strong>{" "}
          for billable service definitions at this site.
        </CardBody>
      </Card>
    </div>
  );
}
