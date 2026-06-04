-- ADT extensions: care units (ward / ICU / OT), encounter location & transfers, pharmacy queue.

CREATE TABLE care_units (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    hospital_id UUID NOT NULL REFERENCES hospitals (id) ON DELETE CASCADE,
    unit_type TEXT NOT NULL CHECK (unit_type IN ('ward', 'icu', 'ot')),
    name TEXT NOT NULL,
    code TEXT NOT NULL,
    bed_capacity INT CHECK (bed_capacity IS NULL OR bed_capacity >= 0),
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (hospital_id, code)
);

CREATE INDEX care_units_hospital_type_idx ON care_units (hospital_id, unit_type) WHERE active = TRUE;

ALTER TABLE patient_encounters
    ADD COLUMN current_care_unit_id UUID REFERENCES care_units (id) ON DELETE SET NULL;

CREATE TABLE encounter_location_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    encounter_id UUID NOT NULL REFERENCES patient_encounters (id) ON DELETE CASCADE,
    from_care_unit_id UUID REFERENCES care_units (id) ON DELETE SET NULL,
    to_care_unit_id UUID NOT NULL REFERENCES care_units (id) ON DELETE RESTRICT,
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    note TEXT
);

CREATE INDEX encounter_location_events_enc_idx ON encounter_location_events (encounter_id, occurred_at DESC);

CREATE TABLE pharmacy_orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    hospital_id UUID NOT NULL REFERENCES hospitals (id) ON DELETE CASCADE,
    patient_id UUID NOT NULL REFERENCES patients (id) ON DELETE CASCADE,
    encounter_id UUID REFERENCES patient_encounters (id) ON DELETE SET NULL,
    drug_code TEXT,
    drug_name TEXT NOT NULL,
    dose TEXT,
    route TEXT,
    frequency TEXT,
    quantity_ordered NUMERIC(10, 2) NOT NULL DEFAULT 1 CHECK (quantity_ordered > 0),
    unit TEXT NOT NULL DEFAULT 'each',
    status TEXT NOT NULL DEFAULT 'ordered' CHECK (status IN ('ordered', 'verified', 'dispensed', 'cancelled')),
    ordered_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    dispensed_at TIMESTAMPTZ,
    pharmacist_note TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX pharmacy_orders_hospital_patient_idx ON pharmacy_orders (hospital_id, patient_id);
CREATE INDEX pharmacy_orders_hospital_status_idx ON pharmacy_orders (hospital_id, status);

COMMENT ON TABLE care_units IS 'Ward, ICU, or OT location for ADT placement and transfers.';
COMMENT ON TABLE encounter_location_events IS 'Bed / unit movement log within an encounter.';
COMMENT ON TABLE pharmacy_orders IS 'Outpatient / inpatient medication fulfilment queue.';

-- Demo care units for MAIN hospital
INSERT INTO care_units (tenant_id, hospital_id, unit_type, name, code, bed_capacity, active)
SELECT t.id, h.id, 'ward', 'General Ward A', 'WARD-A', 32, TRUE
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'MAIN' AND h.deleted_at IS NULL
WHERE t.slug = 'demo'
ON CONFLICT (hospital_id, code) DO NOTHING;

INSERT INTO care_units (tenant_id, hospital_id, unit_type, name, code, bed_capacity, active)
SELECT t.id, h.id, 'ward', 'General Ward B', 'WARD-B', 28, TRUE
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'MAIN' AND h.deleted_at IS NULL
WHERE t.slug = 'demo'
ON CONFLICT (hospital_id, code) DO NOTHING;

INSERT INTO care_units (tenant_id, hospital_id, unit_type, name, code, bed_capacity, active)
SELECT t.id, h.id, 'icu', 'ICU — Step-down', 'ICU-SD', 12, TRUE
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'MAIN' AND h.deleted_at IS NULL
WHERE t.slug = 'demo'
ON CONFLICT (hospital_id, code) DO NOTHING;

INSERT INTO care_units (tenant_id, hospital_id, unit_type, name, code, bed_capacity, active)
SELECT t.id, h.id, 'icu', 'ICU — Critical', 'ICU-CRIT', 8, TRUE
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'MAIN' AND h.deleted_at IS NULL
WHERE t.slug = 'demo'
ON CONFLICT (hospital_id, code) DO NOTHING;

INSERT INTO care_units (tenant_id, hospital_id, unit_type, name, code, bed_capacity, active)
SELECT t.id, h.id, 'ot', 'Main Operating Suite', 'OT-MAIN', NULL, TRUE
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'MAIN' AND h.deleted_at IS NULL
WHERE t.slug = 'demo'
ON CONFLICT (hospital_id, code) DO NOTHING;

INSERT INTO care_units (tenant_id, hospital_id, unit_type, name, code, bed_capacity, active)
SELECT t.id, h.id, 'ot', 'Minor Procedure Room', 'OT-MINOR', NULL, TRUE
FROM tenants t
JOIN hospital_chains hc ON hc.tenant_id = t.id AND hc.slug = 'demo-chain' AND hc.deleted_at IS NULL
JOIN hospitals h ON h.chain_id = hc.id AND h.code = 'MAIN' AND h.deleted_at IS NULL
WHERE t.slug = 'demo'
ON CONFLICT (hospital_id, code) DO NOTHING;
