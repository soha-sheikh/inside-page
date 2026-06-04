-- Synthetic E2E seed coverage for operator walkthroughs:
-- beds/census, OPD, pharmacy, nursing, vitals, insurance, richer billing,
-- import-batch lifecycle, hospital-specific RBAC assignments, and audit history.

-- Additional org units so the org chart is not a single-node demo.
INSERT INTO org_units (id, tenant_id, name, path)
SELECT v.id, t.id, v.name, v.path
FROM tenants t
CROSS JOIN (
    VALUES
        ('19000000-0000-4000-8000-000000000001'::uuid, 'UnifiedCare Whitefield campus', 'demo.white'),
        ('19000000-0000-4000-8000-000000000002'::uuid, 'MAIN Ward A', 'demo.main.ward-a'),
        ('19000000-0000-4000-8000-000000000003'::uuid, 'MAIN ICU Step-down', 'demo.main.icu-sd'),
        ('19000000-0000-4000-8000-000000000004'::uuid, 'WHITE Observation Unit', 'demo.white.obs')
) AS v(id, name, path)
WHERE t.slug = 'demo'
  AND NOT EXISTS (
      SELECT 1 FROM org_units ou
      WHERE ou.tenant_id = t.id AND ou.path = v.path AND ou.deleted_at IS NULL
  );

-- WHITE hospital care units for cross-site walkthroughs.
INSERT INTO care_units (id, tenant_id, hospital_id, unit_type, name, code, bed_capacity, active)
SELECT v.id, t.id, h.id, v.unit_type, v.name, v.code, v.bed_capacity, TRUE
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'WHITE' AND h.deleted_at IS NULL
CROSS JOIN (
    VALUES
        ('19010000-0000-4000-8000-000000000001'::uuid, 'ward', 'Observation Ward', 'OBS-WARD', 14),
        ('19010000-0000-4000-8000-000000000002'::uuid, 'icu', 'High Dependency Unit', 'HDU-1', 6),
        ('19010000-0000-4000-8000-000000000003'::uuid, 'ot', 'Day Surgery OT', 'OT-DAY', NULL)
) AS v(id, unit_type, name, code, bed_capacity)
WHERE t.slug = 'demo'
ON CONFLICT (hospital_id, code) DO NOTHING;

-- Copy a practical subset of the charge master to WHITE so revenue/clinical flows work there too.
INSERT INTO service_catalog (
    id, tenant_id, hospital_id, code, name, unit_price_cents, active,
    catalog_kind, icd10_code, icd11_code, snomed_ct, loinc_code, stock_on_hand, default_unit
)
SELECT v.id, t.id, hw.id, src.code, src.name, src.unit_price_cents, TRUE,
       src.catalog_kind, src.icd10_code, src.icd11_code, src.snomed_ct, src.loinc_code,
       GREATEST(src.stock_on_hand, 25), src.default_unit
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals hw ON hw.chain_id = hc.id AND hw.code = 'WHITE' AND hw.deleted_at IS NULL
JOIN hospitals hm ON hm.chain_id = hc.id AND hm.code = 'MAIN' AND hm.deleted_at IS NULL
JOIN (
    VALUES
        ('19040000-0000-4000-8000-000000000001'::uuid, 'OP-CONSULT'),
        ('19040000-0000-4000-8000-000000000002'::uuid, 'LAB-CBC'),
        ('19040000-0000-4000-8000-000000000003'::uuid, 'LAB-LFT'),
        ('19040000-0000-4000-8000-000000000004'::uuid, 'RX-PARA500'),
        ('19040000-0000-4000-8000-000000000005'::uuid, 'RX-AMOX500'),
        ('19040000-0000-4000-8000-000000000006'::uuid, 'WARD-A-DAY')
) AS v(id, code) ON TRUE
JOIN service_catalog src ON src.hospital_id = hm.id AND src.code = v.code
WHERE t.slug = 'demo'
ON CONFLICT (hospital_id, code) DO NOTHING;

-- Bed map for MAIN and WHITE.
INSERT INTO beds (id, tenant_id, hospital_id, care_unit_id, bed_number, status, active)
SELECT v.id, t.id, h.id, cu.id, v.bed_number, v.status, TRUE
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'MAIN' AND h.deleted_at IS NULL
JOIN care_units cu ON cu.hospital_id = h.id
JOIN (
    VALUES
        ('19020000-0000-4000-8000-000000000001'::uuid, 'WARD-A', 'WARD-A-01', 'available'),
        ('19020000-0000-4000-8000-000000000002'::uuid, 'WARD-A', 'WARD-A-02', 'available'),
        ('19020000-0000-4000-8000-000000000003'::uuid, 'WARD-A', 'WARD-A-03', 'maintenance'),
        ('19020000-0000-4000-8000-000000000004'::uuid, 'WARD-B', 'WARD-B-01', 'occupied'),
        ('19020000-0000-4000-8000-000000000005'::uuid, 'WARD-B', 'WARD-B-02', 'available'),
        ('19020000-0000-4000-8000-000000000006'::uuid, 'ICU-SD', 'ICU-SD-01', 'occupied'),
        ('19020000-0000-4000-8000-000000000007'::uuid, 'ICU-SD', 'ICU-SD-02', 'available'),
        ('19020000-0000-4000-8000-000000000008'::uuid, 'ICU-CRIT', 'ICU-CRIT-01', 'maintenance')
) AS v(id, care_unit_code, bed_number, status) ON cu.code = v.care_unit_code
WHERE t.slug = 'demo'
ON CONFLICT (care_unit_id, bed_number) DO NOTHING;

INSERT INTO beds (id, tenant_id, hospital_id, care_unit_id, bed_number, status, active)
SELECT v.id, t.id, h.id, cu.id, v.bed_number, v.status, TRUE
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'WHITE' AND h.deleted_at IS NULL
JOIN care_units cu ON cu.hospital_id = h.id
JOIN (
    VALUES
        ('19030000-0000-4000-8000-000000000001'::uuid, 'OBS-WARD', 'OBS-01', 'occupied'),
        ('19030000-0000-4000-8000-000000000002'::uuid, 'OBS-WARD', 'OBS-02', 'available'),
        ('19030000-0000-4000-8000-000000000003'::uuid, 'HDU-1', 'HDU-01', 'available')
) AS v(id, care_unit_code, bed_number, status) ON cu.code = v.care_unit_code
WHERE t.slug = 'demo'
ON CONFLICT (care_unit_id, bed_number) DO NOTHING;

