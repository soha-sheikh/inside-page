-- Rich demo narrative: patients, ATD, labs, bills (MRN prefix DEMO- for cleanup).
-- Depends on demo tenant, MAIN hospital, and service_catalog from 000007.

-- Patients (walk-in style); DEMO-1001 (Meera) is linked to auth patient@demo.local for portal RBAC demos.
INSERT INTO patients (
    id, tenant_id, hospital_id, chain_id, external_registration_no, display_name, phone_norm,
    date_of_birth, gender, city_name, state_name, country_name, pincode, source, auth_user_id
)
SELECT
    'a1000000-0000-4000-8000-000000000001'::uuid,
    t.id, h.id, hc.id,
    'DEMO-1001', 'Meera Krishnan', '919876543210',
    '1988-04-12', 'female', 'Bengaluru', 'KA', 'IN', '560001', 'walk_in',
    'a2000000-0000-4000-8000-000000000005'::uuid
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'MAIN' AND h.deleted_at IS NULL
WHERE t.slug = 'demo'
  AND NOT EXISTS (
      SELECT 1 FROM patients p
      WHERE p.hospital_id = h.id AND p.external_registration_no = 'DEMO-1001' AND p.deleted_at IS NULL);

INSERT INTO patients (
    id, tenant_id, hospital_id, chain_id, external_registration_no, display_name, phone_norm,
    date_of_birth, gender, city_name, state_name, country_name, pincode, source
)
SELECT
    'a1000000-0000-4000-8000-000000000002'::uuid,
    t.id, h.id, hc.id,
    'DEMO-1002', 'Arjun Malhotra', '919811122233',
    '1995-08-20', 'male', 'Mysuru', 'KA', 'IN', '570001', 'walk_in'
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'MAIN' AND h.deleted_at IS NULL
WHERE t.slug = 'demo'
  AND NOT EXISTS (
      SELECT 1 FROM patients p
      WHERE p.hospital_id = h.id AND p.external_registration_no = 'DEMO-1002' AND p.deleted_at IS NULL);

INSERT INTO patients (
    id, tenant_id, hospital_id, chain_id, external_registration_no, display_name, phone_norm,
    date_of_birth, gender, city_name, state_name, country_name, source
)
SELECT
    'a1000000-0000-4000-8000-000000000003'::uuid,
    t.id, h.id, hc.id,
    'DEMO-1003', 'Venkatesh Iyer', '919833344455',
    '1972-11-03', 'male', 'Chennai', 'TN', 'IN', 'walk_in'
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'MAIN' AND h.deleted_at IS NULL
WHERE t.slug = 'demo'
  AND NOT EXISTS (
      SELECT 1 FROM patients p
      WHERE p.hospital_id = h.id AND p.external_registration_no = 'DEMO-1003' AND p.deleted_at IS NULL);

INSERT INTO patients (
    id, tenant_id, hospital_id, chain_id, external_registration_no, display_name, phone_norm,
    date_of_birth, gender, city_name, state_name, country_name, source
)
SELECT
    'a1000000-0000-4000-8000-000000000004'::uuid,
    t.id, h.id, hc.id,
    'DEMO-1004', 'Kavitha Sundaram', '919844455566',
    '2001-01-30', 'female', 'Kochi', 'KL', 'IN', 'walk_in'
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'MAIN' AND h.deleted_at IS NULL
WHERE t.slug = 'demo'
  AND NOT EXISTS (
      SELECT 1 FROM patients p
      WHERE p.hospital_id = h.id AND p.external_registration_no = 'DEMO-1004' AND p.deleted_at IS NULL);

INSERT INTO patients (
    id, tenant_id, hospital_id, chain_id, external_registration_no, display_name, phone_norm,
    date_of_birth, gender, city_name, state_name, country_name, source
)
SELECT
    'a1000000-0000-4000-8000-000000000005'::uuid,
    t.id, h.id, hc.id,
    'DEMO-1005', 'Rohan Deshpande', '919855566677',
    '1990-07-14', 'male', 'Hyderabad', 'TG', 'IN', 'walk_in'
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'MAIN' AND h.deleted_at IS NULL
WHERE t.slug = 'demo'
  AND NOT EXISTS (
      SELECT 1 FROM patients p
      WHERE p.hospital_id = h.id AND p.external_registration_no = 'DEMO-1005' AND p.deleted_at IS NULL);

