package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// PatientEncounter is one admission episode (ATD).
type PatientEncounter struct {
	ID                     uuid.UUID  `json:"id"`
	TenantID               uuid.UUID  `json:"tenant_id"`
	HospitalID             uuid.UUID  `json:"hospital_id"`
	PatientID              uuid.UUID  `json:"patient_id"`
	AdmittedAt             time.Time  `json:"admitted_at"`
	DischargedAt           *time.Time `json:"discharged_at,omitempty"`
	ClinicalNotes          *string    `json:"clinical_notes,omitempty"`
	CreatedAt              time.Time  `json:"created_at"`
	AdmissionType          string     `json:"admission_type"`
	CurrentCareUnitID      *uuid.UUID `json:"current_care_unit_id,omitempty"`
	CurrentBedID           *uuid.UUID `json:"current_bed_id,omitempty"`
	ExpectedDischargeDate  *string    `json:"expected_discharge_date,omitempty"`
	CurrentCareUnitCode    *string    `json:"current_care_unit_code,omitempty"`
	CurrentCareUnitName    *string    `json:"current_care_unit_name,omitempty"`
	CurrentCareUnitType    *string    `json:"current_care_unit_type,omitempty"`
	CurrentBedNumber       *string    `json:"current_bed_number,omitempty"`
	SourceOpdAppointmentID *uuid.UUID `json:"source_opd_appointment_id,omitempty"`
}

