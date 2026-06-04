-- Hospital chains (e.g. corporate group), hospitals (sites), patients (per-hospital MRN + demographics).

CREATE TABLE hospital_chains (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    slug TEXT NOT NULL,
    name TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    UNIQUE (tenant_id, slug)
);

CREATE INDEX hospital_chains_tenant_active_idx ON hospital_chains (tenant_id) WHERE deleted_at IS NULL;

CREATE TABLE hospitals (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    chain_id UUID NOT NULL REFERENCES hospital_chains (id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    code TEXT NOT NULL,
    address_json JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    UNIQUE (chain_id, code)
);

CREATE INDEX hospitals_chain_active_idx ON hospitals (chain_id) WHERE deleted_at IS NULL;

CREATE TABLE patient_import_batches (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    hospital_id UUID NOT NULL REFERENCES hospitals (id) ON DELETE CASCADE,
    original_filename TEXT,
    status TEXT NOT NULL DEFAULT 'completed' CHECK (status IN ('pending', 'processing', 'completed', 'failed')),
    row_total INT NOT NULL DEFAULT 0,
    row_inserted INT NOT NULL DEFAULT 0,
    row_skipped INT NOT NULL DEFAULT 0,
    row_failed INT NOT NULL DEFAULT 0,
    error_summary TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX patient_import_batches_hospital_idx ON patient_import_batches (hospital_id);

CREATE TABLE patients (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    hospital_id UUID NOT NULL REFERENCES hospitals (id) ON DELETE CASCADE,
    chain_id UUID NOT NULL REFERENCES hospital_chains (id) ON DELETE CASCADE,
    import_batch_id UUID REFERENCES patient_import_batches (id) ON DELETE SET NULL,
    external_registration_no TEXT,
    display_name TEXT NOT NULL,
    phone_norm TEXT,
    date_of_birth DATE,
    gender TEXT,
    address_line TEXT,
    area_name TEXT,
    city_name TEXT,
    state_name TEXT,
    country_name TEXT,
    pincode TEXT,
    identity_type TEXT,
    identity_number TEXT,
    registration_type TEXT,
    encoded_at TIMESTAMPTZ,
    source TEXT NOT NULL CHECK (source IN ('walk_in', 'bulk_import')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

-- One active EMR registration number per hospital; multiple NULL (walk-in without MRN) allowed.
CREATE UNIQUE INDEX patients_hosp_ext_reg_active_uq
    ON patients (hospital_id, external_registration_no)
    WHERE external_registration_no IS NOT NULL AND deleted_at IS NULL;

CREATE INDEX patients_hospital_active_idx ON patients (hospital_id) WHERE deleted_at IS NULL;
CREATE INDEX patients_tenant_created_idx ON patients (tenant_id, created_at DESC);

COMMENT ON TABLE hospital_chains IS 'Logical hospital group / chain under a tenant.';
COMMENT ON TABLE hospitals IS 'Physical or logical hospital site belonging to a chain.';
COMMENT ON TABLE patients IS 'Patient registration at one hospital; external_registration_no is EMR MRN when imported.';
COMMENT ON COLUMN patients.phone_norm IS 'Digits-only normalized mobile for search; not a unique person key.';
