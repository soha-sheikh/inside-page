export type Tenant = {
  tenant_id: string;
  tenant_slug: string;
  name: string;
};

export type AuthUser = {
  id: string;
  email: string;
  role: string;
  created_at: string;
  updated_at: string;
};

export type HospitalChain = {
  id: string;
  tenant_id: string;
  slug: string;
  name: string;
};

export type Hospital = {
  id: string;
  chain_id: string;
  name: string;
  code: string;
  created_at?: string;
};

export type Patient = {
  id: string;
  display_name: string;
  phone_norm?: string;
  contact_email?: string | null;
  external_registration_no?: string;
  date_of_birth?: string;
  gender?: string;
  city_name?: string;
  state_name?: string;
  country_name?: string;
  /** Present when the patient record is linked to a platform login (roles attach to this id). */
  auth_user_id?: string | null;
};

export type OrgUnit = {
  id: string;
  tenant_id: string;
  name: string;
  path: string;
};

export type CareUnit = {
  id: string;
  hospital_id: string;
  unit_type: "ward" | "icu" | "ot" | string;
  name: string;
  code: string;
  bed_capacity?: number | null;
  active: boolean;
};

export type PatientEncounter = {
  id: string;
  patient_id: string;
  admitted_at: string;
  discharged_at?: string | null;
  clinical_notes?: string | null;
  admission_type: string;
  current_care_unit_id?: string | null;
  current_bed_id?: string | null;
  expected_discharge_date?: string | null;
  current_care_unit_code?: string | null;
  current_care_unit_name?: string | null;
  current_care_unit_type?: string | null;
  current_bed_number?: string | null;
  source_opd_appointment_id?: string | null;
};

export type MISSummary = {
  hospital_id: string;
  open_encounters: number;
  beds_total: number;
  beds_occupied: number;
  beds_available: number;
  lab_orders_pending: number;
  pharmacy_orders_queued: number;
  draft_bills: number;
  outstanding_claims_cents: number;
  opd_appointments_today: number;
  census_window_days: number;
};

export type OPDAppointment = {
  id: string;
  tenant_id: string;
  hospital_id: string;
  patient_id?: string | null;
  scheduled_at: string;
  duration_minutes: number;
  status: string;
  chief_complaint?: string | null;
  department?: string | null;
  provider_name?: string | null;
  token_no?: number | null;
  created_at: string;
};

export type InsurancePayer = {
  id: string;
  tenant_id: string;
  hospital_id: string;
  name: string;
  code: string;
  active: boolean;
  created_at: string;
};

export type InsuranceClaim = {
  id: string;
  tenant_id: string;
  hospital_id: string;
  patient_id: string;
  payer_id: string;
  bill_id?: string | null;
  status: string;
  claim_amount_cents: number;
  external_ref?: string | null;
  notes?: string | null;
  created_at: string;
};

export type NursingNote = {
  id: string;
  tenant_id: string;
  hospital_id: string;
  encounter_id: string;
  note_text: string;
  note_type: string;
  recorded_by_display?: string | null;
  created_at: string;
};

export type EncounterLocationEvent = {
  id: string;
  encounter_id: string;
  from_care_unit_id?: string | null;
  to_care_unit_id: string;
  occurred_at: string;
  note?: string | null;
  from_care_unit_code?: string | null;
  from_care_unit_name?: string | null;
  to_care_unit_code: string;
  to_care_unit_name: string;
};

export type PharmacyOrder = {
  id: string;
  patient_id: string;
  encounter_id?: string | null;
  service_catalog_id?: string | null;
  drug_code?: string | null;
  drug_name: string;
  dose?: string | null;
  route?: string | null;
  frequency?: string | null;
  quantity_ordered: number;
  unit: string;
  status: string;
  ordered_at: string;
  dispensed_at?: string | null;
  pharmacist_note?: string | null;
};

export type ServiceCatalogItem = {
  id: string;
  code: string;
  name: string;
  unit_price_cents: number;
  active: boolean;
  catalog_kind: string;
  icd10_code?: string | null;
  icd11_code?: string | null;
  snomed_ct?: string | null;
  loinc_code?: string | null;
  stock_on_hand: number;
  default_unit: string;
};

export type LabOrder = {
  id: string;
  encounter_id?: string | null;
  service_catalog_id?: string | null;
  test_code: string;
  test_name: string;
  status: string;
  result_text?: string | null;
};

