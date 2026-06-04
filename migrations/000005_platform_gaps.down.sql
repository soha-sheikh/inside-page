DROP INDEX IF EXISTS org_units_tenant_path_active_uq;
DROP INDEX IF EXISTS org_units_tenant_active_idx;

ALTER TABLE org_units DROP COLUMN IF EXISTS deleted_at;

ALTER TABLE org_units ADD CONSTRAINT org_units_tenant_id_path_key UNIQUE (tenant_id, path);
CREATE INDEX IF NOT EXISTS org_units_tenant_id_idx ON org_units (tenant_id);

ALTER TABLE patient_import_batches DROP COLUMN IF EXISTS parse_errors;
ALTER TABLE patient_import_batches DROP COLUMN IF EXISTS started_at;
ALTER TABLE patient_import_batches DROP COLUMN IF EXISTS completed_at;

DROP INDEX IF EXISTS patients_auth_user_id_idx;
ALTER TABLE patients DROP COLUMN IF EXISTS auth_user_id;
