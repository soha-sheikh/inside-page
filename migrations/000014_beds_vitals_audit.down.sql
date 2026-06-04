DROP TABLE IF EXISTS audit_log;
DROP TABLE IF EXISTS vital_signs;

ALTER TABLE encounter_location_events
    DROP COLUMN IF EXISTS from_bed_id,
    DROP COLUMN IF EXISTS to_bed_id;

ALTER TABLE patient_encounters
    DROP COLUMN IF EXISTS current_bed_id,
    DROP COLUMN IF EXISTS expected_discharge_date,
    DROP COLUMN IF EXISTS admission_type;

DROP TABLE IF EXISTS beds;
