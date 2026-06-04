
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- Core tenancy + org structure
CREATE TABLE tenants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE org_units (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    path TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX org_units_tenant_path_active_uq
    ON org_units (tenant_id, path)
    WHERE deleted_at IS NULL;

CREATE INDEX org_units_tenant_active_idx
    ON org_units (tenant_id)
    WHERE deleted_at IS NULL;

-- Directory: chains, hospitals, patients
CREATE TABLE hospital_chains (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    slug TEXT NOT NULL,
    name TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    UNIQUE (tenant_id, slug)
);

CREATE INDEX hospital_chains_tenant_active_idx
    ON hospital_chains (tenant_id)
    WHERE deleted_at IS NULL;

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

CREATE INDEX hospitals_chain_active_idx
    ON hospitals (chain_id)
    WHERE deleted_at IS NULL;

CREATE TABLE patient_import_batches (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    hospital_id UUID NOT NULL REFERENCES hospitals (id) ON DELETE CASCADE,
    original_filename TEXT,
    status TEXT NOT NULL DEFAULT 'completed'
        CHECK (status IN ('pending', 'processing', 'completed', 'failed')),
    row_total INT NOT NULL DEFAULT 0,
    row_inserted INT NOT NULL DEFAULT 0,
    row_skipped INT NOT NULL DEFAULT 0,
    row_failed INT NOT NULL DEFAULT 0,
    parse_errors INT NOT NULL DEFAULT 0,
    error_summary TEXT,
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX patient_import_batches_hospital_idx ON patient_import_batches (hospital_id);

CREATE TABLE patients (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    hospital_id UUID NOT NULL REFERENCES hospitals (id) ON DELETE CASCADE,
    chain_id UUID NOT NULL REFERENCES hospital_chains (id) ON DELETE CASCADE,
    import_batch_id UUID REFERENCES patient_import_batches (id) ON DELETE SET NULL,
    -- Logical link to auth service users.id (no cross-db FK)
    auth_user_id UUID,
    external_registration_no TEXT,
    display_name TEXT NOT NULL,
    phone_norm TEXT,
    contact_email TEXT,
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

CREATE UNIQUE INDEX patients_hosp_ext_reg_active_uq
    ON patients (hospital_id, external_registration_no)
    WHERE external_registration_no IS NOT NULL AND deleted_at IS NULL;

CREATE INDEX patients_hospital_active_idx
    ON patients (hospital_id)
    WHERE deleted_at IS NULL;

CREATE INDEX patients_tenant_created_idx
    ON patients (tenant_id, created_at DESC);

CREATE INDEX patients_auth_user_id_idx
    ON patients (auth_user_id)
    WHERE auth_user_id IS NOT NULL AND deleted_at IS NULL;

-- Charge master / catalog
CREATE TABLE service_catalog (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    hospital_id UUID NOT NULL REFERENCES hospitals (id) ON DELETE CASCADE,
    code TEXT NOT NULL,
    name TEXT NOT NULL,
    unit_price_cents INT NOT NULL CHECK (unit_price_cents >= 0),
    active BOOLEAN NOT NULL DEFAULT TRUE,
    catalog_kind TEXT NOT NULL DEFAULT 'service'
        CHECK (catalog_kind IN ('service', 'medicine', 'lab', 'ward')),
    icd10_code TEXT,
    icd11_code TEXT,
    snomed_ct TEXT,
    loinc_code TEXT,
    stock_on_hand INT NOT NULL DEFAULT 0 CHECK (stock_on_hand >= 0),
    default_unit TEXT NOT NULL DEFAULT 'each',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (hospital_id, code)
);

CREATE INDEX service_catalog_hospital_active_idx
    ON service_catalog (hospital_id)
    WHERE active = TRUE;

-- ADT / clinical encounter workflow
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

CREATE INDEX care_units_hospital_type_idx
    ON care_units (hospital_id, unit_type)
    WHERE active = TRUE;

CREATE TABLE patient_encounters (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    hospital_id UUID NOT NULL REFERENCES hospitals (id) ON DELETE CASCADE,
    patient_id UUID NOT NULL REFERENCES patients (id) ON DELETE CASCADE,
    admitted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    discharged_at TIMESTAMPTZ,
    clinical_notes TEXT,
    admission_type TEXT NOT NULL DEFAULT 'routine'
        CHECK (admission_type IN ('routine', 'emergency', 'elective', 'maternity')),
    current_care_unit_id UUID REFERENCES care_units (id) ON DELETE SET NULL,
    current_bed_id UUID,
    expected_discharge_date DATE,
    source_opd_appointment_id UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (discharged_at IS NULL OR discharged_at >= admitted_at)
);

CREATE INDEX patient_encounters_hospital_patient_idx
    ON patient_encounters (hospital_id, patient_id);

CREATE INDEX patient_encounters_open_idx
    ON patient_encounters (hospital_id)
    WHERE discharged_at IS NULL;

CREATE TABLE encounter_location_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    encounter_id UUID NOT NULL REFERENCES patient_encounters (id) ON DELETE CASCADE,
    from_care_unit_id UUID REFERENCES care_units (id) ON DELETE SET NULL,
    to_care_unit_id UUID NOT NULL REFERENCES care_units (id) ON DELETE RESTRICT,
    from_bed_id UUID,
    to_bed_id UUID,
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    note TEXT
);

CREATE INDEX encounter_location_events_enc_idx
    ON encounter_location_events (encounter_id, occurred_at DESC);

-- Beds + vitals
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

CREATE INDEX beds_care_unit_status_idx
    ON beds (care_unit_id, status)
    WHERE active = TRUE;

CREATE INDEX beds_hospital_idx
    ON beds (hospital_id)
    WHERE active = TRUE;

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

CREATE INDEX vital_signs_patient_idx
    ON vital_signs (hospital_id, patient_id, recorded_at DESC);

CREATE INDEX vital_signs_encounter_idx
    ON vital_signs (encounter_id, recorded_at DESC);

-- Labs
CREATE TABLE lab_orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    hospital_id UUID NOT NULL REFERENCES hospitals (id) ON DELETE CASCADE,
    patient_id UUID NOT NULL REFERENCES patients (id) ON DELETE CASCADE,
    encounter_id UUID REFERENCES patient_encounters (id) ON DELETE SET NULL,
    service_catalog_id UUID REFERENCES service_catalog (id) ON DELETE SET NULL,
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
CREATE INDEX lab_orders_service_catalog_idx ON lab_orders (service_catalog_id) WHERE service_catalog_id IS NOT NULL;

-- Pharmacy
CREATE TABLE pharmacy_orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    hospital_id UUID NOT NULL REFERENCES hospitals (id) ON DELETE CASCADE,
    patient_id UUID NOT NULL REFERENCES patients (id) ON DELETE CASCADE,
    encounter_id UUID REFERENCES patient_encounters (id) ON DELETE SET NULL,
    service_catalog_id UUID REFERENCES service_catalog (id) ON DELETE SET NULL,
    drug_code TEXT,
    drug_name TEXT NOT NULL,
    dose TEXT,
    route TEXT,
    frequency TEXT,
    quantity_ordered NUMERIC(10, 2) NOT NULL DEFAULT 1 CHECK (quantity_ordered > 0),
    unit TEXT NOT NULL DEFAULT 'each',
    status TEXT NOT NULL DEFAULT 'ordered'
        CHECK (status IN ('ordered', 'verified', 'dispensed', 'cancelled')),
    ordered_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    dispensed_at TIMESTAMPTZ,
    pharmacist_note TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX pharmacy_orders_hospital_patient_idx ON pharmacy_orders (hospital_id, patient_id);
CREATE INDEX pharmacy_orders_hospital_status_idx ON pharmacy_orders (hospital_id, status);
CREATE INDEX pharmacy_orders_service_catalog_idx ON pharmacy_orders (service_catalog_id) WHERE service_catalog_id IS NOT NULL;

-- Billing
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
    payment_intent_id UUID,
    method TEXT NOT NULL
        CHECK (method IN ('cash', 'upi', 'card', 'netbanking', 'wallet', 'pos', 'gateway')),
    amount_cents INT NOT NULL CHECK (amount_cents > 0),
    note TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX bill_payments_bill_idx ON bill_payments (bill_id);

CREATE UNIQUE INDEX bill_payments_intent_uq
    ON bill_payments (payment_intent_id)
    WHERE payment_intent_id IS NOT NULL;

-- OPD, insurance, nursing notes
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
    status TEXT NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'submitted', 'approved', 'denied', 'paid')),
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
    status TEXT NOT NULL DEFAULT 'scheduled'
        CHECK (status IN ('scheduled', 'checked_in', 'completed', 'cancelled', 'no_show')),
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
    note_type TEXT NOT NULL DEFAULT 'general'
        CHECK (note_type IN ('general', 'assessment', 'handoff')),
    recorded_by_display TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX nursing_notes_encounter_idx ON nursing_notes (encounter_id, created_at DESC);

