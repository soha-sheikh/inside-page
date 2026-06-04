"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import { clsx } from "clsx";
import type { AuthUser } from "@/types/api";
import { useHospitalPermissions } from "@/lib/hospital-access";
import {
  canAccessModule,
  defaultAppHrefForRole,
  moduleForPath,
  type AppModule,
} from "@/lib/app-access";
import { WorkspaceStrip } from "@/components/app/workspace-strip";
import { ModuleAccessGuard } from "@/components/app/module-access-guard";
import { Badge } from "@/components/ui/badge";

/** Epic-style module lanes + operational grouping (mirrors enterprise HMS navigation patterns). */
const groups: {
  label: string;
  items: { href: string; label: string; module: AppModule }[];
}[] = [
  {
    label: "Command",
    items: [
      { href: "/app/dashboard", label: "Overview", module: "dashboard" },
      { href: "/app/hospitals", label: "Network & sites", module: "network" },
      {
        href: "/app/reports",
        label: "Operations intelligence",
        module: "reports",
      },
    ],
  },
  {
    label: "Clinical",
    items: [
      {
        href: "/app/clinical",
        label: "Clinical workspace",
        module: "clinical",
      },
      { href: "/app/census", label: "Bed & OT census", module: "census" },
      { href: "/app/adt", label: "ADT & transfers", module: "adt" },
      { href: "/app/opd", label: "Outpatient (OPD)", module: "opd" },
      { href: "/app/nursing", label: "Nursing notes", module: "nursing" },
      { href: "/app/pharmacy", label: "Pharmacy queue", module: "pharmacy" },
    ],
  },
  {
    label: "Revenue & risk",
    items: [
      { href: "/app/billing", label: "Billing & cash", module: "billing" },
      { href: "/app/insurance", label: "TPA & claims", module: "insurance" },
      { href: "/app/imports", label: "Bulk intake", module: "imports" },
    ],
  },
  {
    label: "Governance",
    items: [
      { href: "/app/admin/audit", label: "Audit log", module: "auditLog" },
      { href: "/app/org-units", label: "Org structure", module: "orgUnits" },
      {
        href: "/app/admin/users",
        label: "Identity & access",
        module: "adminUsers",
      },
      { href: "/app/settings", label: "Profile", module: "settings" },
    ],
  },
];

function roleTone(
  role: string,
):
  | "neutral"
  | "emerald"
  | "violet"
  | "amber"
  | "rose"
  | "sky"
  | "cyan"
  | "orange" {
  switch (role) {
    case "admin":
      return "violet";
    case "billing":
      return "amber";
    case "lab":
      return "rose";
    case "staff":
      return "emerald";
    case "doctor":
      return "sky";
    case "nurse":
      return "cyan";
    case "pharmacy":
      return "orange";
    case "board":
      return "violet";
    default:
      return "neutral";
  }
}

function MenuIcon({ open }: { open: boolean }) {
  return (
    <svg
      className="h-5 w-5"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      aria-hidden
    >
      {open ? (
        <>
          <path d="M6 6l12 12M18 6L6 18" />
        </>
      ) : (
        <>
          <path d="M4 7h16M4 12h16M4 17h16" />
        </>
      )}
    </svg>
  );
}

