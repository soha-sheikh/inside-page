package store

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var ErrPatientNotFound = errors.New("patient not found")

// GetPatient returns one non-deleted patient scoped to tenant and hospital.
func (s *PlatformStore) GetPatient(ctx context.Context, tenantID, hospitalID, patientID uuid.UUID) (Patient, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return Patient{}, err
	}
	var p Patient
	err := s.pool.QueryRow(ctx, `
		SELECT id, hospital_id, chain_id, external_registration_no, display_name, phone_norm,
		       date_of_birth, gender, city_name, state_name, country_name, pincode, contact_email, source, auth_user_id, created_at
		FROM patients
		WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3 AND deleted_at IS NULL`,
		patientID, tenantID, hospitalID,
	).Scan(&p.ID, &p.HospitalID, &p.ChainID, &p.ExternalRegistrationNo, &p.DisplayName, &p.PhoneNorm,
		&p.DateOfBirth, &p.Gender, &p.CityName, &p.StateName, &p.CountryName, &p.Pincode, &p.ContactEmail, &p.Source, &p.AuthUserID, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Patient{}, ErrPatientNotFound
	}
	return p, err
}

// LinkPatientAuthUser sets patients.auth_user_id (platform admin operation).
func (s *PlatformStore) LinkPatientAuthUser(ctx context.Context, tenantID, hospitalID, patientID, authUserID uuid.UUID) error {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return err
	}
	ct, err := s.pool.Exec(ctx, `
		UPDATE patients SET auth_user_id = $4, updated_at = now()
		WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3 AND deleted_at IS NULL`,
		patientID, tenantID, hospitalID, authUserID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrPatientNotFound
	}
	return nil
}

// SoftDeletePatient sets deleted_at.
func (s *PlatformStore) SoftDeletePatient(ctx context.Context, tenantID, hospitalID, patientID uuid.UUID) error {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return err
	}
	ct, err := s.pool.Exec(ctx, `
		UPDATE patients SET deleted_at = now(), updated_at = now()
		WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3 AND deleted_at IS NULL`,
		patientID, tenantID, hospitalID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrPatientNotFound
	}
	return nil
}

// HardDeletePatient permanently removes the patient row.
func (s *PlatformStore) HardDeletePatient(ctx context.Context, tenantID, hospitalID, patientID uuid.UUID) error {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return err
	}
	ct, err := s.pool.Exec(ctx, `
		DELETE FROM patients
		WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3`,
		patientID, tenantID, hospitalID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrPatientNotFound
	}
	return nil
}

// AnonymizePatientGDPR clears direct identifiers while keeping the registration row for audit continuity.
func (s *PlatformStore) AnonymizePatientGDPR(ctx context.Context, tenantID, hospitalID, patientID uuid.UUID) error {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return err
	}
	ct, err := s.pool.Exec(ctx, `
		UPDATE patients SET
			display_name = '[erased]',
			phone_norm = NULL,
			date_of_birth = NULL,
			gender = NULL,
			address_line = NULL,
			area_name = NULL,
			city_name = NULL,
			state_name = NULL,
			country_name = NULL,
			pincode = NULL,
			identity_type = NULL,
			identity_number = NULL,
			registration_type = NULL,
			contact_email = NULL,
			external_registration_no = NULL,
			auth_user_id = NULL,
			encoded_at = NULL,
			updated_at = now()
		WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3 AND deleted_at IS NULL`,
		patientID, tenantID, hospitalID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrPatientNotFound
	}
	return nil
}