-- ATD: discharged encounter (Meera) + open encounter (Arjun)
INSERT INTO patient_encounters (
    id, tenant_id, hospital_id, patient_id, admitted_at, discharged_at, clinical_notes
)
SELECT
    'e1000000-0000-4000-8000-000000000001'::uuid,
    t.id, h.id, 'a1000000-0000-4000-8000-000000000001'::uuid,
    now() - interval '6 days',
    now() - interval '5 days',
    'Stable vitals; IV antibiotics day 1–3; discharge instructions given.'
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'MAIN' AND h.deleted_at IS NULL
WHERE t.slug = 'demo'
  AND NOT EXISTS (SELECT 1 FROM patient_encounters WHERE id = 'e1000000-0000-4000-8000-000000000001'::uuid);

INSERT INTO patient_encounters (
    id, tenant_id, hospital_id, patient_id, admitted_at, discharged_at, clinical_notes
)
SELECT
    'e1000000-0000-4000-8000-000000000002'::uuid,
    t.id, h.id, 'a1000000-0000-4000-8000-000000000002'::uuid,
    now() - interval '8 hours',
    NULL,
    'Observation; pending labs.'
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'MAIN' AND h.deleted_at IS NULL
WHERE t.slug = 'demo'
  AND NOT EXISTS (SELECT 1 FROM patient_encounters WHERE id = 'e1000000-0000-4000-8000-000000000002'::uuid);

-- Labs: completed CBC for Meera; pending orders for Arjun and Venkatesh
INSERT INTO lab_orders (
    id, tenant_id, hospital_id, patient_id, encounter_id, test_code, test_name, status, result_text,
    ordered_at, completed_at
)
SELECT
    'c1000000-0000-4000-8000-000000000001'::uuid,
    t.id, h.id, 'a1000000-0000-4000-8000-000000000001'::uuid,
    'e1000000-0000-4000-8000-000000000001'::uuid,
    'CBC', 'Complete Blood Count', 'completed',
    'WBC 8.2 / RBC 4.7 / Hb 13.1 / Plt 240 — within reference range.',
    now() - interval '5 days 2 hours',
    now() - interval '5 days 1 hour'
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'MAIN' AND h.deleted_at IS NULL
WHERE t.slug = 'demo'
  AND NOT EXISTS (SELECT 1 FROM lab_orders WHERE id = 'c1000000-0000-4000-8000-000000000001'::uuid);

INSERT INTO lab_orders (id, tenant_id, hospital_id, patient_id, encounter_id, test_code, test_name, status, ordered_at)
SELECT
    'c1000000-0000-4000-8000-000000000002'::uuid,
    t.id, h.id, 'a1000000-0000-4000-8000-000000000002'::uuid,
    'e1000000-0000-4000-8000-000000000002'::uuid,
    'LFT', 'Liver Function Panel', 'ordered',
    now() - interval '2 hours'
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'MAIN' AND h.deleted_at IS NULL
WHERE t.slug = 'demo'
  AND NOT EXISTS (SELECT 1 FROM lab_orders WHERE id = 'c1000000-0000-4000-8000-000000000002'::uuid);

INSERT INTO lab_orders (id, tenant_id, hospital_id, patient_id, encounter_id, test_code, test_name, status, ordered_at)
SELECT
    'c1000000-0000-4000-8000-000000000003'::uuid,
    t.id, h.id, 'a1000000-0000-4000-8000-000000000003'::uuid,
    NULL,
    'CBC', 'Complete Blood Count', 'ordered',
    now() - interval '30 minutes'
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'MAIN' AND h.deleted_at IS NULL
WHERE t.slug = 'demo'
  AND NOT EXISTS (SELECT 1 FROM lab_orders WHERE id = 'c1000000-0000-4000-8000-000000000003'::uuid);

-- Draft bill (Kavitha): IPD bed 1 day
INSERT INTO patient_bills (
    id, tenant_id, hospital_id, patient_id, encounter_id, bill_no, status,
    subtotal_cents, tax_cents, total_cents, issued_at, paid_at
)
SELECT
    'b1000000-0000-4000-8000-000000000001'::uuid,
    t.id, h.id, 'a1000000-0000-4000-8000-000000000004'::uuid,
    NULL,
    'DEMO-INV-DRAFT-001', 'draft',
    250000, 0, 250000,
    NULL, NULL
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'MAIN' AND h.deleted_at IS NULL
WHERE t.slug = 'demo'
  AND NOT EXISTS (SELECT 1 FROM patient_bills WHERE id = 'b1000000-0000-4000-8000-000000000001'::uuid);

INSERT INTO patient_bill_lines (id, bill_id, line_no, description, quantity, unit_price_cents, line_total_cents, service_catalog_id)
SELECT
    gen_random_uuid(),
    'b1000000-0000-4000-8000-000000000001'::uuid,
    1,
    sc.name,
    1,
    sc.unit_price_cents,
    sc.unit_price_cents,
    sc.id
