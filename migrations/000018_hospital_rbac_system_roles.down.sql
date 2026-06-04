WITH demo_main AS (
    SELECT h.id AS hospital_id
    FROM hospitals h
    JOIN hospital_chains hc ON hc.id = h.chain_id AND hc.deleted_at IS NULL
    JOIN tenants t ON t.id = hc.tenant_id AND t.slug = 'demo'
    WHERE hc.slug = 'demo-chain'
      AND h.code = 'MAIN'
      AND h.deleted_at IS NULL
)
DELETE FROM hospital_rbac_assignments a
USING demo_main dm
WHERE a.hospital_id = dm.hospital_id
  AND a.auth_user_id IN (
      'a2000000-0000-4000-8000-000000000001'::uuid,
      'a2000000-0000-4000-8000-000000000002'::uuid,
      'a2000000-0000-4000-8000-000000000003'::uuid,
      'a2000000-0000-4000-8000-000000000004'::uuid,
      'a2000000-0000-4000-8000-000000000010'::uuid,
      'a2000000-0000-4000-8000-000000000011'::uuid,
      'a2000000-0000-4000-8000-000000000012'::uuid,
      'a2000000-0000-4000-8000-000000000013'::uuid
  );

DELETE FROM hospital_rbac_roles
WHERE is_system = true
  AND slug IN ('clinical_staff', 'billing_desk', 'lab_desk', 'pharmacy_desk');