-- Richer import-batch lifecycle coverage.
INSERT INTO patient_import_batches (
    id, tenant_id, hospital_id, original_filename, status,
    row_total, row_inserted, row_skipped, row_failed, parse_errors,
    started_at, completed_at, error_summary
)
SELECT v.id, t.id, h.id, v.filename, v.status,
       v.row_total, v.row_inserted, v.row_skipped, v.row_failed, v.parse_errors,
       v.started_at, v.completed_at, v.error_summary
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN (
    VALUES
        ('19050000-0000-4000-8000-000000000001'::uuid, 'MAIN', 'batch-pending-main.csv', 'pending', 64, 0, 0, 0, 0, now() - interval '25 minutes', NULL, NULL),
        ('19050000-0000-4000-8000-000000000002'::uuid, 'MAIN', 'batch-processing-main.csv', 'processing', 210, 128, 4, 0, 1, now() - interval '12 minutes', NULL, 'Normalization pass still running'),
        ('19050000-0000-4000-8000-000000000003'::uuid, 'WHITE', 'batch-failed-white.csv', 'failed', 42, 0, 0, 42, 12, now() - interval '2 days', now() - interval '2 days' + interval '90 seconds', 'Header mismatch: expected mobile_no / patient_name'),
        ('19050000-0000-4000-8000-000000000004'::uuid, 'WHITE', 'batch-completed-white.csv', 'completed', 58, 56, 2, 0, 0, now() - interval '4 days', now() - interval '4 days' + interval '3 minutes', NULL),
        ('19050000-0000-4000-8000-000000000005'::uuid, 'MAIN', 'batch-completed-main-e2e.csv', 'completed', 96, 94, 2, 0, 0, now() - interval '3 days', now() - interval '3 days' + interval '5 minutes', NULL)
) AS v(id, hospital_code, filename, status, row_total, row_inserted, row_skipped, row_failed, parse_errors, started_at, completed_at, error_summary) ON TRUE
JOIN hospitals h ON h.chain_id = hc.id AND h.code = v.hospital_code AND h.deleted_at IS NULL
WHERE t.slug = 'demo'
ON CONFLICT (id) DO NOTHING;

-- Extra patient records for active hospital workflows.
INSERT INTO patients (
    id, tenant_id, hospital_id, chain_id, import_batch_id, external_registration_no, display_name,
    phone_norm, contact_email, date_of_birth, gender, city_name, state_name, country_name,
    pincode, source, registration_type
)
SELECT v.id, t.id, h.id, hc.id, v.import_batch_id, v.mrn, v.display_name,
       v.phone_norm, v.contact_email, v.dob, v.gender, v.city_name, v.state_name,
       v.country_name, v.pincode, v.source, v.registration_type
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN (
    VALUES
        ('19060000-0000-4000-8000-000000000001'::uuid, 'MAIN', NULL::uuid, 'DEMO-1006', 'Nisha Verma', '919866600001', 'nisha.verma@demo.local', '1992-02-14'::date, 'female', 'Bengaluru', 'KA', 'IN', '560037', 'walk_in', 'opd'),
        ('19060000-0000-4000-8000-000000000002'::uuid, 'MAIN', NULL::uuid, 'DEMO-1007', 'Imran Qureshi', '919866600002', 'imran.qureshi@demo.local', '1984-09-09'::date, 'male', 'Bengaluru', 'KA', 'IN', '560095', 'walk_in', 'emergency'),
        ('19060000-0000-4000-8000-000000000003'::uuid, 'MAIN', '19050000-0000-4000-8000-000000000005'::uuid, 'DEMO-1008', 'Sheet Import - Leena Bhat', '919866600003', 'leena.bhat@demo.local', '1978-11-28'::date, 'female', 'Tumakuru', 'KA', 'IN', '572101', 'bulk_import', 'corporate'),
        ('19070000-0000-4000-8000-000000000001'::uuid, 'WHITE', NULL::uuid, 'WHITE-2001', 'Shreya Das', '919877700001', 'shreya.das@demo.local', '1999-06-02'::date, 'female', 'Bengaluru', 'KA', 'IN', '560066', 'walk_in', 'emergency'),
        ('19070000-0000-4000-8000-000000000002'::uuid, 'WHITE', '19050000-0000-4000-8000-000000000004'::uuid, 'WHITE-2002', 'Caleb Dsouza', '919877700002', 'caleb.dsouza@demo.local', '1987-01-17'::date, 'male', 'Bengaluru', 'KA', 'IN', '560048', 'bulk_import', 'opd'),
        ('19070000-0000-4000-8000-000000000003'::uuid, 'WHITE', '19050000-0000-4000-8000-000000000004'::uuid, 'WHITE-2003', 'Farah Siddiqui', '919877700003', 'farah.siddiqui@demo.local', '1975-03-05'::date, 'female', 'Bengaluru', 'KA', 'IN', '560067', 'bulk_import', 'corporate')
) AS v(id, hospital_code, import_batch_id, mrn, display_name, phone_norm, contact_email, dob, gender, city_name, state_name, country_name, pincode, source, registration_type) ON TRUE
JOIN hospitals h ON h.chain_id = hc.id AND h.code = v.hospital_code AND h.deleted_at IS NULL
WHERE t.slug = 'demo'
ON CONFLICT (id) DO NOTHING;

-- OPD appointment coverage across status states.
INSERT INTO opd_appointments (
    id, tenant_id, hospital_id, patient_id, scheduled_at, duration_minutes, status,
    chief_complaint, department, provider_name, token_no, created_at, updated_at
)
SELECT v.id, t.id, h.id, v.patient_id, v.scheduled_at, v.duration_minutes, v.status,
       v.chief_complaint, v.department, v.provider_name, v.token_no, v.created_at, v.updated_at
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN (
    VALUES
        ('19080000-0000-4000-8000-000000000001'::uuid, 'MAIN', '19060000-0000-4000-8000-000000000001'::uuid, now() + interval '2 hours', 20, 'scheduled', 'Knee pain follow-up', 'Orthopaedics', 'Dr Harini Rao', 18, now() - interval '2 hours', now() - interval '2 hours'),
        ('19080000-0000-4000-8000-000000000002'::uuid, 'MAIN', '19060000-0000-4000-8000-000000000002'::uuid, now() - interval '45 minutes', 30, 'checked_in', 'Acute breathlessness', 'Emergency medicine', 'Dr Vivek Menon', 19, now() - interval '90 minutes', now() - interval '30 minutes'),
        ('19080000-0000-4000-8000-000000000003'::uuid, 'MAIN', '19060000-0000-4000-8000-000000000001'::uuid, now() - interval '1 day 2 hours', 25, 'completed', 'Post-op review and dizziness', 'General medicine', 'Dr Sahana Iyer', 11, now() - interval '1 day 4 hours', now() - interval '1 day'),
        ('19080000-0000-4000-8000-000000000004'::uuid, 'WHITE', '19070000-0000-4000-8000-000000000001'::uuid, now() + interval '5 hours', 15, 'cancelled', 'Suture review', 'Day surgery', 'Dr Aravind Shah', 3, now() - interval '3 hours', now() - interval '2 hours'),
        ('19080000-0000-4000-8000-000000000005'::uuid, 'WHITE', '19070000-0000-4000-8000-000000000002'::uuid, now() - interval '1 day 30 minutes', 20, 'no_show', 'BP review', 'Internal medicine', 'Dr Zeba Khan', 7, now() - interval '2 days', now() - interval '1 day')
) AS v(id, hospital_code, patient_id, scheduled_at, duration_minutes, status, chief_complaint, department, provider_name, token_no, created_at, updated_at) ON TRUE
JOIN hospitals h ON h.chain_id = hc.id AND h.code = v.hospital_code AND h.deleted_at IS NULL
WHERE t.slug = 'demo'
ON CONFLICT (id) DO NOTHING;

