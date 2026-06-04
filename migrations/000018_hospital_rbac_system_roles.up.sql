-- Add built-in hospital-scoped operational roles for existing hospitals and
-- map the seeded demo operators onto hospital-specific assignments.

WITH role_specs(slug, name, description) AS (
    VALUES
        ('clinical_staff', 'Clinical operations staff', 'Operational access for clinical, nursing, OPD, and reporting workflows at this site.'),
        ('billing_desk', 'Billing desk', 'Billing and cashier access for this site.'),
        ('lab_desk', 'Laboratory desk', 'Laboratory worklist and result-entry access for this site.'),
        ('pharmacy_desk', 'Pharmacy desk', 'Medication queue and dispensing access for this site.')
)
INSERT INTO hospital_rbac_roles (tenant_id, hospital_id, name, slug, description, is_system, active)
SELECT hc.tenant_id, h.id, rs.name, rs.slug, rs.description, true, true
FROM hospitals h
JOIN hospital_chains hc ON hc.id = h.chain_id AND hc.deleted_at IS NULL
CROSS JOIN role_specs rs
WHERE h.deleted_at IS NULL
ON CONFLICT (hospital_id, slug) DO UPDATE
SET name = EXCLUDED.name,
    description = EXCLUDED.description,
    is_system = true,
    active = true,
    deleted_at = NULL,
    updated_at = now();

WITH grant_specs(slug, permission_key) AS (
    VALUES
        ('clinical_staff', 'core.hospital_staff'),
        ('billing_desk', 'core.hospital_staff'),
        ('billing_desk', 'core.billing_desk'),
        ('lab_desk', 'core.hospital_staff'),
        ('lab_desk', 'core.lab_desk'),
        ('pharmacy_desk', 'core.hospital_staff'),
        ('pharmacy_desk', 'core.pharmacy_desk')
)
INSERT INTO hospital_rbac_grants (role_id, permission_key)
SELECT r.id, gs.permission_key
FROM hospital_rbac_roles r
JOIN grant_specs gs ON gs.slug = r.slug
WHERE r.is_system = true
  AND r.deleted_at IS NULL
ON CONFLICT (role_id, permission_key) DO NOTHING;

WITH demo_main AS (
    SELECT r.id AS role_id, r.tenant_id, r.hospital_id, r.slug
    FROM hospital_rbac_roles r
    JOIN hospitals h ON h.id = r.hospital_id AND h.deleted_at IS NULL
    JOIN hospital_chains hc ON hc.id = h.chain_id AND hc.deleted_at IS NULL
    JOIN tenants t ON t.id = hc.tenant_id AND t.slug = 'demo'
    WHERE hc.slug = 'demo-chain'
      AND h.code = 'MAIN'
      AND r.deleted_at IS NULL
), assignment_specs(auth_user_id, role_slug) AS (
    VALUES
        ('a2000000-0000-4000-8000-000000000001'::uuid, 'hospital_master'),
        ('a2000000-0000-4000-8000-000000000002'::uuid, 'clinical_staff'),
        ('a2000000-0000-4000-8000-000000000003'::uuid, 'billing_desk'),
        ('a2000000-0000-4000-8000-000000000004'::uuid, 'lab_desk'),
        ('a2000000-0000-4000-8000-000000000010'::uuid, 'clinical_staff'),
        ('a2000000-0000-4000-8000-000000000011'::uuid, 'clinical_staff'),
        ('a2000000-0000-4000-8000-000000000012'::uuid, 'pharmacy_desk'),
        ('a2000000-0000-4000-8000-000000000013'::uuid, 'clinical_staff')
)
INSERT INTO hospital_rbac_assignments (tenant_id, hospital_id, auth_user_id, role_id)
SELECT dm.tenant_id, dm.hospital_id, a.auth_user_id, dm.role_id
FROM demo_main dm
JOIN assignment_specs a ON a.role_slug = dm.slug
ON CONFLICT (hospital_id, auth_user_id, role_id) DO NOTHING;