export type PatientBillHeader = {
  id: string;
  bill_no: string;
  status: string;
  total_cents: number;
  subtotal_cents?: number;
  tax_cents?: number;
  patient_id?: string;
  hospital_id?: string;
  encounter_id?: string | null;
  issued_at?: string | null;
  paid_at?: string | null;
  created_at: string;
};

export type PatientBillLine = {
  id: string;
  bill_id: string;
  line_no: number;
  description: string;
  quantity: number;
  unit_price_cents: number;
  line_total_cents: number;
  service_catalog_id?: string | null;
};

export type BillPayment = {
  id: string;
  bill_id: string;
  method: string;
  amount_cents: number;
  note?: string | null;
  created_at: string;
};

export type BillDocument = {
  bill: PatientBillHeader;
  lines: PatientBillLine[];
  payments: BillPayment[];
  patient_display_name: string;
  hospital_name: string;
  chain_name: string;
  amount_paid_cents: number;
  balance_due_cents: number;
};

export type Bed = {
  id: string;
  tenant_id?: string;
  hospital_id?: string;
  care_unit_id: string;
  bed_number: string;
  status: "available" | "occupied" | "maintenance";
  active: boolean;
  care_unit_code?: string;
  care_unit_name?: string;
  unit_type?: string;
  occupant_encounter_id?: string | null;
  occupant_patient_id?: string | null;
  occupant_display_name?: string | null;
};

export type BedOccupancySummary = {
  care_unit_id: string;
  care_unit_code: string;
  care_unit_name: string;
  unit_type: string;
  total_beds: number;
  occupied: number;
  available: number;
  maintenance: number;
};

export type OTUtilization = {
  care_unit_id: string;
  code: string;
  name: string;
  capacity?: number | null;
  active_encounters: number;
};

export type DischargeSummaryBill = {
  id: string;
  bill_no: string;
  status: string;
  total_cents: number;
  encounter_id?: string | null;
  issued_at?: string | null;
  paid_at?: string | null;
  created_at?: string;
};

export type DischargeSummary = {
  encounter: PatientEncounter;
  patient: Patient;
  vitals: VitalSign[];
  lab_orders: LabOrder[];
  pharmacy_orders: PharmacyOrder[];
  location_events: EncounterLocationEvent[];
  bills: DischargeSummaryBill[];
};

export type VitalSign = {
  id: string;
  patient_id: string;
  encounter_id?: string | null;
  recorded_at: string;
  temperature_c?: number | null;
  pulse_bpm?: number | null;
  bp_systolic?: number | null;
  bp_diastolic?: number | null;
  respiratory_rate?: number | null;
  spo2_percent?: number | null;
  weight_kg?: number | null;
  height_cm?: number | null;
  blood_sugar_mg_dl?: number | null;
  notes?: string | null;
  recorded_by?: string | null;
};

export type AuditEntry = {
  id: string;
  tenant_id?: string | null;
  actor_id?: string | null;
  actor_role?: string | null;
  action: string;
  resource_type: string;
  resource_id?: string | null;
  http_method?: string | null;
  http_path?: string | null;
  summary?: string | null;
  created_at: string;
};

export type ImportBatchStatus = {
  id: string;
  hospital_id: string;
  original_filename?: string | null;
  status: string;
  row_total: number;
  row_inserted: number;
  row_skipped: number;
  row_failed: number;
  parse_errors: number;
  error_summary?: string | null;
  created_at: string;
  started_at?: string | null;
  completed_at?: string | null;
};

/** Site-scoped RBAC (roles + grants + user assignments), per hospital. */
export type HospitalRBACPermissionCatalogItem = {
  key: string;
  label: string;
};

export type HospitalRBACRole = {
  id: string;
  tenant_id: string;
  hospital_id: string;
  name: string;
  slug: string;
  description?: string;
  is_system: boolean;
  active: boolean;
  created_at: string;
  updated_at: string;
};

export type HospitalRBACAssignmentRow = {
  auth_user_id: string;
  role_id: string;
  role_name: string;
  role_slug: string;
  is_system: boolean;
};

export type HospitalRBACMyPermissions = {
  auth_user_id: string;
  hospital_id: string;
  platform_admin: boolean;
  permission_keys: string[];
};
