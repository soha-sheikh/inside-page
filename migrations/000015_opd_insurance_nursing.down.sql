ALTER TABLE patient_encounters DROP COLUMN IF EXISTS source_opd_appointment_id;

DROP TABLE IF EXISTS nursing_notes;
DROP TABLE IF EXISTS opd_appointments;
DROP TABLE IF EXISTS insurance_claims;
DROP TABLE IF EXISTS insurance_payers;
