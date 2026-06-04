export type AppRole =
  | "user"
  | "admin"
  | "staff"
  | "billing"
  | "lab"
  | "doctor"
  | "nurse"
  | "pharmacy"
  | "board";

export type AppModule =
  | "dashboard"
  | "network"
  | "reports"
  | "clinical"
  | "census"
  | "adt"
  | "opd"
  | "nursing"
  | "pharmacy"
  | "billing"
  | "insurance"
  | "imports"
  | "auditLog"
  | "orgUnits"
  | "settings"
  | "adminUsers";

const permissionAccess: Partial<Record<AppModule, readonly string[]>> = {
  clinical: ["core.lab_desk"],
  pharmacy: ["core.pharmacy_desk"],
  billing: ["core.billing_desk"],
  insurance: ["core.billing_desk"],
  adminUsers: ["core.rbac_manage"],
};

const operationalRoles: AppRole[] = [
  "admin",
  "staff",
  "billing",
  "lab",
  "doctor",
  "nurse",
  "pharmacy",
  "board",
];

const careSideRoles: AppRole[] = [
  "admin",
  "staff",
  "doctor",
  "nurse",
  "pharmacy",
];

const moduleAccess: Record<AppModule, readonly AppRole[]> = {
  dashboard: ["admin", "billing", "board"],
  network: operationalRoles,
  reports: ["admin", "billing", "board"],
  clinical: ["admin", "staff", "doctor", "nurse", "pharmacy", "lab"],
  census: careSideRoles,
  adt: ["admin", "staff"],
  opd: ["admin", "staff", "doctor", "nurse"],
  nursing: ["admin", "staff", "doctor", "nurse"],
  pharmacy: ["admin", "staff", "doctor", "nurse", "pharmacy"],
  billing: ["admin", "billing"],
  insurance: ["admin", "billing"],
  imports: ["admin", "billing"],
  auditLog: ["admin"],
  orgUnits: ["admin", "board"],
  settings: [
    "user",
    "admin",
    "staff",
    "billing",
    "lab",
    "doctor",
    "nurse",
    "pharmacy",
    "board",
  ],
  adminUsers: ["admin"],
};

const moduleLabels: Record<AppModule, string> = {
  dashboard: "Overview",
  network: "Network & sites",
  reports: "Operations intelligence",
  clinical: "Clinical workspace",
  census: "Bed & OT census",
  adt: "ADT & transfers",
  opd: "Outpatient (OPD)",
  nursing: "Nursing notes",
  pharmacy: "Pharmacy queue",
  billing: "Billing & cash",
  insurance: "TPA & claims",
  imports: "Bulk intake",
  auditLog: "Audit log",
  orgUnits: "Org structure",
  settings: "Profile",
  adminUsers: "Identity & access",
};

export function normalizeAppRole(role?: string | null): AppRole | null {
  switch ((role ?? "").trim().toLowerCase()) {
    case "user":
    case "admin":
    case "staff":
    case "billing":
    case "lab":
    case "doctor":
    case "nurse":
    case "pharmacy":
    case "board":
      return (role ?? "").trim().toLowerCase() as AppRole;
    default:
      return null;
  }
}

export function canAccessModule(
  role: string | null | undefined,
  module: AppModule,
  permissionKeys?: readonly string[] | null,
): boolean {
  const normalized = normalizeAppRole(role);
  if (!normalized) return false;
  if (normalized === "admin") return true;
  if (moduleAccess[module].includes(normalized)) return true;

  const granted = permissionAccess[module];
  if (!granted?.length || !permissionKeys?.length) return false;
  return granted.some((key) => permissionKeys.includes(key));
}

export function moduleLabel(module: AppModule): string {
  return moduleLabels[module];
}

export function defaultAppHrefForRole(role: string | null | undefined): string {
  switch (normalizeAppRole(role)) {
    case "billing":
      return "/app/billing";
    case "lab":
      return "/app/clinical";
    case "staff":
      return "/app/adt";
    case "doctor":
      return "/app/clinical";
    case "nurse":
      return "/app/nursing";
    case "pharmacy":
      return "/app/pharmacy";
    case "board":
      return "/app/dashboard";
    case "admin":
      return "/app/dashboard";
    default:
      return "/app/settings";
  }
}

export function moduleForPath(pathname: string): AppModule | null {
  if (
    pathname.startsWith("/app/hospitals/") &&
    pathname.includes("/encounters/") &&
    pathname.includes("/discharge-summary")
  ) {
    return "clinical";
  }
  if (
    pathname === "/app/hospitals" ||
    pathname.startsWith("/app/hospitals/") ||
    pathname === "/app/hospitals"
  ) {
    if (pathname.includes("/access")) return "adminUsers";
    if (pathname.includes("/catalog")) return "billing";
    return "network";
  }
  if (pathname === "/app/dashboard" || pathname.startsWith("/app/dashboard/")) {
    return "dashboard";
  }
  if (pathname === "/app/reports" || pathname.startsWith("/app/reports/")) {
    return "reports";
  }
  if (pathname === "/app/clinical" || pathname.startsWith("/app/clinical/")) {
    return "clinical";
  }
  if (pathname === "/app/census" || pathname.startsWith("/app/census/")) {
    return "census";
  }
  if (pathname === "/app/adt" || pathname.startsWith("/app/adt/")) {
    return "adt";
  }
  if (pathname === "/app/opd" || pathname.startsWith("/app/opd/")) {
    return "opd";
  }
  if (pathname === "/app/nursing" || pathname.startsWith("/app/nursing/")) {
    return "nursing";
  }
  if (pathname === "/app/pharmacy" || pathname.startsWith("/app/pharmacy/")) {
    return "pharmacy";
  }
  if (pathname === "/app/billing" || pathname.startsWith("/app/billing/")) {
    return "billing";
  }
  if (pathname === "/app/insurance" || pathname.startsWith("/app/insurance/")) {
    return "insurance";
  }
  if (pathname === "/app/imports" || pathname.startsWith("/app/imports/")) {
    return "imports";
  }
  if (pathname === "/app/admin/audit" || pathname.startsWith("/app/admin/audit/")) {
    return "auditLog";
  }
  if (pathname === "/app/org-units" || pathname.startsWith("/app/org-units/")) {
    return "orgUnits";
  }
  if (
    pathname === "/app/admin/users" ||
    pathname.startsWith("/app/admin/users/")
  ) {
    return "adminUsers";
  }
  if (pathname === "/app/settings" || pathname.startsWith("/app/settings/")) {
    return "settings";
  }
  return null;
}
