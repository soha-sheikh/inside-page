package store

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type InsurancePayer struct {
	ID          uuid.UUID `json:"id"`
	TenantID    uuid.UUID `json:"tenant_id"`
	HospitalID  uuid.UUID `json:"hospital_id"`
	Name        string    `json:"name"`
	Code        string    `json:"code"`
	Active      bool      `json:"active"`
	CreatedAt   time.Time `json:"created_at"`
}

type InsuranceClaim struct {
	ID                uuid.UUID  `json:"id"`
	TenantID          uuid.UUID  `json:"tenant_id"`
	HospitalID        uuid.UUID  `json:"hospital_id"`
	PatientID         uuid.UUID  `json:"patient_id"`
	PayerID           uuid.UUID  `json:"payer_id"`
	BillID            *uuid.UUID `json:"bill_id,omitempty"`
	Status            string     `json:"status"`
	ClaimAmountCents  int        `json:"claim_amount_cents"`
	ExternalRef       *string    `json:"external_ref,omitempty"`
	Notes             *string    `json:"notes,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
}

func (s *PlatformStore) CreateInsurancePayer(ctx context.Context, tenantID, hospitalID uuid.UUID, name, code string) (InsurancePayer, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return InsurancePayer{}, err
	}
	name = strings.TrimSpace(name)
	code = strings.TrimSpace(strings.ToUpper(code))
	if name == "" || code == "" {
		return InsurancePayer{}, errors.New("name and code required")
	}
	var p InsurancePayer
	err := s.pool.QueryRow(ctx, `
		INSERT INTO insurance_payers (tenant_id, hospital_id, name, code)
		VALUES ($1, $2, $3, $4)
		RETURNING id, tenant_id, hospital_id, name, code, active, created_at`,
		tenantID, hospitalID, name, code,
	).Scan(&p.ID, &p.TenantID, &p.HospitalID, &p.Name, &p.Code, &p.Active, &p.CreatedAt)
	return p, err
}

func (s *PlatformStore) ListInsurancePayers(ctx context.Context, tenantID, hospitalID uuid.UUID) ([]InsurancePayer, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, tenant_id, hospital_id, name, code, active, created_at
		FROM insurance_payers WHERE tenant_id = $1 AND hospital_id = $2 AND active = TRUE ORDER BY name`,
		tenantID, hospitalID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []InsurancePayer
	for rows.Next() {
		var p InsurancePayer
		if err := rows.Scan(&p.ID, &p.TenantID, &p.HospitalID, &p.Name, &p.Code, &p.Active, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *PlatformStore) CreateInsuranceClaim(ctx context.Context, tenantID, hospitalID, patientID, payerID uuid.UUID, billID *uuid.UUID, amountCents int, externalRef, notes *string) (InsuranceClaim, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return InsuranceClaim{}, err
	}
	if err := s.patientInHospital(ctx, tenantID, hospitalID, patientID); err != nil {
		return InsuranceClaim{}, err
	}
	var payerOK bool
	_ = s.pool.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM insurance_payers WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3 AND active)`,
		payerID, tenantID, hospitalID).Scan(&payerOK)
	if !payerOK {
		return InsuranceClaim{}, errors.New("payer not found")
	}
	var c InsuranceClaim
	err := s.pool.QueryRow(ctx, `
		INSERT INTO insurance_claims (tenant_id, hospital_id, patient_id, payer_id, bill_id, claim_amount_cents, external_ref, notes)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		RETURNING id, tenant_id, hospital_id, patient_id, payer_id, bill_id, status, claim_amount_cents, external_ref, notes, created_at`,
		tenantID, hospitalID, patientID, payerID, billID, amountCents, externalRef, notes,
	).Scan(&c.ID, &c.TenantID, &c.HospitalID, &c.PatientID, &c.PayerID, &c.BillID, &c.Status, &c.ClaimAmountCents, &c.ExternalRef, &c.Notes, &c.CreatedAt)
	return c, err
}

func (s *PlatformStore) ListInsuranceClaims(ctx context.Context, tenantID, hospitalID uuid.UUID, status string, limit int) ([]InsuranceClaim, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	status = strings.TrimSpace(strings.ToLower(status))
	var rows pgx.Rows
	var err error
	if status == "" {
		rows, err = s.pool.Query(ctx, `
			SELECT id, tenant_id, hospital_id, patient_id, payer_id, bill_id, status, claim_amount_cents, external_ref, notes, created_at
			FROM insurance_claims WHERE tenant_id = $1 AND hospital_id = $2 ORDER BY created_at DESC LIMIT $3`,
			tenantID, hospitalID, limit)
	} else {
		rows, err = s.pool.Query(ctx, `
			SELECT id, tenant_id, hospital_id, patient_id, payer_id, bill_id, status, claim_amount_cents, external_ref, notes, created_at
			FROM insurance_claims WHERE tenant_id = $1 AND hospital_id = $2 AND status = $3 ORDER BY created_at DESC LIMIT $4`,
			tenantID, hospitalID, status, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []InsuranceClaim
	for rows.Next() {
		var c InsuranceClaim
		if err := rows.Scan(&c.ID, &c.TenantID, &c.HospitalID, &c.PatientID, &c.PayerID, &c.BillID, &c.Status, &c.ClaimAmountCents, &c.ExternalRef, &c.Notes, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

var ErrInsuranceClaimNotFound = errors.New("insurance claim not found")

func (s *PlatformStore) PatchInsuranceClaimStatus(ctx context.Context, tenantID, hospitalID, claimID uuid.UUID, status string) (InsuranceClaim, error) {
	status = strings.TrimSpace(strings.ToLower(status))
	switch status {
	case "draft", "submitted", "approved", "denied", "paid":
	default:
		return InsuranceClaim{}, errors.New("invalid status")
	}
	var c InsuranceClaim
	err := s.pool.QueryRow(ctx, `
		UPDATE insurance_claims SET status = $4, updated_at = now()
		WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3
		RETURNING id, tenant_id, hospital_id, patient_id, payer_id, bill_id, status, claim_amount_cents, external_ref, notes, created_at`,
		claimID, tenantID, hospitalID, status,
	).Scan(&c.ID, &c.TenantID, &c.HospitalID, &c.PatientID, &c.PayerID, &c.BillID, &c.Status, &c.ClaimAmountCents, &c.ExternalRef, &c.Notes, &c.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return InsuranceClaim{}, ErrInsuranceClaimNotFound
	}
	return c, err
}
