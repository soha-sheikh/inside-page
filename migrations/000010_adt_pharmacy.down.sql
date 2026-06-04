DROP TABLE IF EXISTS pharmacy_orders;
DROP TABLE IF EXISTS encounter_location_events;

ALTER TABLE patient_encounters DROP COLUMN IF EXISTS current_care_unit_id;

DROP TABLE IF EXISTS care_units;