-- New encounters plus richer state on the existing open admission.
INSERT INTO patient_encounters (
    id, tenant_id, hospital_id, patient_id, admitted_at, discharged_at, clinical_notes,
    created_at, updated_at, admission_type, current_care_unit_id, current_bed_id,
    expected_discharge_date, source_opd_appointment_id
)
SELECT v.id, t.id, h.id, v.patient_id, v.admitted_at, v.discharged_at, v.clinical_notes,
       v.created_at, v.updated_at, v.admission_type, cu.id, b.id, v.expected_discharge_date, v.source_opd_appointment_id
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN (
    VALUES
        ('19090000-0000-4000-8000-000000000001'::uuid, 'MAIN', '19060000-0000-4000-8000-000000000001'::uuid, now() - interval '18 hours', NULL::timestamptz, 'Admitted from OPD for observation after recurrent dizziness.', now() - interval '18 hours', now() - interval '2 hours', 'elective', 'WARD-B', 'WARD-B-01', current_date + 2, '19080000-0000-4000-8000-000000000003'::uuid),
        ('19090000-0000-4000-8000-000000000002'::uuid, 'WHITE', '19070000-0000-4000-8000-000000000001'::uuid, now() - interval '4 hours', NULL::timestamptz, 'Observation after day-surgery nausea and dehydration.', now() - interval '4 hours', now() - interval '20 minutes', 'emergency', 'OBS-WARD', 'OBS-01', current_date + 1, NULL::uuid),
        ('19090000-0000-4000-8000-000000000003'::uuid, 'WHITE', '19070000-0000-4000-8000-000000000002'::uuid, now() - interval '3 days', now() - interval '2 days 6 hours', 'Short stay for chest pain rule-out. Discharged stable.', now() - interval '3 days', now() - interval '2 days 6 hours', 'routine', NULL, NULL, NULL::date, NULL::uuid)
) AS v(id, hospital_code, patient_id, admitted_at, discharged_at, clinical_notes, created_at, updated_at, admission_type, care_unit_code, bed_number, expected_discharge_date, source_opd_appointment_id) ON TRUE
JOIN hospitals h ON h.chain_id = hc.id AND h.code = v.hospital_code AND h.deleted_at IS NULL
LEFT JOIN care_units cu ON cu.hospital_id = h.id AND cu.code = v.care_unit_code
LEFT JOIN beds b ON b.hospital_id = h.id AND b.bed_number = v.bed_number
WHERE t.slug = 'demo'
ON CONFLICT (id) DO NOTHING;

UPDATE patient_encounters e
SET admission_type = 'emergency',
    current_care_unit_id = cu.id,
    current_bed_id = b.id,
    expected_discharge_date = current_date + 1,
    updated_at = now()
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'MAIN' AND h.deleted_at IS NULL
JOIN care_units cu ON cu.hospital_id = h.id AND cu.code = 'ICU-SD'
JOIN beds b ON b.hospital_id = h.id AND b.bed_number = 'ICU-SD-01'
WHERE t.slug = 'demo'
  AND e.id = 'e1000000-0000-4000-8000-000000000002'::uuid;

-- Transfer and placement history.
INSERT INTO encounter_location_events (
    id, encounter_id, from_care_unit_id, to_care_unit_id, occurred_at, note, from_bed_id, to_bed_id
)
SELECT v.id, v.encounter_id, cu_from.id, cu_to.id, v.occurred_at, v.note, bed_from.id, bed_to.id
FROM (
    VALUES
        ('190a0000-0000-4000-8000-000000000001'::uuid, 'e1000000-0000-4000-8000-000000000002'::uuid, 'WARD-A', 'WARD-A', now() - interval '8 hours', 'Admitted from ED to Ward A for initial observation.', NULL::text, 'WARD-A-02'),
        ('190a0000-0000-4000-8000-000000000002'::uuid, 'e1000000-0000-4000-8000-000000000002'::uuid, 'WARD-A', 'ICU-SD', now() - interval '3 hours', 'Escalated for oxygen support and closer monitoring.', 'WARD-A-02', 'ICU-SD-01'),
        ('190a0000-0000-4000-8000-000000000003'::uuid, '19090000-0000-4000-8000-000000000001'::uuid, NULL::text, 'WARD-B', now() - interval '18 hours', 'Admitted from OPD observation bay.', NULL::text, 'WARD-B-01'),
        ('190a0000-0000-4000-8000-000000000004'::uuid, '19090000-0000-4000-8000-000000000002'::uuid, NULL::text, 'OBS-WARD', now() - interval '4 hours', 'Placed in observation bed after procedure.', NULL::text, 'OBS-01')
) AS v(id, encounter_id, from_care_unit_code, to_care_unit_code, occurred_at, note, from_bed_number, to_bed_number)
LEFT JOIN patient_encounters e ON e.id = v.encounter_id
LEFT JOIN care_units cu_from ON cu_from.hospital_id = e.hospital_id AND cu_from.code = v.from_care_unit_code
LEFT JOIN care_units cu_to ON cu_to.hospital_id = e.hospital_id AND cu_to.code = v.to_care_unit_code
LEFT JOIN beds bed_from ON bed_from.hospital_id = e.hospital_id AND bed_from.bed_number = v.from_bed_number
LEFT JOIN beds bed_to ON bed_to.hospital_id = e.hospital_id AND bed_to.bed_number = v.to_bed_number
WHERE NOT EXISTS (
    SELECT 1 FROM encounter_location_events x WHERE x.id = v.id
);

