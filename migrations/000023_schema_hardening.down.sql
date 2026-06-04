-- Rollback for 000023_schema_hardening.up.sql

-- 1) Drop constraint
ALTER TABLE patients
    DROP CONSTRAINT IF EXISTS patients_gender_check;

-- 2) Drop indexes
DROP INDEX IF EXISTS patients_chain_id_idx;
DROP INDEX IF EXISTS patients_import_batch_id_idx;
DROP INDEX IF EXISTS lab_orders_encounter_id_idx;
DROP INDEX IF EXISTS pharmacy_orders_encounter_id_idx;

-- 3) Drop triggers + function (only if we created them)
DROP TRIGGER IF EXISTS trg_patients_set_updated_at ON patients;
DROP TRIGGER IF EXISTS trg_patient_encounters_set_updated_at ON patient_encounters;
DROP TRIGGER IF EXISTS trg_lab_orders_set_updated_at ON lab_orders;
DROP TRIGGER IF EXISTS trg_pharmacy_orders_set_updated_at ON pharmacy_orders;
DROP TRIGGER IF EXISTS trg_patient_bills_set_updated_at ON patient_bills;
DROP TRIGGER IF EXISTS trg_insurance_claims_set_updated_at ON insurance_claims;
DROP TRIGGER IF EXISTS trg_opd_appointments_set_updated_at ON opd_appointments;
DROP TRIGGER IF EXISTS trg_hospital_rbac_roles_set_updated_at ON hospital_rbac_roles;

DROP FUNCTION IF EXISTS set_updated_at();
