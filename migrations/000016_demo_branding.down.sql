-- Revert branding labels (technical identifiers unchanged).

UPDATE tenants SET name = 'Demo Hospital' WHERE slug = 'demo';

UPDATE org_units ou
SET name = 'Main Campus'
FROM tenants t
WHERE ou.tenant_id = t.id AND t.slug = 'demo' AND ou.path = 'demo.main';

UPDATE hospital_chains SET name = 'Demo Hospital Chain' WHERE slug = 'demo-chain';

UPDATE hospitals h
SET name = 'Main Hospital'
FROM hospital_chains hc
WHERE h.chain_id = hc.id AND hc.slug = 'demo-chain' AND h.code = 'MAIN' AND h.deleted_at IS NULL;

DELETE FROM hospitals h
USING hospital_chains hc, tenants t
WHERE h.chain_id = hc.id AND hc.tenant_id = t.id
  AND t.slug = 'demo' AND hc.slug = 'demo-chain' AND h.code = 'WHITE';

UPDATE patients SET display_name = 'Priya Sharma'
WHERE external_registration_no = 'DEMO-1001' AND deleted_at IS NULL;

UPDATE patients SET display_name = 'Rahul Verma'
WHERE external_registration_no = 'DEMO-1002' AND deleted_at IS NULL;

UPDATE patients SET display_name = 'Arun Iyer'
WHERE external_registration_no = 'DEMO-1003' AND deleted_at IS NULL;

UPDATE patients SET display_name = 'Sunita Nair'
WHERE external_registration_no = 'DEMO-1004' AND deleted_at IS NULL;

UPDATE patients SET display_name = 'Vikram Singh'
WHERE external_registration_no = 'DEMO-1005' AND deleted_at IS NULL;

UPDATE patient_import_batches b
SET original_filename = 'demo-seed-import.csv'
WHERE b.original_filename = 'unifiedcare-sample-import.csv'
  AND EXISTS (SELECT 1 FROM tenants t WHERE t.id = b.tenant_id AND t.slug = 'demo');