-- Vital sign trendlines for discharge summary and bedside review.
INSERT INTO vital_signs (
    id, tenant_id, hospital_id, patient_id, encounter_id, recorded_at,
    temperature_c, pulse_bpm, bp_systolic, bp_diastolic, respiratory_rate,
    spo2_percent, weight_kg, height_cm, blood_sugar_mg_dl, notes, recorded_by
)
SELECT v.id, t.id, h.id, v.patient_id, v.encounter_id, v.recorded_at,
       v.temperature_c, v.pulse_bpm, v.bp_systolic, v.bp_diastolic, v.respiratory_rate,
       v.spo2_percent, v.weight_kg, v.height_cm, v.blood_sugar_mg_dl, v.notes, v.recorded_by
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN (
    VALUES
        ('190b0000-0000-4000-8000-000000000001'::uuid, 'MAIN', 'a1000000-0000-4000-8000-000000000001'::uuid, 'e1000000-0000-4000-8000-000000000001'::uuid, now() - interval '5 days 5 hours', 37.1::numeric, 86, 118, 76, 18, 98.0::numeric, 61.5::numeric, 162.0::numeric, 102.0::numeric, 'Admission baseline stable.', 'Nurse Anita'),
        ('190b0000-0000-4000-8000-000000000002'::uuid, 'MAIN', 'a1000000-0000-4000-8000-000000000001'::uuid, 'e1000000-0000-4000-8000-000000000001'::uuid, now() - interval '5 days 1 hour', 36.8::numeric, 80, 116, 74, 17, 99.0::numeric, 61.5::numeric, 162.0::numeric, 98.0::numeric, 'Discharge morning obs.', 'Nurse Anita'),
        ('190b0000-0000-4000-8000-000000000003'::uuid, 'MAIN', 'a1000000-0000-4000-8000-000000000002'::uuid, 'e1000000-0000-4000-8000-000000000002'::uuid, now() - interval '7 hours', 37.8::numeric, 108, 138, 88, 24, 93.0::numeric, 72.0::numeric, 175.0::numeric, 146.0::numeric, 'Breathless on arrival.', 'Nurse Diya'),
        ('190b0000-0000-4000-8000-000000000004'::uuid, 'MAIN', 'a1000000-0000-4000-8000-000000000002'::uuid, 'e1000000-0000-4000-8000-000000000002'::uuid, now() - interval '4 hours', 37.2::numeric, 98, 130, 82, 20, 96.0::numeric, 72.0::numeric, 175.0::numeric, 134.0::numeric, 'Improved after transfer to step-down.', 'Nurse Diya'),
        ('190b0000-0000-4000-8000-000000000005'::uuid, 'MAIN', 'a1000000-0000-4000-8000-000000000002'::uuid, 'e1000000-0000-4000-8000-000000000002'::uuid, now() - interval '1 hour', 36.9::numeric, 92, 124, 80, 18, 97.0::numeric, 72.0::numeric, 175.0::numeric, 126.0::numeric, 'Oxygen weaned to nasal cannula.', 'Nurse Diya'),
        ('190b0000-0000-4000-8000-000000000006'::uuid, 'MAIN', '19060000-0000-4000-8000-000000000001'::uuid, '19090000-0000-4000-8000-000000000001'::uuid, now() - interval '10 hours', 36.7::numeric, 84, 118, 72, 16, 99.0::numeric, 58.0::numeric, 160.0::numeric, 96.0::numeric, 'Observation stay trending well.', 'Nurse Kavya'),
        ('190b0000-0000-4000-8000-000000000007'::uuid, 'WHITE', '19070000-0000-4000-8000-000000000001'::uuid, '19090000-0000-4000-8000-000000000002'::uuid, now() - interval '2 hours', 37.4::numeric, 96, 122, 78, 18, 98.0::numeric, 63.0::numeric, 164.0::numeric, 110.0::numeric, 'Post-procedure nausea settling.', 'Nurse Melroy')
) AS v(id, hospital_code, patient_id, encounter_id, recorded_at, temperature_c, pulse_bpm, bp_systolic, bp_diastolic, respiratory_rate, spo2_percent, weight_kg, height_cm, blood_sugar_mg_dl, notes, recorded_by) ON TRUE
JOIN hospitals h ON h.chain_id = hc.id AND h.code = v.hospital_code AND h.deleted_at IS NULL
WHERE t.slug = 'demo'
ON CONFLICT (id) DO NOTHING;

-- Nursing documentation.
INSERT INTO nursing_notes (
    id, tenant_id, hospital_id, encounter_id, note_text, note_type, recorded_by_display, created_at
)
SELECT v.id, t.id, h.id, v.encounter_id, v.note_text, v.note_type, v.recorded_by_display, v.created_at
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN (
    VALUES
        ('190c0000-0000-4000-8000-000000000001'::uuid, 'MAIN', 'e1000000-0000-4000-8000-000000000002'::uuid, 'Initial respiratory assessment completed; accessory muscle use noted.', 'assessment', 'Nurse Diya', now() - interval '6 hours'),
        ('190c0000-0000-4000-8000-000000000002'::uuid, 'MAIN', 'e1000000-0000-4000-8000-000000000002'::uuid, 'Handoff to step-down team with oxygen escalation plan and hourly pulse oximetry.', 'handoff', 'Nurse Diya', now() - interval '3 hours'),
        ('190c0000-0000-4000-8000-000000000003'::uuid, 'MAIN', '19090000-0000-4000-8000-000000000001'::uuid, 'Patient ambulated with minimal assistance after OPD admission.', 'general', 'Nurse Kavya', now() - interval '9 hours'),
        ('190c0000-0000-4000-8000-000000000004'::uuid, 'WHITE', '19090000-0000-4000-8000-000000000002'::uuid, 'Oral fluids tolerated; continue nausea charting.', 'general', 'Nurse Melroy', now() - interval '90 minutes')
) AS v(id, hospital_code, encounter_id, note_text, note_type, recorded_by_display, created_at) ON TRUE
JOIN hospitals h ON h.chain_id = hc.id AND h.code = v.hospital_code AND h.deleted_at IS NULL
WHERE t.slug = 'demo'
ON CONFLICT (id) DO NOTHING;

-- Tie older seeded lab orders back to the catalog and add more status coverage.
UPDATE lab_orders lo
SET service_catalog_id = sc.id
FROM patient_encounters e
JOIN service_catalog sc ON sc.hospital_id = e.hospital_id
WHERE lo.encounter_id = e.id
  AND (
      (lo.id = 'c1000000-0000-4000-8000-000000000001'::uuid AND sc.code = 'LAB-CBC') OR
      (lo.id = 'c1000000-0000-4000-8000-000000000002'::uuid AND sc.code = 'LAB-LFT') OR
      (lo.id = 'c1000000-0000-4000-8000-000000000003'::uuid AND sc.code = 'LAB-CBC')
  );