export function AppShell({
  user,
  children,
}: {
  user: AuthUser | null;
  children: React.ReactNode;
}) {
  const pathname = usePathname();
  const router = useRouter();
  const myPermissions = useHospitalPermissions(user?.id);
  const homeHref = defaultAppHrefForRole(user?.role);
  const activeModule = moduleForPath(pathname);
  const [navOpen, setNavOpen] = useState(false);

  const closeNav = useCallback(() => setNavOpen(false), []);

  async function logout() {
    closeNav();
    await fetch("/api/auth/logout", { method: "POST", credentials: "include" });
    router.push("/login");
    router.refresh();
  }

  function navActive(href: string) {
    if (href === "/app/dashboard") return pathname === href;
    if (href === "/app/hospitals")
      return pathname === href || pathname.startsWith("/app/hospitals/");
    return pathname === href || pathname.startsWith(href + "/");
  }

  const visibleGroups = groups
    .map((g) => ({
      ...g,
      items: g.items.filter((item) =>
        canAccessModule(
          user?.role,
          item.module,
          myPermissions.data?.permission_keys,
        ),
      ),
    }))
    .filter((g) => g.items.length > 0);

  useEffect(() => {
    closeNav();
  }, [pathname, closeNav]);

  useEffect(() => {
    if (!navOpen) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") closeNav();
    };
    document.body.style.overflow = "hidden";
    window.addEventListener("keydown", onKey);
    return () => {
      document.body.style.overflow = "";
      window.removeEventListener("keydown", onKey);
    };
  }, [navOpen, closeNav]);

  function SidebarNav({
    onNavigate,
    className,
  }: {
    onNavigate?: () => void;
    className?: string;
  }) {
    return (
      <div className={clsx("flex h-full flex-col", className)}>
        <div className="px-1">
          <Link
            href={homeHref}
            onClick={onNavigate}
            className="flex items-center gap-3 rounded-xl px-1 py-0.5 transition hover:opacity-95"
          >
            <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-gradient-to-br from-[var(--accent)] via-[#6d6af0] to-[#3d3a9e] text-xs font-bold tracking-tight text-white shadow-lg ring-1 ring-[var(--accent)]/30">
              IQ
            </span>
            <div className="min-w-0">
              <p className="text-[0.62rem] font-semibold uppercase tracking-[0.24em] text-[var(--muted)]">
                Hospital intelligence
              </p>
              <p className="truncate text-sm font-semibold tracking-tight text-[var(--ink)]">
                Command centre
              </p>
            </div>
          </Link>
        </div>

        <nav className="mt-9 flex flex-1 flex-col gap-7 overflow-y-auto pr-1">
          {visibleGroups.map((g) => (
            <div key={g.label}>
              <p className="mb-2 px-2 text-[0.58rem] font-semibold uppercase tracking-[0.18em] text-[var(--muted)]">
                {g.label}
              </p>
              <div className="flex flex-col gap-0.5">
                {g.items.map((item) => {
                  const active = navActive(item.href);
                  return (
                    <Link
                      key={item.href}
                      href={item.href}
                      onClick={onNavigate}
                      className={clsx(
                        "relative rounded-xl py-2.5 pl-3 pr-2 text-[0.8125rem] font-medium transition",
                        active
                          ? "bg-[var(--accent)] text-white shadow-[var(--shadow-card)]"
                          : "text-[var(--muted)] hover:bg-white/60 hover:text-[var(--ink)]",
                      )}
                    >
                      {active ? (
                        <span
                          className="absolute left-0 top-1/2 h-7 w-1 -translate-y-1/2 rounded-full bg-white/80"
                          aria-hidden
                        />
                      ) : null}
                      {item.label}
                    </Link>
                  );
                })}
              </div>
            </div>
          ))}
        </nav>

        <div className="mt-6 space-y-3 border-t border-[var(--line)] pt-5">
          {user ? (
            <div className="rounded-xl border border-[var(--line)] bg-white px-3 py-2.5 shadow-[var(--shadow-card)]">
              <p className="truncate text-xs font-medium text-[var(--ink)]">
                {user.email}
              </p>
              <div className="mt-1.5">
                <Badge tone={roleTone(user.role)}>{user.role}</Badge>
              </div>
            </div>
          ) : null}
          <button
            type="button"
            onClick={() => void logout()}
            className="w-full rounded-xl border border-[var(--line)] bg-[var(--surface-elevated)] px-3 py-2.5 text-left text-sm font-medium text-[var(--muted)] shadow-sm transition hover:border-[var(--accent)]/30 hover:text-[var(--ink)]"
          >
            Sign out
          </button>
          <p className="px-1 text-[0.58rem] leading-relaxed text-[var(--muted)]">
            FHIR read stub:{" "}
            <code className="rounded bg-[var(--sidebar)] px-1 py-0.5 text-[0.55rem] text-[var(--muted)]">
              GET /fhir/metadata
            </code>
          </p>
        </div>
      </div>
    );
  }

  return (
    <div className="flex min-h-screen">
      {/* Desktop sidebar */}
      <aside className="sticky top-0 z-20 hidden h-screen w-[18rem] shrink-0 flex-col border-r border-[var(--line)] bg-[var(--sidebar)] px-4 py-7 shadow-[var(--shadow-panel)] lg:flex">
        <SidebarNav />
      </aside>

      {/* Mobile / tablet drawer */}
      <div
        className={clsx(
          "fixed inset-0 z-40 lg:hidden",
          navOpen ? "pointer-events-auto" : "pointer-events-none",
        )}
        aria-hidden={!navOpen}
      >
        <button
          type="button"
          className={clsx(
            "absolute inset-0 bg-black/40 transition-opacity duration-200",
            navOpen ? "opacity-100" : "opacity-0",
          )}
          aria-label="Close navigation menu"
          onClick={closeNav}
          tabIndex={navOpen ? 0 : -1}
        />
        <aside
          id="app-mobile-nav"
          className={clsx(
            "absolute inset-y-0 left-0 flex w-[min(18rem,88vw)] flex-col border-r border-[var(--line)] bg-[var(--sidebar)] px-4 py-7 shadow-[var(--shadow-panel)] transition-transform duration-200 ease-out",
            navOpen ? "translate-x-0" : "-translate-x-full",
          )}
          role="dialog"
          aria-modal="true"
          aria-label="Navigation menu"
        >
          <SidebarNav onNavigate={closeNav} />
        </aside>
      </div>

      <div className="flex min-w-0 flex-1 flex-col">
        <header className="sticky top-0 z-30 flex items-center gap-3 border-b border-[var(--line)] bg-[var(--surface-elevated)]/95 px-4 py-3 backdrop-blur-md lg:hidden">
          <button
            type="button"
            onClick={() => setNavOpen((o) => !o)}
            className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border border-[var(--line)] bg-[var(--surface-elevated)] text-[var(--ink)] shadow-sm transition hover:border-[var(--accent)]/30"
            aria-expanded={navOpen}
            aria-controls="app-mobile-nav"
            aria-label={navOpen ? "Close menu" : "Open menu"}
          >
            <MenuIcon open={navOpen} />
          </button>
          <Link
            href={homeHref}
            className="min-w-0 flex-1 truncate text-sm font-semibold tracking-tight text-[var(--ink)]"
          >
            Command centre
          </Link>
        </header>
        <main className="flex-1 px-4 py-6 sm:px-8 sm:py-10">
          <div className="mx-auto max-w-7xl">
            <WorkspaceStrip />
            {activeModule &&
            !canAccessModule(
              user?.role,
              activeModule,
              myPermissions.data?.permission_keys,
            ) ? (
              <ModuleAccessGuard module={activeModule} />
            ) : (
              children
            )}
          </div>
        </main>
      </div>
    </div>
  );
}
