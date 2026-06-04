-- ATD (Admission–Treatment–Discharge), lab orders, and cash-first billing.

CREATE TABLE service_catalog (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    hospital_id UUID NOT NULL REFERENCES hospitals (id) ON DELETE CASCADE,
    code TEXT NOT NULL,
    name TEXT NOT NULL,
    unit_price_cents INT NOT NULL CHECK (unit_price_cents >= 0),
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (hospital_id, code)
);

CREATE INDEX service_catalog_hospital_active_idx ON service_catalog (hospital_id) WHERE active = TRUE;

-- One encounter = one admission episode (discharge closes ATD).
CREATE TABLE patient_encounters (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    hospital_id UUID NOT NULL REFERENCES hospitals (id) ON DELETE CASCADE,
    patient_id UUID NOT NULL REFERENCES patients (id) ON DELETE CASCADE,
    admitted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    discharged_at TIMESTAMPTZ,
    clinical_notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (discharged_at IS NULL OR discharged_at >= admitted_at)
);

CREATE INDEX patient_encounters_hospital_patient_idx ON patient_encounters (hospital_id, patient_id);
CREATE INDEX patient_encounters_open_idx ON patient_encounters (hospital_id) WHERE discharged_at IS NULL;

CREATE TABLE lab_orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    hospital_id UUID NOT NULL REFERENCES hospitals (id) ON DELETE CASCADE,
    patient_id UUID NOT NULL REFERENCES patients (id) ON DELETE CASCADE,
    encounter_id UUID REFERENCES patient_encounters (id) ON DELETE SET NULL,
    test_code TEXT NOT NULL,
    test_name TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'ordered' CHECK (status IN ('ordered', 'completed', 'cancelled')),
    result_text TEXT,
    ordered_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX lab_orders_hospital_patient_idx ON lab_orders (hospital_id, patient_id);

CREATE TABLE patient_bills (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    hospital_id UUID NOT NULL REFERENCES hospitals (id) ON DELETE CASCADE,
    patient_id UUID NOT NULL REFERENCES patients (id) ON DELETE CASCADE,
    encounter_id UUID REFERENCES patient_encounters (id) ON DELETE SET NULL,
    bill_no TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'issued', 'paid')),
    subtotal_cents INT NOT NULL DEFAULT 0 CHECK (subtotal_cents >= 0),
    tax_cents INT NOT NULL DEFAULT 0 CHECK (tax_cents >= 0),
    total_cents INT NOT NULL DEFAULT 0 CHECK (total_cents >= 0),
    issued_at TIMESTAMPTZ,
    paid_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, bill_no)
);

CREATE INDEX patient_bills_hospital_patient_idx ON patient_bills (hospital_id, patient_id);

CREATE TABLE patient_bill_lines (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    bill_id UUID NOT NULL REFERENCES patient_bills (id) ON DELETE CASCADE,
    line_no INT NOT NULL,
    description TEXT NOT NULL,
    quantity NUMERIC(10, 2) NOT NULL DEFAULT 1 CHECK (quantity > 0),
    unit_price_cents INT NOT NULL CHECK (unit_price_cents >= 0),
    line_total_cents INT NOT NULL CHECK (line_total_cents >= 0),
    service_catalog_id UUID REFERENCES service_catalog (id) ON DELETE SET NULL,
    UNIQUE (bill_id, line_no)
);

CREATE INDEX patient_bill_lines_bill_idx ON patient_bill_lines (bill_id);

CREATE TABLE bill_payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    bill_id UUID NOT NULL REFERENCES patient_bills (id) ON DELETE CASCADE,
    method TEXT NOT NULL CHECK (method IN ('cash')),
    amount_cents INT NOT NULL CHECK (amount_cents > 0),
    note TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX bill_payments_bill_idx ON bill_payments (bill_id);

COMMENT ON TABLE patient_encounters IS 'ATD: admission episode; discharge timestamp closes the encounter.';
COMMENT ON TABLE lab_orders IS 'Laboratory requisition and result (minimal demo workflow).';
COMMENT ON TABLE patient_bills IS 'Invoice header; cash payments recorded in bill_payments until online gateways exist.';