INSERT INTO lab_orders (
    id, tenant_id, hospital_id, patient_id, encounter_id, service_catalog_id,
    test_code, test_name, status, result_text, ordered_at, completed_at, created_at, updated_at
)
SELECT v.id, t.id, h.id, v.patient_id, v.encounter_id, sc.id,
       v.test_code, v.test_name, v.status, v.result_text, v.ordered_at, v.completed_at, v.created_at, v.updated_at
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN (
    VALUES
        ('190d0000-0000-4000-8000-000000000001'::uuid, 'MAIN', 'a1000000-0000-4000-8000-000000000002'::uuid, 'e1000000-0000-4000-8000-000000000002'::uuid, 'LAB-CMP', 'CMP', 'Comprehensive metabolic panel', 'ordered', NULL::text, now() - interval '90 minutes', NULL::timestamptz, now() - interval '90 minutes', now() - interval '90 minutes'),
        ('190d0000-0000-4000-8000-000000000002'::uuid, 'MAIN', 'a1000000-0000-4000-8000-000000000002'::uuid, 'e1000000-0000-4000-8000-000000000002'::uuid, 'LAB-CRP', 'CRP', 'C-reactive protein', 'completed', 'CRP 11.8 mg/L, mildly elevated.', now() - interval '70 minutes', now() - interval '35 minutes', now() - interval '70 minutes', now() - interval '35 minutes'),
        ('190d0000-0000-4000-8000-000000000003'::uuid, 'MAIN', '19060000-0000-4000-8000-000000000001'::uuid, '19090000-0000-4000-8000-000000000001'::uuid, 'LAB-LIPID', 'LIPID', 'Lipid profile', 'cancelled', NULL::text, now() - interval '14 hours', NULL::timestamptz, now() - interval '14 hours', now() - interval '12 hours'),
        ('190d0000-0000-4000-8000-000000000004'::uuid, 'WHITE', '19070000-0000-4000-8000-000000000001'::uuid, '19090000-0000-4000-8000-000000000002'::uuid, 'LAB-CBC', 'CBC', 'Complete Blood Count', 'ordered', NULL::text, now() - interval '2 hours', NULL::timestamptz, now() - interval '2 hours', now() - interval '2 hours')
) AS v(id, hospital_code, patient_id, encounter_id, catalog_code, test_code, test_name, status, result_text, ordered_at, completed_at, created_at, updated_at) ON TRUE
JOIN hospitals h ON h.chain_id = hc.id AND h.code = v.hospital_code AND h.deleted_at IS NULL
LEFT JOIN service_catalog sc ON sc.hospital_id = h.id AND sc.code = v.catalog_code
WHERE t.slug = 'demo'
ON CONFLICT (id) DO NOTHING;

-- Pharmacy queue state coverage.
INSERT INTO pharmacy_orders (
    id, tenant_id, hospital_id, patient_id, encounter_id, service_catalog_id,
    drug_code, drug_name, dose, route, frequency, quantity_ordered, unit,
    status, ordered_at, dispensed_at, pharmacist_note, created_at, updated_at
)
SELECT v.id, t.id, h.id, v.patient_id, v.encounter_id, sc.id,
       v.drug_code, v.drug_name, v.dose, v.route, v.frequency, v.quantity_ordered, v.unit,
       v.status, v.ordered_at, v.dispensed_at, v.pharmacist_note, v.created_at, v.updated_at
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN (
    VALUES
        ('190e0000-0000-4000-8000-000000000001'::uuid, 'MAIN', 'a1000000-0000-4000-8000-000000000002'::uuid, 'e1000000-0000-4000-8000-000000000002'::uuid, 'RX-PARA500', 'RX-PARA500', 'Paracetamol 500 mg tablet', '500 mg', 'oral', 'TID', 6.0::numeric, 'tablet', 'ordered', now() - interval '85 minutes', NULL::timestamptz, NULL::text, now() - interval '85 minutes', now() - interval '85 minutes'),
        ('190e0000-0000-4000-8000-000000000002'::uuid, 'MAIN', 'a1000000-0000-4000-8000-000000000002'::uuid, 'e1000000-0000-4000-8000-000000000002'::uuid, 'RX-AMOX500', 'RX-AMOX500', 'Amoxicillin 500 mg capsule', '500 mg', 'oral', 'BID', 10.0::numeric, 'capsule', 'verified', now() - interval '2 hours', NULL::timestamptz, 'Renal dosing confirmed.', now() - interval '2 hours', now() - interval '70 minutes'),
        ('190e0000-0000-4000-8000-000000000003'::uuid, 'MAIN', 'a1000000-0000-4000-8000-000000000001'::uuid, 'e1000000-0000-4000-8000-000000000001'::uuid, 'RX-OMEP20', 'RX-OMEP20', 'Omeprazole 20 mg capsule', '20 mg', 'oral', 'OD', 5.0::numeric, 'capsule', 'dispensed', now() - interval '5 days 3 hours', now() - interval '5 days 2 hours', 'Discharge pack handed over.', now() - interval '5 days 3 hours', now() - interval '5 days 2 hours'),
        ('190e0000-0000-4000-8000-000000000004'::uuid, 'MAIN', '19060000-0000-4000-8000-000000000001'::uuid, '19090000-0000-4000-8000-000000000001'::uuid, 'RX-SALB-INH', 'RX-SALB-INH', 'Salbutamol metered-dose inhaler', NULL::text, 'inhaled', 'PRN', 1.0::numeric, 'inhaler', 'cancelled', now() - interval '11 hours', NULL::timestamptz, 'Superseded by observation discharge plan.', now() - interval '11 hours', now() - interval '10 hours'),
        ('190e0000-0000-4000-8000-000000000005'::uuid, 'WHITE', '19070000-0000-4000-8000-000000000001'::uuid, '19090000-0000-4000-8000-000000000002'::uuid, 'RX-PARA500', 'RX-PARA500', 'Paracetamol 500 mg tablet', '500 mg', 'oral', 'TID', 4.0::numeric, 'tablet', 'ordered', now() - interval '95 minutes', NULL::timestamptz, NULL::text, now() - interval '95 minutes', now() - interval '95 minutes')
) AS v(id, hospital_code, patient_id, encounter_id, catalog_code, drug_code, drug_name, dose, route, frequency, quantity_ordered, unit, status, ordered_at, dispensed_at, pharmacist_note, created_at, updated_at) ON TRUE
JOIN hospitals h ON h.chain_id = hc.id AND h.code = v.hospital_code AND h.deleted_at IS NULL
LEFT JOIN service_catalog sc ON sc.hospital_id = h.id AND sc.code = v.catalog_code
WHERE t.slug = 'demo'
ON CONFLICT (id) DO NOTHING;

