"use client";

import { useQuery } from "@tanstack/react-query";
import { useWorkspace } from "@/context/workspace-context";
import { gatewayJson } from "@/lib/client-fetch";
import type { HospitalRBACMyPermissions } from "@/types/api";

export const PermHospitalStaff = "core.hospital_staff";
export const PermBillingDesk = "core.billing_desk";
export const PermLabDesk = "core.lab_desk";
export const PermPharmacyDesk = "core.pharmacy_desk";
export const PermRBACManage = "core.rbac_manage";

export function useHospitalPermissions(userId?: string | null) {
  const ws = useWorkspace();
  const hospitalId = ws.hospitalId;

  return useQuery({
    queryKey: ["hospital-my-permissions", hospitalId, userId],
    enabled: !!hospitalId && !!userId,
    queryFn: () =>
      gatewayJson<HospitalRBACMyPermissions>(
        `v1/hospitals/${hospitalId}/rbac/my-permissions`,
      ),
  });
}