-- Hospital-scoped RBAC
CREATE TABLE hospital_rbac_roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    hospital_id UUID NOT NULL REFERENCES hospitals (id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    slug TEXT NOT NULL,
    description TEXT,
    is_system BOOLEAN NOT NULL DEFAULT false,
    active BOOLEAN NOT NULL DEFAULT true,
    deleted_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (hospital_id, slug)
);

CREATE INDEX hospital_rbac_roles_hospital_active_idx
    ON hospital_rbac_roles (hospital_id)
    WHERE active = true AND deleted_at IS NULL;

CREATE TABLE hospital_rbac_grants (
    role_id UUID NOT NULL REFERENCES hospital_rbac_roles (id) ON DELETE CASCADE,
    permission_key TEXT NOT NULL,
    PRIMARY KEY (role_id, permission_key)
);

CREATE TABLE hospital_rbac_assignments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    hospital_id UUID NOT NULL REFERENCES hospitals (id) ON DELETE CASCADE,
    auth_user_id UUID NOT NULL,
    role_id UUID NOT NULL REFERENCES hospital_rbac_roles (id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (hospital_id, auth_user_id, role_id)
);

CREATE INDEX hospital_rbac_assignments_lookup_idx
    ON hospital_rbac_assignments (tenant_id, hospital_id, auth_user_id);