-- Additional billing states beyond draft and paid.
INSERT INTO patient_bills (
    id, tenant_id, hospital_id, patient_id, encounter_id, bill_no, status,
    subtotal_cents, tax_cents, total_cents, issued_at, paid_at, created_at, updated_at
)
SELECT v.id, t.id, h.id, v.patient_id, v.encounter_id, v.bill_no, v.status,
       v.subtotal_cents, v.tax_cents, v.total_cents, v.issued_at, v.paid_at, v.created_at, v.updated_at
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN (
    VALUES
        ('190f0000-0000-4000-8000-000000000001'::uuid, 'MAIN', 'a1000000-0000-4000-8000-000000000002'::uuid, 'e1000000-0000-4000-8000-000000000002'::uuid, 'DEMO-INV-ISSUED-002', 'issued', 306000, 0, 306000, now() - interval '65 minutes', NULL::timestamptz, now() - interval '65 minutes', now() - interval '65 minutes'),
        ('190f0000-0000-4000-8000-000000000002'::uuid, 'MAIN', '19060000-0000-4000-8000-000000000001'::uuid, '19090000-0000-4000-8000-000000000001'::uuid, 'DEMO-INV-PARTIAL-003', 'issued', 35000, 0, 35000, now() - interval '10 hours', NULL::timestamptz, now() - interval '10 hours', now() - interval '9 hours'),
        ('190f0000-0000-4000-8000-000000000003'::uuid, 'WHITE', '19070000-0000-4000-8000-000000000001'::uuid, '19090000-0000-4000-8000-000000000002'::uuid, 'WHITE-INV-DRAFT-001', 'draft', 80000, 0, 80000, NULL::timestamptz, NULL::timestamptz, now() - interval '3 hours', now() - interval '3 hours'),
        ('190f0000-0000-4000-8000-000000000004'::uuid, 'WHITE', '19070000-0000-4000-8000-000000000003'::uuid, NULL::uuid, 'WHITE-INV-PAID-002', 'paid', 35000, 0, 35000, now() - interval '1 day', now() - interval '20 hours', now() - interval '1 day', now() - interval '20 hours')
) AS v(id, hospital_code, patient_id, encounter_id, bill_no, status, subtotal_cents, tax_cents, total_cents, issued_at, paid_at, created_at, updated_at) ON TRUE
JOIN hospitals h ON h.chain_id = hc.id AND h.code = v.hospital_code AND h.deleted_at IS NULL
WHERE t.slug = 'demo'
ON CONFLICT (id) DO NOTHING;

INSERT INTO patient_bill_lines (id, bill_id, line_no, description, quantity, unit_price_cents, line_total_cents, service_catalog_id)
SELECT gen_random_uuid(), '190f0000-0000-4000-8000-000000000001'::uuid, 1, sc.name, 1, sc.unit_price_cents, sc.unit_price_cents, sc.id
FROM patient_bills b
JOIN service_catalog sc ON sc.hospital_id = b.hospital_id AND sc.code = 'ICU-SD-DAY'
WHERE b.id = '190f0000-0000-4000-8000-000000000001'::uuid
  AND NOT EXISTS (
      SELECT 1 FROM patient_bill_lines bl
      WHERE bl.bill_id = '190f0000-0000-4000-8000-000000000001'::uuid AND bl.line_no = 1
  );

INSERT INTO patient_bill_lines (id, bill_id, line_no, description, quantity, unit_price_cents, line_total_cents, service_catalog_id)
SELECT gen_random_uuid(), '190f0000-0000-4000-8000-000000000001'::uuid, 2, sc.name, 1, sc.unit_price_cents, sc.unit_price_cents, sc.id
FROM patient_bills b
JOIN service_catalog sc ON sc.hospital_id = b.hospital_id AND sc.code = 'LAB-CRP'
WHERE b.id = '190f0000-0000-4000-8000-000000000001'::uuid
  AND NOT EXISTS (
      SELECT 1 FROM patient_bill_lines bl
      WHERE bl.bill_id = '190f0000-0000-4000-8000-000000000001'::uuid AND bl.line_no = 2
  );

INSERT INTO patient_bill_lines (id, bill_id, line_no, description, quantity, unit_price_cents, line_total_cents, service_catalog_id)
SELECT gen_random_uuid(), '190f0000-0000-4000-8000-000000000002'::uuid, 1, sc.name, 1, sc.unit_price_cents, sc.unit_price_cents, sc.id
FROM patient_bills b
JOIN service_catalog sc ON sc.hospital_id = b.hospital_id AND sc.code = 'OP-CONSULT'
WHERE b.id = '190f0000-0000-4000-8000-000000000002'::uuid
  AND NOT EXISTS (
      SELECT 1 FROM patient_bill_lines bl
      WHERE bl.bill_id = '190f0000-0000-4000-8000-000000000002'::uuid AND bl.line_no = 1
  );

INSERT INTO patient_bill_lines (id, bill_id, line_no, description, quantity, unit_price_cents, line_total_cents, service_catalog_id)
SELECT gen_random_uuid(), '190f0000-0000-4000-8000-000000000003'::uuid, 1, sc.name, 1, sc.unit_price_cents, sc.unit_price_cents, sc.id
FROM service_catalog sc
JOIN hospitals h ON h.id = sc.hospital_id
WHERE h.code = 'WHITE' AND sc.code = 'OP-CONSULT'
  AND EXISTS (SELECT 1 FROM patient_bills b WHERE b.id = '190f0000-0000-4000-8000-000000000003'::uuid)
  AND NOT EXISTS (
      SELECT 1 FROM patient_bill_lines bl
      WHERE bl.bill_id = '190f0000-0000-4000-8000-000000000003'::uuid AND bl.line_no = 1
  );

INSERT INTO patient_bill_lines (id, bill_id, line_no, description, quantity, unit_price_cents, line_total_cents, service_catalog_id)
SELECT gen_random_uuid(), '190f0000-0000-4000-8000-000000000003'::uuid, 2, sc.name, 1, sc.unit_price_cents, sc.unit_price_cents, sc.id
FROM service_catalog sc
JOIN hospitals h ON h.id = sc.hospital_id
WHERE h.code = 'WHITE' AND sc.code = 'LAB-CBC'
  AND EXISTS (SELECT 1 FROM patient_bills b WHERE b.id = '190f0000-0000-4000-8000-000000000003'::uuid)
  AND NOT EXISTS (
      SELECT 1 FROM patient_bill_lines bl
      WHERE bl.bill_id = '190f0000-0000-4000-8000-000000000003'::uuid AND bl.line_no = 2
  );