FROM service_catalog sc
JOIN hospitals h ON h.id = sc.hospital_id AND h.deleted_at IS NULL
JOIN hospital_chains hc ON hc.id = h.chain_id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN tenants t ON t.id = hc.tenant_id AND t.slug = 'demo'
WHERE sc.code = 'BED-DAY' AND sc.active = TRUE
  AND NOT EXISTS (
      SELECT 1 FROM patient_bill_lines bl
      WHERE bl.bill_id = 'b1000000-0000-4000-8000-000000000001'::uuid AND bl.line_no = 1);

-- Paid bill (Meera): OP consult + CBC, fully settled in cash
INSERT INTO patient_bills (
    id, tenant_id, hospital_id, patient_id, encounter_id, bill_no, status,
    subtotal_cents, tax_cents, total_cents, issued_at, paid_at
)
SELECT
    'b1000000-0000-4000-8000-000000000002'::uuid,
    t.id, h.id, 'a1000000-0000-4000-8000-000000000001'::uuid,
    'e1000000-0000-4000-8000-000000000001'::uuid,
    'DEMO-INV-PAID-001', 'paid',
    80000, 0, 80000,
    now() - interval '5 days',
    now() - interval '5 days' + interval '15 minutes'
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'MAIN' AND h.deleted_at IS NULL
WHERE t.slug = 'demo'
  AND NOT EXISTS (SELECT 1 FROM patient_bills WHERE id = 'b1000000-0000-4000-8000-000000000002'::uuid);

INSERT INTO patient_bill_lines (id, bill_id, line_no, description, quantity, unit_price_cents, line_total_cents, service_catalog_id)
SELECT gen_random_uuid(), 'b1000000-0000-4000-8000-000000000002'::uuid, 1, sc.name, 1, sc.unit_price_cents, sc.unit_price_cents, sc.id
FROM service_catalog sc
JOIN hospitals h ON h.id = sc.hospital_id AND h.deleted_at IS NULL
JOIN hospital_chains hc ON hc.id = h.chain_id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN tenants t ON t.id = hc.tenant_id AND t.slug = 'demo'
WHERE sc.code = 'OP-CONSULT' AND sc.active = TRUE
  AND NOT EXISTS (
      SELECT 1 FROM patient_bill_lines bl
      WHERE bl.bill_id = 'b1000000-0000-4000-8000-000000000002'::uuid AND bl.line_no = 1);

INSERT INTO patient_bill_lines (id, bill_id, line_no, description, quantity, unit_price_cents, line_total_cents, service_catalog_id)
SELECT gen_random_uuid(), 'b1000000-0000-4000-8000-000000000002'::uuid, 2, sc.name, 1, sc.unit_price_cents, sc.unit_price_cents, sc.id
FROM service_catalog sc
JOIN hospitals h ON h.id = sc.hospital_id AND h.deleted_at IS NULL
JOIN hospital_chains hc ON hc.id = h.chain_id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN tenants t ON t.id = hc.tenant_id AND t.slug = 'demo'
WHERE sc.code = 'LAB-CBC' AND sc.active = TRUE
  AND NOT EXISTS (
      SELECT 1 FROM patient_bill_lines bl
      WHERE bl.bill_id = 'b1000000-0000-4000-8000-000000000002'::uuid AND bl.line_no = 2);

INSERT INTO bill_payments (id, bill_id, method, amount_cents, note)
SELECT
    'f1000000-0000-4000-8000-000000000001'::uuid,
    'b1000000-0000-4000-8000-000000000002'::uuid,
    'cash',
    80000,
    'Seed demo: full settlement at discharge desk'
WHERE NOT EXISTS (SELECT 1 FROM bill_payments WHERE id = 'f1000000-0000-4000-8000-000000000001'::uuid);

-- Completed import batch (metadata only; no extra patient rows required)
INSERT INTO patient_import_batches (
    id, tenant_id, hospital_id, original_filename, status,
    row_total, row_inserted, row_skipped, row_failed, parse_errors,
    started_at, completed_at, error_summary
)
SELECT
    'd1000000-0000-4000-8000-000000000001'::uuid,
    t.id, h.id,
    'unifiedcare-sample-import.csv', 'completed',
    120, 118, 2, 0, 0,
    now() - interval '10 days',
    now() - interval '10 days' + interval '4 minutes',
    NULL
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'MAIN' AND h.deleted_at IS NULL
WHERE t.slug = 'demo'
  AND NOT EXISTS (SELECT 1 FROM patient_import_batches WHERE id = 'd1000000-0000-4000-8000-000000000001'::uuid);