-- Notifications
CREATE TABLE notification_messages (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_slug         TEXT NOT NULL,
    idempotency_key     TEXT,
    channel             TEXT NOT NULL CHECK (channel IN ('email', 'sms', 'push')),
    provider            TEXT,
    recipient           TEXT NOT NULL,
    subject             TEXT,
    body                TEXT NOT NULL,
    payload             JSONB NOT NULL DEFAULT '{}',
    status              TEXT NOT NULL DEFAULT 'pending'
        CHECK (status IN (
            'pending', 'sending', 'sent', 'delivered',
            'retry_scheduled', 'dlq', 'cancelled'
        )),
    provider_message_id TEXT,
    last_error          TEXT,
    attempt_count       INT NOT NULL DEFAULT 0,
    max_attempts        INT NOT NULL DEFAULT 5,
    next_retry_at       TIMESTAMPTZ,
    ack_deadline_at     TIMESTAMPTZ,
    acknowledged_at     TIMESTAMPTZ,
    dlq_at              TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX notification_messages_idempotency_uq
    ON notification_messages (tenant_slug, idempotency_key)
    WHERE idempotency_key IS NOT NULL AND idempotency_key <> '';

CREATE INDEX notification_messages_worker_idx
    ON notification_messages (status, next_retry_at, created_at)
    WHERE status IN ('pending', 'retry_scheduled');

CREATE INDEX notification_messages_ack_idx
    ON notification_messages (status, ack_deadline_at)
    WHERE status = 'sent' AND acknowledged_at IS NULL;

CREATE TABLE notification_delivery_attempts (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    message_id      UUID NOT NULL REFERENCES notification_messages (id) ON DELETE CASCADE,
    attempt_number  INT NOT NULL,
    provider        TEXT NOT NULL,
    status          TEXT NOT NULL CHECK (status IN ('success', 'failure')),
    provider_msg_id TEXT,
    error_text      TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX notification_delivery_attempts_message_idx
    ON notification_delivery_attempts (message_id, created_at DESC);

-- Payments
CREATE TABLE payment_intents (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_slug         TEXT NOT NULL,
    hospital_id         UUID NOT NULL REFERENCES hospitals (id) ON DELETE CASCADE,
    bill_id             UUID REFERENCES patient_bills (id) ON DELETE SET NULL,
    idempotency_key     TEXT,
    channel             TEXT NOT NULL CHECK (channel IN ('cash', 'upi', 'card', 'netbanking', 'wallet', 'pos')),
    provider            TEXT,
    amount_cents        INT NOT NULL CHECK (amount_cents > 0),
    currency            TEXT NOT NULL DEFAULT 'INR',
    status              TEXT NOT NULL DEFAULT 'pending'
        CHECK (status IN (
            'pending', 'processing', 'requires_action', 'succeeded',
            'failed', 'cancelled', 'retry_scheduled', 'dlq'
        )),
    provider_payment_id TEXT,
    checkout_url        TEXT,
    client_secret       TEXT,
    payer_reference     TEXT,
    metadata            JSONB NOT NULL DEFAULT '{}',
    last_error          TEXT,
    attempt_count       INT NOT NULL DEFAULT 0,
    max_attempts        INT NOT NULL DEFAULT 5,
    next_retry_at       TIMESTAMPTZ,
    expires_at          TIMESTAMPTZ,
    succeeded_at        TIMESTAMPTZ,
    dlq_at              TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX payment_intents_idempotency_uq
    ON payment_intents (tenant_slug, hospital_id, idempotency_key)
    WHERE idempotency_key IS NOT NULL AND idempotency_key <> '';

CREATE INDEX payment_intents_worker_idx
    ON payment_intents (status, next_retry_at, created_at)
    WHERE status IN ('pending', 'retry_scheduled');

CREATE INDEX payment_intents_bill_idx
    ON payment_intents (bill_id)
    WHERE bill_id IS NOT NULL;

CREATE TABLE payment_attempts (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    intent_id       UUID NOT NULL REFERENCES payment_intents (id) ON DELETE CASCADE,
    attempt_number  INT NOT NULL,
    provider        TEXT NOT NULL,
    status          TEXT NOT NULL CHECK (status IN ('success', 'failure')),
    provider_ref    TEXT,
    error_text      TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX payment_attempts_intent_idx
    ON payment_attempts (intent_id, created_at DESC);

-- ------------------------------------------------------------
-- Add foreign keys that cannot be declared inline (table order)
-- ------------------------------------------------------------

ALTER TABLE patient_encounters
    ADD CONSTRAINT patient_encounters_current_bed_id_fkey
    FOREIGN KEY (current_bed_id) REFERENCES beds (id) ON DELETE SET NULL;

ALTER TABLE patient_encounters
    ADD CONSTRAINT patient_encounters_source_opd_appointment_id_fkey
    FOREIGN KEY (source_opd_appointment_id) REFERENCES opd_appointments (id) ON DELETE SET NULL;

ALTER TABLE encounter_location_events
    ADD CONSTRAINT encounter_location_events_from_bed_id_fkey
    FOREIGN KEY (from_bed_id) REFERENCES beds (id) ON DELETE SET NULL;

ALTER TABLE encounter_location_events
    ADD CONSTRAINT encounter_location_events_to_bed_id_fkey
    FOREIGN KEY (to_bed_id) REFERENCES beds (id) ON DELETE SET NULL;

ALTER TABLE bill_payments
    ADD CONSTRAINT bill_payments_payment_intent_id_fkey
    FOREIGN KEY (payment_intent_id) REFERENCES payment_intents (id) ON DELETE SET NULL;

-- Governance/audit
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

-- Idempotency (main API)
CREATE TABLE idempotency_requests (
    key_hash TEXT NOT NULL,
    fingerprint TEXT NOT NULL,
    processing BOOLEAN NOT NULL DEFAULT TRUE,
    status_code INT,
    response_headers JSONB,
    response_body BYTEA,
    started_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at TIMESTAMPTZ,
    PRIMARY KEY (key_hash, fingerprint)
);

CREATE INDEX idempotency_requests_completed_cleanup_idx
    ON idempotency_requests (completed_at)
    WHERE completed_at IS NOT NULL;

-- Finance reconciliation exports
CREATE TABLE his1_billing_export_rows (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    hospital_id UUID NOT NULL REFERENCES hospitals (id) ON DELETE CASCADE,
    import_batch_id UUID,
    source_filename TEXT,
    source_row_no INT,
    facility_name TEXT,
    registration_no TEXT,
    encounter_no TEXT,
    patient_name TEXT,
    opip TEXT,
    invoice_no TEXT,
    invoice_date DATE,
    invoice_time TIME,
    admission_date DATE,
    discharge_date DATE,
    los TEXT,
    service_id TEXT,
    item_no TEXT,
    revenue_head TEXT,
    department_name TEXT,
    sub_department_name TEXT,
    service_name TEXT,
    cpt_code TEXT,
    under_package TEXT,
    package_name TEXT,
    advising_doctor TEXT,
    advising_specialisation TEXT,
    advising_department TEXT,
    rendering_doctor TEXT,
    rendering_specialisation TEXT,
    rendering_department TEXT,
    consulting_doctor TEXT,
    consulting_specialisation TEXT,
    consulting_department TEXT,
    company_name TEXT,
    company_type TEXT,
    payment_type TEXT,
    service_unit TEXT,
    service_amount NUMERIC,
    doctor_amount NUMERIC,
    service_discount NUMERIC,
    doctor_discount NUMERIC,
    item_cost_price NUMERIC,
    total_cost_price NUMERIC,
    patient_payable NUMERIC,
    payer_payable NUMERIC,
    gross_amount NUMERIC,
    total_disc NUMERIC,
    net_amount NUMERIC,
    op_refund_cancel_service TEXT,
    disc_auth_remark TEXT,
    remarks TEXT,
    admission_billing_category TEXT,
    service_billing_category TEXT,
    service_bed_category TEXT,
    mobile_no TEXT,
    nationality TEXT,
    city_name TEXT,
    state_name TEXT,
    country_name TEXT,
    user_name TEXT,
    invoice_id BIGINT,
    active_invoice_no TEXT,
    active_invoice_id TEXT,
    department_type TEXT,
    copay NUMERIC,
    actual_reference_no TEXT,
    is_credit_note SMALLINT,
    refer_doctor TEXT,
    patient_credit_limit NUMERIC,
    sponsor_name TEXT,
    approval_no TEXT,
    cgst NUMERIC,
    sgst NUMERIC,
    unnamed_69 TEXT,
    last_updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    patient_name_norm TEXT GENERATED ALWAYS AS (lower(COALESCE(patient_name, ''))) STORED,
    phone_norm TEXT GENERATED ALWAYS AS (regexp_replace(COALESCE(mobile_no, ''), '[^0-9]+', '', 'g')) STORED
);

CREATE INDEX his1_export_hosp_invoice_idx ON his1_billing_export_rows (hospital_id, invoice_no);
CREATE INDEX his1_export_hosp_invoice_date_idx ON his1_billing_export_rows (hospital_id, invoice_date);
CREATE INDEX his1_export_hosp_reg_idx ON his1_billing_export_rows (hospital_id, registration_no);
CREATE INDEX his1_export_hosp_enc_idx ON his1_billing_export_rows (hospital_id, encounter_no);
CREATE INDEX his1_export_hosp_phone_idx ON his1_billing_export_rows (hospital_id, phone_norm);
CREATE INDEX his1_export_hosp_patient_name_idx ON his1_billing_export_rows (hospital_id, patient_name_norm);
CREATE INDEX his1_export_batch_row_idx ON his1_billing_export_rows (import_batch_id, source_row_no);

CREATE TABLE his2_billing_export_rows (
    id BIGSERIAL PRIMARY KEY,
    tenant_id UUID NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    hospital_id UUID NOT NULL REFERENCES hospitals (id) ON DELETE CASCADE,
    import_batch_id UUID,
    source_filename TEXT,
    source_row_no INT,
    bill_no TEXT,
    patient_name TEXT,
    posted_date DATE,
    charge_head TEXT,
    item_description TEXT,
    item_amount_wo_taxes NUMERIC,
    discount_amt NUMERIC,
    net_amt_wo_taxes NUMERIC,
    sl_no TEXT,
    aadhaar_no TEXT,
    account_group TEXT,
    account_head TEXT,
    activity_conducted TEXT,
    address TEXT,
    adm_reg_date DATE,
    admit_purpose TEXT,
    admitted_ward TEXT,
    admitting_department TEXT,
    admitting_doctor TEXT,
    age TEXT,
    age_in TEXT,
    age_text TEXT,
    amt_variation NUMERIC,
    area TEXT,
    audit_control_no TEXT,
    bed_name TEXT,
    bed_type TEXT,
    bill_closed_date DATE,
    bill_finalized_date DATE,
    bill_open_date DATE,
    bill_remarks TEXT,
    bill_status TEXT,
    bill_type TEXT,
    billing_bed_type TEXT,
    cancel_reason TEXT,
    case_policy_holder_name TEXT,
    case_policy_holder_relationship TEXT,
    case_policy_no TEXT,
    cash_rate TEXT,
    center_city TEXT,
    center_country TEXT,
    center_name TEXT,
    center_region TEXT,
    center_state TEXT,
    center_tin_no TEXT,
    charge_account_group TEXT,
    charge_claim_status TEXT,
    charge_group TEXT,
    charge_id TEXT,
    city TEXT,
    closed_by TEXT,
    code_type TEXT,
    codification_status TEXT,
    codified_by TEXT,
    collection_center TEXT,
    complaint TEXT,
    cond_dr_discount_authorizer TEXT,
    conducting_doctor TEXT,
    consultation_type TEXT,
    country TEXT,
    current_patient_category TEXT,
    current_visit TEXT,
    cust_id TEXT,
    date_of_birth DATE,
    date_of_discharge DATE,
    department TEXT,
    discharge_datetime TIMESTAMPTZ,
    discount_authorizer TEXT,
    discount_plan_name TEXT,
    doctor_discount_amt NUMERIC,
    doctor_net_amount NUMERIC,
    doctor_payment_amt NUMERIC,
    drg_code TEXT,
    drg_description TEXT,
    dyna_package TEXT,
    dyna_package_charge TEXT,
    edd DATE,
    email_id TEXT,
    emergency_visit TEXT,
    employee_identifier_no TEXT,
    finalized_by TEXT,
    first_name TEXT,
    first_of_category TEXT,
    first_visit_date DATE,
    gender TEXT,
    gross_amount NUMERIC,
    hospital_amt NUMERIC,
    hospital_discount_amt NUMERIC,
    hospital_discount_authorizer TEXT,
    ins_bill TEXT,
    item_cgst_tax_amt NUMERIC,
    item_details TEXT,
    item_igst_tax_amt NUMERIC,
    item_prior_auth TEXT,
    item_prior_auth_mode TEXT,
    item_sgst_tax_amt NUMERIC,
    kin_relation_name TEXT,
    last_modified_by TEXT,
    last_name TEXT,
    last_visit_date DATE,
    marital_status TEXT,
    middle_name TEXT,
    mlc_status TEXT,
    mobile_no TEXT,
    mr_no TEXT,
    mrd_case_file_no TEXT,
    name_in_local_language TEXT,
    nationality TEXT,
    net_amt_w_taxes NUMERIC,
    new_revisit_patient TEXT,
    next_of_kin_name TEXT,
    next_of_kin_relation TEXT,
    old_no TEXT,
    op_type TEXT,
    op_ip_visit TEXT,
    opened_by TEXT,
    order_number TEXT,
    original_amount NUMERIC,
    original_rate NUMERIC,
    others TEXT,
    overall_discount_authorizer TEXT,
    patient_amt_wo_taxes NUMERIC,
    patient_amt_with_taxes NUMERIC,
    patient_category TEXT,
    patient_cgst_tax_amt NUMERIC,
    patient_confidentiality_group TEXT,
    patient_igst_tax_amt NUMERIC,
    patient_id TEXT,
    patient_name_wo_title TEXT,
    patient_payment_status TEXT,
    patient_phone_2 TEXT,
    patient_remarks TEXT,
    patient_sgst_tax_amt NUMERIC,
    patient_status TEXT,
    patient_tax_amt NUMERIC,
    patient_title TEXT,
    patient_type TEXT,
    payment_mode TEXT,
    pincode TEXT,
    points_redeemed TEXT,
    posted_date_time TIMESTAMPTZ,
    posted_time TIME,
    pregnancy_status TEXT,
    pres_doctor TEXT,
    pres_dr_discount_authorizer TEXT,
    prescribing_doctor_payment_amt NUMERIC,
    prescribing_dr_amt NUMERIC,
    prescribing_dr_discount NUMERIC,
    previous_visit TEXT,
    pri_claim_id TEXT,
    pri_claim_status TEXT,
    pri_denial_code TEXT,
    pri_employee_id TEXT,
    pri_employee_name TEXT,
    pri_employee_relationship TEXT,
    pri_insurance_company TEXT,
    pri_insurance_company_tin_no TEXT,
    pri_member_id TEXT,
    pri_plan_name TEXT,
    pri_plan_type TEXT,
    pri_plan_validity_end TEXT,
    pri_plan_validity_start TEXT,
    pri_policy_holder_name TEXT,
    pri_policy_holder_relationship TEXT,
    pri_policy_number TEXT,
    pri_prior_auth_id TEXT,
    pri_prior_auth_mode_name TEXT,
    pri_sponsor TEXT,
    pri_sponsor_amt NUMERIC,
    pri_sponsor_amt_wo_taxes NUMERIC,
    pri_sponsor_approval_amt NUMERIC,
    pri_sponsor_cgst_tax_amt NUMERIC,
    pri_sponsor_igst_tax_amt NUMERIC,
    pri_sponsor_sgst_tax_amt NUMERIC,
    pri_sponsor_tax_amt NUMERIC,
    pri_tpa_sponsor_tin_no TEXT,
    primary_bill TEXT,
    primary_bill_sponsor TEXT,
    primary_sponsor_type TEXT,
    procedure TEXT,
    purpose_of_visit TEXT,
    qty NUMERIC,
    rate NUMERIC,
    rate_plan TEXT,
    rate_plan_code TEXT,
    rate_variation TEXT,
    referer_discount_authorizer TEXT,
    referral_amt NUMERIC,
    referral_doctor TEXT,
    referral_doctor_area TEXT,
    referral_doctor_city TEXT,
    referral_doctor_country TEXT,
    referral_doctor_district TEXT,
    referral_doctor_payment_amt NUMERIC,
    referral_doctor_state TEXT,
    referral_dr_discount NUMERIC,
    relation_cont_no TEXT,
    remarks TEXT,
    reopen_reason TEXT,
    return_amount NUMERIC,
    return_qty NUMERIC,
    return_sponsor_amt NUMERIC,
    revenue_department TEXT,
    sec_claim_id TEXT,
    sec_claim_status TEXT,
    sec_denial_code TEXT,
    sec_employee_id TEXT,
    sec_employee_name TEXT,
    sec_employee_relationship TEXT,
    sec_insurance_company TEXT,
    sec_insurance_company_tin_no TEXT,
    sec_member_id TEXT,
    sec_plan_name TEXT,
    sec_plan_type TEXT,
    sec_plan_validity_end TEXT,
    sec_plan_validity_start TEXT,
    sec_policy_holder_name TEXT,
    sec_policy_holder_relationship TEXT,
    sec_policy_number TEXT,
    sec_prior_auth_id TEXT,
    sec_prior_auth_mode_name TEXT,
    sec_sponsor TEXT,
    sec_sponsor_amt NUMERIC,
    sec_sponsor_amt_wo_taxes NUMERIC,
    sec_sponsor_approval_amt NUMERIC,
    sec_sponsor_cgst_tax_amt NUMERIC,
    sec_sponsor_igst_tax_amt NUMERIC,
    sec_sponsor_sgst_tax_amt NUMERIC,
    sec_sponsor_tax_amt NUMERIC,
    sec_tpa_sponsor_tin_no TEXT,
    secondary_bill_sponsor TEXT,
    secondary_sponsor_type TEXT,
    service_group TEXT,
    service_sub_group TEXT,
    source TEXT,
    state TEXT,
    total_sponsor_amt NUMERIC,
    total_sponsor_due_amt NUMERIC,
    total_sponsor_paid_amt NUMERIC,
    total_tax_amt NUMERIC,
    transfer_from_hospital TEXT,
    transfer_to_hospital TEXT,
    treating_department TEXT,
    unidentified_patient TEXT,
    unique_visits TEXT,
    unit TEXT,
    units TEXT,
    usage_type TEXT,
    use_drg TEXT,
    vip_status TEXT,
    visit_classification TEXT,
    visit_id TEXT,
    visit_status TEXT,
    visit_type TEXT,
    ward TEXT,
    ingested_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    patient_name_norm TEXT GENERATED ALWAYS AS (lower(COALESCE(patient_name, ''))) STORED,
    phone_norm TEXT GENERATED ALWAYS AS (regexp_replace(COALESCE(mobile_no, ''), '[^0-9]+', '', 'g')) STORED,
    mrn_norm TEXT GENERATED ALWAYS AS (regexp_replace(COALESCE(mr_no, ''), '[^0-9A-Za-z]+', '', 'g')) STORED
);

CREATE INDEX his2_export_hosp_billno_idx ON his2_billing_export_rows (hospital_id, bill_no);
CREATE INDEX his2_export_hosp_posted_date_idx ON his2_billing_export_rows (hospital_id, posted_date);
CREATE INDEX his2_export_hosp_mrn_idx ON his2_billing_export_rows (hospital_id, mrn_norm);
CREATE INDEX his2_export_hosp_phone_idx ON his2_billing_export_rows (hospital_id, phone_norm);
CREATE INDEX his2_export_hosp_patient_name_idx ON his2_billing_export_rows (hospital_id, patient_name_norm);
CREATE INDEX his2_export_batch_row_idx ON his2_billing_export_rows (import_batch_id, source_row_no);

-- ============================================================
-- Auth database (identity service)
-- ============================================================


CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT 'user'
        CHECK (role IN ('user', 'admin', 'staff', 'billing', 'lab', 'doctor', 'nurse', 'pharmacy', 'board')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX users_email_idx ON users (email);
CREATE INDEX users_active_idx ON users (created_at DESC) WHERE deleted_at IS NULL;

CREATE TABLE refresh_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX refresh_sessions_user_active_idx
    ON refresh_sessions (user_id)
    WHERE revoked_at IS NULL;

CREATE INDEX refresh_sessions_expires_active_idx
    ON refresh_sessions (expires_at)
    WHERE revoked_at IS NULL;

CREATE TABLE idempotency_requests (
    key_hash TEXT NOT NULL,
    fingerprint TEXT NOT NULL,
    processing BOOLEAN NOT NULL DEFAULT TRUE,
    status_code INT,
    response_headers JSONB,
    response_body BYTEA,
    started_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at TIMESTAMPTZ,
    PRIMARY KEY (key_hash, fingerprint)
);

CREATE INDEX idempotency_requests_completed_cleanup_idx
    ON idempotency_requests (completed_at)
    WHERE completed_at IS NOT NULL;
