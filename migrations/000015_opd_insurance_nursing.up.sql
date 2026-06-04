-- OPD, insurance (TPA stub), nursing documentation — enterprise HMS expansion layer.

CREATE TABLE insurance_payers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    hospital_id UUID NOT NULL REFERENCES hospitals (id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    code TEXT NOT NULL,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (hospital_id, code)
);

CREATE INDEX insurance_payers_hospital_idx ON insurance_payers (hospital_id) WHERE active = TRUE;

CREATE TABLE insurance_claims (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    hospital_id UUID NOT NULL REFERENCES hospitals (id) ON DELETE CASCADE,
    patient_id UUID NOT NULL REFERENCES patients (id) ON DELETE CASCADE,
    payer_id UUID NOT NULL REFERENCES insurance_payers (id) ON DELETE RESTRICT,
    bill_id UUID REFERENCES patient_bills (id) ON DELETE SET NULL,
    status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'submitted', 'approved', 'denied', 'paid')),
    claim_amount_cents INT NOT NULL DEFAULT 0 CHECK (claim_amount_cents >= 0),
    external_ref TEXT,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX insurance_claims_hospital_status_idx ON insurance_claims (hospital_id, status);
CREATE INDEX insurance_claims_patient_idx ON insurance_claims (patient_id);

CREATE TABLE opd_appointments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    hospital_id UUID NOT NULL REFERENCES hospitals (id) ON DELETE CASCADE,
    patient_id UUID REFERENCES patients (id) ON DELETE SET NULL,
    scheduled_at TIMESTAMPTZ NOT NULL,
    duration_minutes INT NOT NULL DEFAULT 30 CHECK (duration_minutes > 0),
    status TEXT NOT NULL DEFAULT 'scheduled' CHECK (status IN ('scheduled', 'checked_in', 'completed', 'cancelled', 'no_show')),
    chief_complaint TEXT,
    department TEXT,
    provider_name TEXT,
    token_no INT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX opd_appointments_hospital_sched_idx ON opd_appointments (hospital_id, scheduled_at);

CREATE TABLE nursing_notes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    hospital_id UUID NOT NULL REFERENCES hospitals (id) ON DELETE CASCADE,
    encounter_id UUID NOT NULL REFERENCES patient_encounters (id) ON DELETE CASCADE,
    note_text TEXT NOT NULL,
    note_type TEXT NOT NULL DEFAULT 'general' CHECK (note_type IN ('general', 'assessment', 'handoff')),
    recorded_by_display TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX nursing_notes_encounter_idx ON nursing_notes (encounter_id, created_at DESC);

ALTER TABLE patient_encounters
    ADD COLUMN IF NOT EXISTS source_opd_appointment_id UUID REFERENCES opd_appointments (id) ON DELETE SET NULL;

COMMENT ON TABLE insurance_payers IS 'TPA / insurer master for claims routing.';
COMMENT ON TABLE insurance_claims IS 'Claim stub — extend for clearinghouse integration.';
COMMENT ON TABLE opd_appointments IS 'Outpatient schedule — precursor to IPD via source_opd_appointment_id.';
COMMENT ON TABLE nursing_notes IS 'Structured inpatient nursing documentation.';
