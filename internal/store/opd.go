package store

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type OPDAppointment struct {
	ID              uuid.UUID  `json:"id"`
	TenantID        uuid.UUID  `json:"tenant_id"`
	HospitalID      uuid.UUID  `json:"hospital_id"`
	PatientID       *uuid.UUID `json:"patient_id,omitempty"`
	ScheduledAt     time.Time  `json:"scheduled_at"`
	DurationMinutes int        `json:"duration_minutes"`
	Status          string     `json:"status"`
	ChiefComplaint  *string    `json:"chief_complaint,omitempty"`
	Department      *string    `json:"department,omitempty"`
	ProviderName    *string    `json:"provider_name,omitempty"`
	TokenNo         *int       `json:"token_no,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}

func (s *PlatformStore) CreateOPDAppointment(ctx context.Context, tenantID, hospitalID uuid.UUID, patientID *uuid.UUID, scheduledAt time.Time, duration int, chiefComplaint, department, providerName *string) (OPDAppointment, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return OPDAppointment{}, err
	}
	if patientID != nil {
		if err := s.patientInHospital(ctx, tenantID, hospitalID, *patientID); err != nil {
			return OPDAppointment{}, err
		}
	}
	if duration <= 0 {
		duration = 30
	}
	var next int
	_ = s.pool.QueryRow(ctx, `
		SELECT COALESCE(MAX(token_no), 0) + 1 FROM opd_appointments
		WHERE hospital_id = $1 AND (scheduled_at AT TIME ZONE 'UTC')::date = ($2 AT TIME ZONE 'UTC')::date`,
		hospitalID, scheduledAt,
	).Scan(&next)
	tokenNo := next
	var a OPDAppointment
	err := s.pool.QueryRow(ctx, `
		INSERT INTO opd_appointments (tenant_id, hospital_id, patient_id, scheduled_at, duration_minutes, chief_complaint, department, provider_name, token_no)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		RETURNING id, tenant_id, hospital_id, patient_id, scheduled_at, duration_minutes, status, chief_complaint, department, provider_name, token_no, created_at`,
		tenantID, hospitalID, patientID, scheduledAt, duration, chiefComplaint, department, providerName, tokenNo,
	).Scan(&a.ID, &a.TenantID, &a.HospitalID, &a.PatientID, &a.ScheduledAt, &a.DurationMinutes, &a.Status, &a.ChiefComplaint, &a.Department, &a.ProviderName, &a.TokenNo, &a.CreatedAt)
	return a, err
}

func (s *PlatformStore) ListOPDAppointments(ctx context.Context, tenantID, hospitalID uuid.UUID, from, to *time.Time, limit int) ([]OPDAppointment, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	var rows pgx.Rows
	var err error
	if from != nil && to != nil {
		rows, err = s.pool.Query(ctx, `
			SELECT id, tenant_id, hospital_id, patient_id, scheduled_at, duration_minutes, status, chief_complaint, department, provider_name, token_no, created_at
			FROM opd_appointments
			WHERE tenant_id = $1 AND hospital_id = $2 AND scheduled_at >= $3 AND scheduled_at < $4
			ORDER BY scheduled_at ASC LIMIT $5`,
			tenantID, hospitalID, *from, *to, limit)
	} else {
		rows, err = s.pool.Query(ctx, `
			SELECT id, tenant_id, hospital_id, patient_id, scheduled_at, duration_minutes, status, chief_complaint, department, provider_name, token_no, created_at
			FROM opd_appointments
			WHERE tenant_id = $1 AND hospital_id = $2
			ORDER BY scheduled_at DESC LIMIT $3`,
			tenantID, hospitalID, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []OPDAppointment
	for rows.Next() {
		var a OPDAppointment
		if err := rows.Scan(&a.ID, &a.TenantID, &a.HospitalID, &a.PatientID, &a.ScheduledAt, &a.DurationMinutes, &a.Status, &a.ChiefComplaint, &a.Department, &a.ProviderName, &a.TokenNo, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

var ErrOPDAppointmentNotFound = errors.New("opd appointment not found")

func (s *PlatformStore) PatchOPDAppointmentStatus(ctx context.Context, tenantID, hospitalID, apptID uuid.UUID, status string) (OPDAppointment, error) {
	status = strings.TrimSpace(strings.ToLower(status))
	switch status {
	case "scheduled", "checked_in", "completed", "cancelled", "no_show":
	default:
		return OPDAppointment{}, errors.New("invalid status")
	}
	var a OPDAppointment
	err := s.pool.QueryRow(ctx, `
		UPDATE opd_appointments SET status = $4, updated_at = now()
		WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3
		RETURNING id, tenant_id, hospital_id, patient_id, scheduled_at, duration_minutes, status, chief_complaint, department, provider_name, token_no, created_at`,
		apptID, tenantID, hospitalID, status,
	).Scan(&a.ID, &a.TenantID, &a.HospitalID, &a.PatientID, &a.ScheduledAt, &a.DurationMinutes, &a.Status, &a.ChiefComplaint, &a.Department, &a.ProviderName, &a.TokenNo, &a.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return OPDAppointment{}, ErrOPDAppointmentNotFound
	}
	return a, err
}

func (s *PlatformStore) validateOpdAdmissionLink(ctx context.Context, tenantID, hospitalID, patientID uuid.UUID, apptID uuid.UUID) error {
	var hid uuid.UUID
	var pid *uuid.UUID
	err := s.pool.QueryRow(ctx, `
		SELECT hospital_id, patient_id FROM opd_appointments
		WHERE id = $1 AND tenant_id = $2`,
		apptID, tenantID,
	).Scan(&hid, &pid)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrOPDAppointmentNotFound
	}
	if err != nil {
		return err
	}
	if hid != hospitalID {
		return errors.New("opd appointment hospital mismatch")
	}
	if pid != nil && *pid != patientID {
		return errors.New("opd appointment patient mismatch")
	}
	return nil
}
