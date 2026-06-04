-- Patient ↔ auth account link (logical FK to auth DB users.id; no cross-database constraint).
ALTER TABLE patients
    ADD COLUMN IF NOT EXISTS auth_user_id UUID;

CREATE INDEX IF NOT EXISTS patients_auth_user_id_idx
    ON patients (auth_user_id)
    WHERE auth_user_id IS NOT NULL AND deleted_at IS NULL;

-- Import batch lifecycle for async jobs
ALTER TABLE patient_import_batches
    ADD COLUMN IF NOT EXISTS started_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS completed_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS parse_errors INT NOT NULL DEFAULT 0;

-- Soft-delete org units; replace global unique with partial unique so paths can be reused after retire.
ALTER TABLE org_units
    ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ;

ALTER TABLE org_units DROP CONSTRAINT IF EXISTS org_units_tenant_id_path_key;

CREATE UNIQUE INDEX IF NOT EXISTS org_units_tenant_path_active_uq
    ON org_units (tenant_id, path)
    WHERE deleted_at IS NULL;

DROP INDEX IF EXISTS org_units_tenant_id_idx;
CREATE INDEX IF NOT EXISTS org_units_tenant_active_idx ON org_units (tenant_id) WHERE deleted_at IS NULL;
