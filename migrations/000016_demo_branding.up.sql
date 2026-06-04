-- Meaningful demo display names + second hospital site for existing databases that already ran older seeds.
-- Safe to re-run shape: updates by slug/code/MRN only.

UPDATE tenants
SET name = 'UnifiedCare Hospitals — Demo Workspace'
WHERE slug = 'demo';

UPDATE org_units ou
SET name = 'South Region Command Centre'
FROM tenants t
WHERE ou.tenant_id = t.id AND t.slug = 'demo' AND ou.path = 'demo.main';

UPDATE hospital_chains
SET name = 'UnifiedCare Multi-Specialty Network'
WHERE slug = 'demo-chain';

UPDATE hospitals h
SET name = 'UnifiedCare Institute — Bengaluru Central Campus'
FROM hospital_chains hc
WHERE h.chain_id = hc.id AND hc.slug = 'demo-chain' AND h.code = 'MAIN' AND h.deleted_at IS NULL;

INSERT INTO hospitals (chain_id, name, code)
SELECT hc.id, 'UnifiedCare Clinic — Whitefield OPD & Day Surgery', 'WHITE'
FROM hospital_chains hc
JOIN tenants t ON t.id = hc.tenant_id
WHERE t.slug = 'demo' AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
ON CONFLICT (chain_id, code) DO NOTHING;

UPDATE patients SET display_name = 'Meera Krishnan'
WHERE external_registration_no = 'DEMO-1001' AND deleted_at IS NULL;

UPDATE patients SET display_name = 'Arjun Malhotra'
WHERE external_registration_no = 'DEMO-1002' AND deleted_at IS NULL;

UPDATE patients SET display_name = 'Venkatesh Iyer'
WHERE external_registration_no = 'DEMO-1003' AND deleted_at IS NULL;

UPDATE patients SET display_name = 'Kavitha Sundaram'
WHERE external_registration_no = 'DEMO-1004' AND deleted_at IS NULL;

UPDATE patients SET display_name = 'Rohan Deshpande'
WHERE external_registration_no = 'DEMO-1005' AND deleted_at IS NULL;

UPDATE patient_import_batches b
SET original_filename = 'unifiedcare-sample-import.csv'
WHERE b.original_filename = 'demo-seed-import.csv'
  AND EXISTS (
    SELECT 1 FROM tenants t
    WHERE t.id = b.tenant_id AND t.slug = 'demo'
  );
