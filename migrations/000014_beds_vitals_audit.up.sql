-- Beds, vital signs, admission types, and audit trail.

-- 1. Individual beds within care units
CREATE TABLE beds (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    hospital_id UUID NOT NULL REFERENCES hospitals (id) ON DELETE CASCADE,
    care_unit_id UUID NOT NULL REFERENCES care_units (id) ON DELETE CASCADE,
    bed_number TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'available' CHECK (status IN ('available', 'occupied', 'maintenance')),
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (care_unit_id, bed_number)
);

CREATE INDEX beds_care_unit_status_idx ON beds (care_unit_id, status) WHERE active = TRUE;
CREATE INDEX beds_hospital_idx ON beds (hospital_id) WHERE active = TRUE;

-- Link encounters to specific beds
ALTER TABLE patient_encounters
    ADD COLUMN admission_type TEXT NOT NULL DEFAULT 'routine'
        CHECK (admission_type IN ('routine', 'emergency', 'elective', 'maternity')),
    ADD COLUMN current_bed_id UUID REFERENCES beds (id) ON DELETE SET NULL,
    ADD COLUMN expected_discharge_date DATE;

-- Track bed in location events
ALTER TABLE encounter_location_events
    ADD COLUMN from_bed_id UUID REFERENCES beds (id) ON DELETE SET NULL,
    ADD COLUMN to_bed_id UUID REFERENCES beds (id) ON DELETE SET NULL;

-- 2. Vital signs
CREATE TABLE vital_signs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    hospital_id UUID NOT NULL REFERENCES hospitals (id) ON DELETE CASCADE,
    patient_id UUID NOT NULL REFERENCES patients (id) ON DELETE CASCADE,
    encounter_id UUID REFERENCES patient_encounters (id) ON DELETE SET NULL,
    recorded_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    temperature_c NUMERIC(4, 1),
    pulse_bpm INT CHECK (pulse_bpm IS NULL OR pulse_bpm > 0),
    bp_systolic INT CHECK (bp_systolic IS NULL OR bp_systolic > 0),
    bp_diastolic INT CHECK (bp_diastolic IS NULL OR bp_diastolic > 0),
    respiratory_rate INT CHECK (respiratory_rate IS NULL OR respiratory_rate > 0),
    spo2_percent NUMERIC(4, 1) CHECK (spo2_percent IS NULL OR (spo2_percent >= 0 AND spo2_percent <= 100)),
    weight_kg NUMERIC(5, 1),
    height_cm NUMERIC(5, 1),
    blood_sugar_mg_dl NUMERIC(6, 1),
    notes TEXT,
    recorded_by TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX vital_signs_patient_idx ON vital_signs (hospital_id, patient_id, recorded_at DESC);
CREATE INDEX vital_signs_encounter_idx ON vital_signs (encounter_id, recorded_at DESC);

-- 3. Audit trail
CREATE TABLE audit_log (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID,
    actor_id UUID,
    actor_role TEXT,
    action TEXT NOT NULL,
    resource_type TEXT NOT NULL,
    resource_id UUID,
    http_method TEXT,
    http_path TEXT,
    summary TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX audit_log_tenant_created_idx ON audit_log (tenant_id, created_at DESC);
CREATE INDEX audit_log_resource_idx ON audit_log (resource_type, resource_id);

COMMENT ON TABLE beds IS 'Individual bed within a care unit for bed-level ADT tracking.';
COMMENT ON TABLE vital_signs IS 'Point-in-time patient vitals recorded by nursing staff.';
COMMENT ON TABLE audit_log IS 'Immutable log of who did what across the platform.';