INSERT INTO patient_bill_lines (id, bill_id, line_no, description, quantity, unit_price_cents, line_total_cents, service_catalog_id)
SELECT gen_random_uuid(), '190f0000-0000-4000-8000-000000000004'::uuid, 1, sc.name, 1, sc.unit_price_cents, sc.unit_price_cents, sc.id
FROM service_catalog sc
JOIN hospitals h ON h.id = sc.hospital_id
WHERE h.code = 'WHITE' AND sc.code = 'OP-CONSULT'
  AND EXISTS (SELECT 1 FROM patient_bills b WHERE b.id = '190f0000-0000-4000-8000-000000000004'::uuid)
  AND NOT EXISTS (
      SELECT 1 FROM patient_bill_lines bl
      WHERE bl.bill_id = '190f0000-0000-4000-8000-000000000004'::uuid AND bl.line_no = 1
  );

INSERT INTO bill_payments (id, bill_id, method, amount_cents, note, created_at)
VALUES
    ('19100000-0000-4000-8000-000000000001'::uuid, '190f0000-0000-4000-8000-000000000002'::uuid, 'cash', 10000, 'Admission advance collected at front desk', now() - interval '9 hours')
ON CONFLICT (id) DO NOTHING;

-- Insurance / TPA scenario coverage.
INSERT INTO insurance_payers (id, tenant_id, hospital_id, name, code, active, created_at)
SELECT v.id, t.id, h.id, v.name, v.code, TRUE, v.created_at
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN (
    VALUES
        ('19110000-0000-4000-8000-000000000001'::uuid, 'MAIN', 'Star Health', 'STAR', now() - interval '30 days'),
        ('19110000-0000-4000-8000-000000000002'::uuid, 'MAIN', 'MediAssist TPA', 'MEDIASSIST', now() - interval '25 days'),
        ('19110000-0000-4000-8000-000000000003'::uuid, 'MAIN', 'Corporate Gold Plan', 'CORP-GOLD', now() - interval '20 days'),
        ('19110000-0000-4000-8000-000000000004'::uuid, 'WHITE', 'Whitefield Assurance', 'WHITE-TPA', now() - interval '18 days')
) AS v(id, hospital_code, name, code, created_at) ON TRUE
JOIN hospitals h ON h.chain_id = hc.id AND h.code = v.hospital_code AND h.deleted_at IS NULL
WHERE t.slug = 'demo'
ON CONFLICT (hospital_id, code) DO NOTHING;

INSERT INTO insurance_claims (
    id, tenant_id, hospital_id, patient_id, payer_id, bill_id, status,
    claim_amount_cents, external_ref, notes, created_at, updated_at
)
SELECT v.id, t.id, h.id, v.patient_id, v.payer_id, v.bill_id, v.status,
       v.claim_amount_cents, v.external_ref, v.notes, v.created_at, v.updated_at
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN (
    VALUES
        ('19120000-0000-4000-8000-000000000001'::uuid, 'MAIN', 'a1000000-0000-4000-8000-000000000002'::uuid, '19110000-0000-4000-8000-000000000001'::uuid, '190f0000-0000-4000-8000-000000000001'::uuid, 'draft', 306000, 'CLM-DRAFT-001', 'Awaiting policy document upload.', now() - interval '40 minutes', now() - interval '40 minutes'),
        ('19120000-0000-4000-8000-000000000002'::uuid, 'MAIN', '19060000-0000-4000-8000-000000000001'::uuid, '19110000-0000-4000-8000-000000000002'::uuid, '190f0000-0000-4000-8000-000000000002'::uuid, 'submitted', 35000, 'CLM-SUB-002', 'Submitted to TPA portal for approval.', now() - interval '8 hours', now() - interval '6 hours'),
        ('19120000-0000-4000-8000-000000000003'::uuid, 'MAIN', 'a1000000-0000-4000-8000-000000000001'::uuid, '19110000-0000-4000-8000-000000000003'::uuid, 'b1000000-0000-4000-8000-000000000002'::uuid, 'approved', 80000, 'CLM-APP-003', 'Approved pending remittance advice.', now() - interval '4 days', now() - interval '3 days'),
        ('19120000-0000-4000-8000-000000000004'::uuid, 'WHITE', '19070000-0000-4000-8000-000000000001'::uuid, '19110000-0000-4000-8000-000000000004'::uuid, '190f0000-0000-4000-8000-000000000003'::uuid, 'denied', 80000, 'CLM-DEN-004', 'Day-surgery pre-auth not on file.', now() - interval '2 hours', now() - interval '1 hour'),
        ('19120000-0000-4000-8000-000000000005'::uuid, 'WHITE', '19070000-0000-4000-8000-000000000003'::uuid, '19110000-0000-4000-8000-000000000004'::uuid, '190f0000-0000-4000-8000-000000000004'::uuid, 'paid', 35000, 'CLM-PAID-005', 'Settled via corporate agreement.', now() - interval '1 day', now() - interval '20 hours')
) AS v(id, hospital_code, patient_id, payer_id, bill_id, status, claim_amount_cents, external_ref, notes, created_at, updated_at) ON TRUE
JOIN hospitals h ON h.chain_id = hc.id AND h.code = v.hospital_code AND h.deleted_at IS NULL
WHERE t.slug = 'demo'
ON CONFLICT (id) DO NOTHING;

-- Hospital-specific RBAC additions: custom role plus WHITE assignments for operator walkthroughs.
INSERT INTO hospital_rbac_roles (
    id, tenant_id, hospital_id, name, slug, description, is_system, active, created_at, updated_at
)
SELECT '19130000-0000-4000-8000-000000000001'::uuid, t.id, h.id,
       'Claims reviewer', 'claims_reviewer',
       'Review claim submissions and payer escalations for this site.',
       false, true, now() - interval '10 days', now() - interval '10 days'
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'MAIN' AND h.deleted_at IS NULL
WHERE t.slug = 'demo'
ON CONFLICT (hospital_id, slug) DO NOTHING;

INSERT INTO hospital_rbac_grants (role_id, permission_key)
VALUES
    ('19130000-0000-4000-8000-000000000001'::uuid, 'core.billing_desk')
ON CONFLICT (role_id, permission_key) DO NOTHING;

