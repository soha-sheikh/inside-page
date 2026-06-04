-- Optional contact email for search and correspondence (walk-in / future EMR fields).
ALTER TABLE patients
    ADD COLUMN IF NOT EXISTS contact_email TEXT;

COMMENT ON COLUMN patients.contact_email IS 'Optional; substring search via GET /patients?q= (lower-cased).';
