-- Schema hardening: constraints + indexes + updated_at triggers.
-- Additive migration (safe to run on existing DBs).

-- ------------------------
-- 1) patients.gender CHECK
-- ------------------------
-- Normalize common existing values before constraining.
UPDATE patients
SET gender = CASE
    WHEN gender IS NULL THEN NULL
    WHEN lower(trim(gender)) IN ('m', 'male') THEN 'male'
    WHEN lower(trim(gender)) IN ('f', 'female') THEN 'female'
    WHEN lower(trim(gender)) IN ('o', 'other') THEN 'other'
    WHEN lower(trim(gender)) IN ('u', 'unknown', 'na', 'n/a') THEN 'unknown'
    ELSE lower(trim(gender))
END
WHERE gender IS NOT NULL;

ALTER TABLE patients
    ADD CONSTRAINT patients_gender_check
    CHECK (gender IS NULL OR gender IN ('male', 'female', 'other', 'unknown'));

-- ------------------------
-- 2) Common join/path indexes
-- ------------------------
CREATE INDEX IF NOT EXISTS patients_chain_id_idx
    ON patients (chain_id)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS patients_import_batch_id_idx
    ON patients (import_batch_id)
    WHERE import_batch_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS lab_orders_encounter_id_idx
    ON lab_orders (encounter_id)
    WHERE encounter_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS pharmacy_orders_encounter_id_idx
    ON pharmacy_orders (encounter_id)
    WHERE encounter_id IS NOT NULL;

-- ------------------------
-- 3) updated_at maintenance
-- ------------------------
CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_trigger WHERE tgname = 'trg_patients_set_updated_at') THEN
    CREATE TRIGGER trg_patients_set_updated_at
    BEFORE UPDATE ON patients
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();
  END IF;

  IF NOT EXISTS (SELECT 1 FROM pg_trigger WHERE tgname = 'trg_patient_encounters_set_updated_at') THEN
    CREATE TRIGGER trg_patient_encounters_set_updated_at
    BEFORE UPDATE ON patient_encounters
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();
  END IF;

  IF NOT EXISTS (SELECT 1 FROM pg_trigger WHERE tgname = 'trg_lab_orders_set_updated_at') THEN
    CREATE TRIGGER trg_lab_orders_set_updated_at
    BEFORE UPDATE ON lab_orders
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();
  END IF;

  IF NOT EXISTS (SELECT 1 FROM pg_trigger WHERE tgname = 'trg_pharmacy_orders_set_updated_at') THEN
    CREATE TRIGGER trg_pharmacy_orders_set_updated_at
    BEFORE UPDATE ON pharmacy_orders
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();
  END IF;

  IF NOT EXISTS (SELECT 1 FROM pg_trigger WHERE tgname = 'trg_patient_bills_set_updated_at') THEN
    CREATE TRIGGER trg_patient_bills_set_updated_at
    BEFORE UPDATE ON patient_bills
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();
  END IF;

  IF NOT EXISTS (SELECT 1 FROM pg_trigger WHERE tgname = 'trg_insurance_claims_set_updated_at') THEN
    CREATE TRIGGER trg_insurance_claims_set_updated_at
    BEFORE UPDATE ON insurance_claims
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();
  END IF;

  IF NOT EXISTS (SELECT 1 FROM pg_trigger WHERE tgname = 'trg_opd_appointments_set_updated_at') THEN
    CREATE TRIGGER trg_opd_appointments_set_updated_at
    BEFORE UPDATE ON opd_appointments
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();
  END IF;

  IF NOT EXISTS (SELECT 1 FROM pg_trigger WHERE tgname = 'trg_hospital_rbac_roles_set_updated_at') THEN
    CREATE TRIGGER trg_hospital_rbac_roles_set_updated_at
    BEFORE UPDATE ON hospital_rbac_roles
    FOR EACH ROW
    EXECUTE FUNCTION set_updated_at();
  END IF;
END $$;