INSERT INTO hospital_rbac_assignments (id, tenant_id, hospital_id, auth_user_id, role_id, created_at)
SELECT v.id, r.tenant_id, r.hospital_id, v.auth_user_id, r.id, now() - interval '9 days'
FROM hospital_rbac_roles r
JOIN (
    VALUES
        ('19140000-0000-4000-8000-000000000001'::uuid, 'a2000000-0000-4000-8000-000000000003'::uuid, 'claims_reviewer')
) AS v(id, auth_user_id, role_slug) ON v.role_slug = r.slug
WHERE r.id = '19130000-0000-4000-8000-000000000001'::uuid
ON CONFLICT (hospital_id, auth_user_id, role_id) DO NOTHING;

INSERT INTO hospital_rbac_assignments (id, tenant_id, hospital_id, auth_user_id, role_id, created_at)
SELECT v.id, r.tenant_id, r.hospital_id, v.auth_user_id, r.id, now() - interval '6 days'
FROM hospital_rbac_roles r
JOIN hospitals h ON h.id = r.hospital_id AND h.code = 'WHITE' AND h.deleted_at IS NULL
JOIN hospital_chains hc ON hc.id = h.chain_id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN tenants t ON t.id = hc.tenant_id AND t.slug = 'demo'
JOIN (
    VALUES
        ('19140000-0000-4000-8000-000000000002'::uuid, 'a2000000-0000-4000-8000-000000000001'::uuid, 'hospital_master'),
        ('19140000-0000-4000-8000-000000000003'::uuid, 'a2000000-0000-4000-8000-000000000002'::uuid, 'clinical_staff'),
        ('19140000-0000-4000-8000-000000000004'::uuid, 'a2000000-0000-4000-8000-000000000003'::uuid, 'billing_desk'),
        ('19140000-0000-4000-8000-000000000005'::uuid, 'a2000000-0000-4000-8000-000000000004'::uuid, 'lab_desk'),
        ('19140000-0000-4000-8000-000000000006'::uuid, 'a2000000-0000-4000-8000-000000000010'::uuid, 'clinical_staff'),
        ('19140000-0000-4000-8000-000000000007'::uuid, 'a2000000-0000-4000-8000-000000000011'::uuid, 'clinical_staff'),
        ('19140000-0000-4000-8000-000000000008'::uuid, 'a2000000-0000-4000-8000-000000000012'::uuid, 'pharmacy_desk'),
        ('19140000-0000-4000-8000-000000000009'::uuid, 'a2000000-0000-4000-8000-000000000013'::uuid, 'clinical_staff')
) AS v(id, auth_user_id, role_slug) ON v.role_slug = r.slug
WHERE r.deleted_at IS NULL
ON CONFLICT (hospital_id, auth_user_id, role_id) DO NOTHING;

-- Audit trail examples for governance and troubleshooting.
INSERT INTO audit_log (
    id, tenant_id, actor_id, actor_role, action, resource_type, resource_id,
    http_method, http_path, summary, created_at
)
SELECT v.id, t.id, v.actor_id, v.actor_role, v.action, v.resource_type, v.resource_id,
       v.http_method, v.http_path, v.summary, v.created_at
FROM tenants t
JOIN (
    VALUES
        ('19150000-0000-4000-8000-000000000001'::uuid, 'a2000000-0000-4000-8000-000000000002'::uuid, 'staff', 'patient.register', 'patient', '19060000-0000-4000-8000-000000000001'::uuid, 'POST', '/v1/hospitals/MAIN/patients/register', 'Registered walk-in patient Nisha Verma', now() - interval '18 hours'),
        ('19150000-0000-4000-8000-000000000002'::uuid, 'a2000000-0000-4000-8000-000000000010'::uuid, 'doctor', 'encounter.create', 'encounter', '19090000-0000-4000-8000-000000000001'::uuid, 'POST', '/v1/hospitals/MAIN/patients/190600.../encounters', 'Converted OPD review into observation encounter', now() - interval '18 hours'),
        ('19150000-0000-4000-8000-000000000003'::uuid, 'a2000000-0000-4000-8000-000000000011'::uuid, 'nurse', 'encounter.transfer', 'encounter', 'e1000000-0000-4000-8000-000000000002'::uuid, 'POST', '/v1/hospitals/MAIN/encounters/e100.../transfer', 'Transferred Arjun to ICU step-down', now() - interval '3 hours'),
        ('19150000-0000-4000-8000-000000000004'::uuid, 'a2000000-0000-4000-8000-000000000004'::uuid, 'lab', 'lab.complete', 'lab_order', '190d0000-0000-4000-8000-000000000002'::uuid, 'PATCH', '/v1/hospitals/MAIN/lab-orders/190d.../result', 'Completed CRP result entry', now() - interval '35 minutes'),
        ('19150000-0000-4000-8000-000000000005'::uuid, 'a2000000-0000-4000-8000-000000000012'::uuid, 'pharmacy', 'pharmacy.verify', 'pharmacy_order', '190e0000-0000-4000-8000-000000000002'::uuid, 'PATCH', '/v1/hospitals/MAIN/pharmacy-orders/190e...', 'Verified amoxicillin order for dispensing', now() - interval '70 minutes'),
        ('19150000-0000-4000-8000-000000000006'::uuid, 'a2000000-0000-4000-8000-000000000003'::uuid, 'billing', 'bill.issue', 'bill', '190f0000-0000-4000-8000-000000000001'::uuid, 'POST', '/v1/hospitals/MAIN/bills/190f.../issue', 'Issued ICU bill awaiting settlement', now() - interval '65 minutes'),
        ('19150000-0000-4000-8000-000000000007'::uuid, 'a2000000-0000-4000-8000-000000000003'::uuid, 'billing', 'claim.submit', 'insurance_claim', '19120000-0000-4000-8000-000000000002'::uuid, 'POST', '/v1/hospitals/MAIN/insurance/claims', 'Submitted partial-stay claim to MediAssist', now() - interval '6 hours'),
        ('19150000-0000-4000-8000-000000000008'::uuid, 'a2000000-0000-4000-8000-000000000001'::uuid, 'admin', 'rbac.assign', 'hospital_rbac_assignment', '19140000-0000-4000-8000-000000000002'::uuid, 'PUT', '/v1/hospitals/WHITE/rbac/users/a200.../roles', 'Assigned WHITE hospital master and operator roles', now() - interval '6 days')
) AS v(id, actor_id, actor_role, action, resource_type, resource_id, http_method, http_path, summary, created_at) ON TRUE
WHERE t.slug = 'demo'
ON CONFLICT (id) DO NOTHING;