func (s *PlatformStore) patientInHospital(ctx context.Context, tenantID, hospitalID, patientID uuid.UUID) error {
	var ok bool
	err := s.pool.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM patients
			WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3 AND deleted_at IS NULL)`,
		patientID, tenantID, hospitalID,
	).Scan(&ok)
	if err != nil {
		return err
	}
	if !ok {
		return ErrPatientNotFound
	}
	return nil
}

// CreateEncounter opens an ATD encounter (admission). Optional initialCareUnitID sets placement and logs a first transfer event.
// sourceOpdAppointmentID links admission from an OPD visit when set.
func (s *PlatformStore) CreateEncounter(ctx context.Context, tenantID, hospitalID, patientID uuid.UUID, clinicalNotes *string, initialCareUnitID *uuid.UUID, admissionType string, sourceOpdAppointmentID *uuid.UUID) (PatientEncounter, error) {
	if admissionType == "" {
		admissionType = "routine"
	}
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return PatientEncounter{}, err
	}
	if err := s.patientInHospital(ctx, tenantID, hospitalID, patientID); err != nil {
		return PatientEncounter{}, err
	}
	if initialCareUnitID != nil {
		if err := s.assertActiveCareUnit(ctx, tenantID, hospitalID, *initialCareUnitID); err != nil {
			return PatientEncounter{}, err
		}
	}
	if sourceOpdAppointmentID != nil {
		if err := s.validateOpdAdmissionLink(ctx, tenantID, hospitalID, patientID, *sourceOpdAppointmentID); err != nil {
			return PatientEncounter{}, err
		}
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return PatientEncounter{}, err
	}
	defer tx.Rollback(ctx)

	var e PatientEncounter
	err = tx.QueryRow(ctx, `
		INSERT INTO patient_encounters (tenant_id, hospital_id, patient_id, clinical_notes, current_care_unit_id, admission_type, source_opd_appointment_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, tenant_id, hospital_id, patient_id, admitted_at, discharged_at, clinical_notes, created_at, admission_type`,
		tenantID, hospitalID, patientID, clinicalNotes, initialCareUnitID, admissionType, sourceOpdAppointmentID,
	).Scan(&e.ID, &e.TenantID, &e.HospitalID, &e.PatientID, &e.AdmittedAt, &e.DischargedAt, &e.ClinicalNotes, &e.CreatedAt, &e.AdmissionType)
	if err != nil {
		return PatientEncounter{}, err
	}
	if initialCareUnitID != nil {
		_, err = tx.Exec(ctx, `
			INSERT INTO encounter_location_events (encounter_id, from_care_unit_id, to_care_unit_id)
			VALUES ($1, NULL, $2)`,
			e.ID, *initialCareUnitID)
		if err != nil {
			return PatientEncounter{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return PatientEncounter{}, err
	}
	return s.GetEncounter(ctx, tenantID, hospitalID, e.ID)
}

// DischargeEncounter closes ATD (sets discharged_at), clears placement, and frees any assigned bed.
func (s *PlatformStore) DischargeEncounter(ctx context.Context, tenantID, hospitalID, encounterID uuid.UUID, clinicalNotes *string) error {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var bedID *uuid.UUID
	err = tx.QueryRow(ctx, `
		SELECT current_bed_id FROM patient_encounters
		WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3 AND discharged_at IS NULL
		FOR UPDATE`,
		encounterID, tenantID, hospitalID,
	).Scan(&bedID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrEncounterNotFound
	}
	if err != nil {
		return err
	}

	ct, err := tx.Exec(ctx, `
		UPDATE patient_encounters
		SET discharged_at = now(),
		    current_care_unit_id = NULL,
		    current_bed_id = NULL,
		    clinical_notes = COALESCE($4, clinical_notes),
		    updated_at = now()
		WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3 AND discharged_at IS NULL`,
		encounterID, tenantID, hospitalID, clinicalNotes)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrEncounterNotFound
	}
	if bedID != nil {
		if _, err := tx.Exec(ctx, `
			UPDATE beds SET status = 'available'
			WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3`,
			*bedID, tenantID, hospitalID); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// ListPatientEncounters returns encounters newest first.
func (s *PlatformStore) ListPatientEncounters(ctx context.Context, tenantID, hospitalID, patientID uuid.UUID) ([]PatientEncounter, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return nil, err
	}
	if err := s.patientInHospital(ctx, tenantID, hospitalID, patientID); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT e.id, e.tenant_id, e.hospital_id, e.patient_id, e.admitted_at, e.discharged_at, e.clinical_notes, e.created_at,
		       e.admission_type, e.current_care_unit_id, e.current_bed_id,
		       to_char(e.expected_discharge_date, 'YYYY-MM-DD'), e.source_opd_appointment_id,
		       cu.code, cu.name, cu.unit_type, bed.bed_number
		FROM patient_encounters e
		LEFT JOIN care_units cu ON cu.id = e.current_care_unit_id
		LEFT JOIN beds bed ON bed.id = e.current_bed_id
		WHERE e.tenant_id = $1 AND e.hospital_id = $2 AND e.patient_id = $3
		ORDER BY e.admitted_at DESC`,
		tenantID, hospitalID, patientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PatientEncounter
	for rows.Next() {
		var e PatientEncounter
		if err := rows.Scan(&e.ID, &e.TenantID, &e.HospitalID, &e.PatientID, &e.AdmittedAt, &e.DischargedAt, &e.ClinicalNotes, &e.CreatedAt,
			&e.AdmissionType, &e.CurrentCareUnitID, &e.CurrentBedID, &e.ExpectedDischargeDate, &e.SourceOpdAppointmentID,
			&e.CurrentCareUnitCode, &e.CurrentCareUnitName, &e.CurrentCareUnitType, &e.CurrentBedNumber); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// GetEncounter returns one encounter scoped to tenant+hospital.
func (s *PlatformStore) GetEncounter(ctx context.Context, tenantID, hospitalID, encounterID uuid.UUID) (PatientEncounter, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return PatientEncounter{}, err
	}
	var e PatientEncounter
	err := s.pool.QueryRow(ctx, `
		SELECT e.id, e.tenant_id, e.hospital_id, e.patient_id, e.admitted_at, e.discharged_at, e.clinical_notes, e.created_at,
		       e.admission_type, e.current_care_unit_id, e.current_bed_id,
		       to_char(e.expected_discharge_date, 'YYYY-MM-DD'), e.source_opd_appointment_id,
		       cu.code, cu.name, cu.unit_type, bed.bed_number
		FROM patient_encounters e
		LEFT JOIN care_units cu ON cu.id = e.current_care_unit_id
		LEFT JOIN beds bed ON bed.id = e.current_bed_id
		WHERE e.id = $1 AND e.tenant_id = $2 AND e.hospital_id = $3`,
		encounterID, tenantID, hospitalID,
	).Scan(&e.ID, &e.TenantID, &e.HospitalID, &e.PatientID, &e.AdmittedAt, &e.DischargedAt, &e.ClinicalNotes, &e.CreatedAt,
		&e.AdmissionType, &e.CurrentCareUnitID, &e.CurrentBedID, &e.ExpectedDischargeDate, &e.SourceOpdAppointmentID,
		&e.CurrentCareUnitCode, &e.CurrentCareUnitName, &e.CurrentCareUnitType, &e.CurrentBedNumber)
	if errors.Is(err, pgx.ErrNoRows) {
		return PatientEncounter{}, ErrEncounterNotFound
	}
	return e, err
}
