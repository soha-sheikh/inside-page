package store

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// PharmacyOrder is a medication fulfilment row for inpatient/outpatient use.
type PharmacyOrder struct {
	ID                 uuid.UUID  `json:"id"`
	TenantID           uuid.UUID  `json:"tenant_id"`
	HospitalID         uuid.UUID  `json:"hospital_id"`
	PatientID          uuid.UUID  `json:"patient_id"`
	EncounterID        *uuid.UUID `json:"encounter_id,omitempty"`
	ServiceCatalogID   *uuid.UUID `json:"service_catalog_id,omitempty"`
	DrugCode           *string    `json:"drug_code,omitempty"`
	DrugName           string     `json:"drug_name"`
	Dose               *string    `json:"dose,omitempty"`
	Route              *string    `json:"route,omitempty"`
	Frequency          *string    `json:"frequency,omitempty"`
	QuantityOrdered    float64    `json:"quantity_ordered"`
	Unit               string     `json:"unit"`
	Status             string     `json:"status"`
	OrderedAt          time.Time  `json:"ordered_at"`
	DispensedAt        *time.Time `json:"dispensed_at,omitempty"`
	PharmacistNote     *string    `json:"pharmacist_note,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type PharmacyOrderInput struct {
	EncounterID       *uuid.UUID
	ServiceCatalogID  *uuid.UUID
	DrugCode          *string
	DrugName          string
	Dose              *string
	Route             *string
	Frequency         *string
	QuantityOrdered   float64
	Unit              string
}

// CreatePharmacyOrder inserts a new medication order in ordered status.
// When ServiceCatalogID is set, drug name and code come from the formulary (catalog_kind medicine).
func (s *PlatformStore) CreatePharmacyOrder(ctx context.Context, tenantID, hospitalID, patientID uuid.UUID, in PharmacyOrderInput) (PharmacyOrder, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return PharmacyOrder{}, err
	}
	if err := s.patientInHospital(ctx, tenantID, hospitalID, patientID); err != nil {
		return PharmacyOrder{}, err
	}
	if in.EncounterID != nil {
		e, err := s.GetEncounter(ctx, tenantID, hospitalID, *in.EncounterID)
		if err != nil {
			return PharmacyOrder{}, err
		}
		if e.PatientID != patientID {
			return PharmacyOrder{}, fmt.Errorf("encounter does not belong to this patient")
		}
	}
	var catID *uuid.UUID
	var drugCode *string
	name := strings.TrimSpace(in.DrugName)
	if in.ServiceCatalogID != nil {
		it, err := s.GetServiceCatalogItem(ctx, tenantID, hospitalID, *in.ServiceCatalogID)
		if err != nil {
			return PharmacyOrder{}, err
		}
		if it.CatalogKind != "medicine" {
			return PharmacyOrder{}, fmt.Errorf("service_catalog_id must reference a medicine catalog item")
		}
		name = it.Name
		c := it.Code
		drugCode = &c
		cid := *in.ServiceCatalogID
		catID = &cid
		if strings.TrimSpace(in.Unit) == "" || in.Unit == "each" {
			in.Unit = it.DefaultUnit
		}
	}
	if name == "" {
		return PharmacyOrder{}, fmt.Errorf("drug_name is required unless service_catalog_id is set")
	}
	qty := in.QuantityOrdered
	if qty <= 0 {
		qty = 1
	}
	unit := strings.TrimSpace(in.Unit)
	if unit == "" {
		unit = "each"
	}
	if drugCode == nil && in.DrugCode != nil {
		drugCode = in.DrugCode
	}
	var o PharmacyOrder
	err := s.pool.QueryRow(ctx, `
		INSERT INTO pharmacy_orders (
			tenant_id, hospital_id, patient_id, encounter_id, service_catalog_id,
			drug_code, drug_name, dose, route, frequency, quantity_ordered, unit, status
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, 'ordered')
		RETURNING id, tenant_id, hospital_id, patient_id, encounter_id, service_catalog_id,
			drug_code, drug_name, dose, route, frequency, quantity_ordered::float8, unit, status,
			ordered_at, dispensed_at, pharmacist_note, created_at, updated_at`,
		tenantID, hospitalID, patientID, in.EncounterID, catID,
		drugCode, name, in.Dose, in.Route, in.Frequency, qty, unit,
	).Scan(
		&o.ID, &o.TenantID, &o.HospitalID, &o.PatientID, &o.EncounterID, &o.ServiceCatalogID,
		&o.DrugCode, &o.DrugName, &o.Dose, &o.Route, &o.Frequency, &o.QuantityOrdered, &o.Unit, &o.Status,
		&o.OrderedAt, &o.DispensedAt, &o.PharmacistNote, &o.CreatedAt, &o.UpdatedAt,
	)
	return o, err
}

// GetPharmacyOrder loads one order scoped to tenant and hospital.
func (s *PlatformStore) GetPharmacyOrder(ctx context.Context, tenantID, hospitalID, orderID uuid.UUID) (PharmacyOrder, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return PharmacyOrder{}, err
	}
	var o PharmacyOrder
	err := s.pool.QueryRow(ctx, `
		SELECT id, tenant_id, hospital_id, patient_id, encounter_id, service_catalog_id,
		       drug_code, drug_name, dose, route, frequency, quantity_ordered::float8, unit, status,
		       ordered_at, dispensed_at, pharmacist_note, created_at, updated_at
		FROM pharmacy_orders
		WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3`,
		orderID, tenantID, hospitalID,
	).Scan(
		&o.ID, &o.TenantID, &o.HospitalID, &o.PatientID, &o.EncounterID, &o.ServiceCatalogID,
		&o.DrugCode, &o.DrugName, &o.Dose, &o.Route, &o.Frequency, &o.QuantityOrdered, &o.Unit, &o.Status,
		&o.OrderedAt, &o.DispensedAt, &o.PharmacistNote, &o.CreatedAt, &o.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return PharmacyOrder{}, ErrPharmacyNotFound
	}
	return o, err
}

func scanPharmacyRows(rows pgx.Rows) ([]PharmacyOrder, error) {
	defer rows.Close()
	var out []PharmacyOrder
	for rows.Next() {
		var o PharmacyOrder
		if err := rows.Scan(
			&o.ID, &o.TenantID, &o.HospitalID, &o.PatientID, &o.EncounterID, &o.ServiceCatalogID,
			&o.DrugCode, &o.DrugName, &o.Dose, &o.Route, &o.Frequency, &o.QuantityOrdered, &o.Unit, &o.Status,
			&o.OrderedAt, &o.DispensedAt, &o.PharmacistNote, &o.CreatedAt, &o.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// ListPatientPharmacyOrders returns medication orders for one patient.
func (s *PlatformStore) ListPatientPharmacyOrders(ctx context.Context, tenantID, hospitalID, patientID uuid.UUID) ([]PharmacyOrder, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return nil, err
	}
	if err := s.patientInHospital(ctx, tenantID, hospitalID, patientID); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, tenant_id, hospital_id, patient_id, encounter_id, service_catalog_id,
		       drug_code, drug_name, dose, route, frequency, quantity_ordered::float8, unit, status,
		       ordered_at, dispensed_at, pharmacist_note, created_at, updated_at
		FROM pharmacy_orders
		WHERE tenant_id = $1 AND hospital_id = $2 AND patient_id = $3
		ORDER BY ordered_at DESC`,
		tenantID, hospitalID, patientID)
	if err != nil {
		return nil, err
	}
	return scanPharmacyRows(rows)
}

// ListHospitalPharmacyOrders returns a hospital-wide queue, optionally filtered by status.
func (s *PlatformStore) ListHospitalPharmacyOrders(ctx context.Context, tenantID, hospitalID uuid.UUID, status string, limit int) ([]PharmacyOrder, error) {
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
			SELECT id, tenant_id, hospital_id, patient_id, encounter_id, service_catalog_id,
			       drug_code, drug_name, dose, route, frequency, quantity_ordered::float8, unit, status,
			       ordered_at, dispensed_at, pharmacist_note, created_at, updated_at
			FROM pharmacy_orders
			WHERE tenant_id = $1 AND hospital_id = $2
			ORDER BY ordered_at DESC
			LIMIT $3`,
			tenantID, hospitalID, limit)
	} else {
		rows, err = s.pool.Query(ctx, `
			SELECT id, tenant_id, hospital_id, patient_id, encounter_id, service_catalog_id,
			       drug_code, drug_name, dose, route, frequency, quantity_ordered::float8, unit, status,
			       ordered_at, dispensed_at, pharmacist_note, created_at, updated_at
			FROM pharmacy_orders
			WHERE tenant_id = $1 AND hospital_id = $2 AND status = $3
			ORDER BY ordered_at DESC
			LIMIT $4`,
			tenantID, hospitalID, status, limit)
	}
	if err != nil {
		return nil, err
	}
	return scanPharmacyRows(rows)
}

// PatchPharmacyOrderStatus updates workflow state (verified, dispensed, cancelled).
func (s *PlatformStore) PatchPharmacyOrderStatus(ctx context.Context, tenantID, hospitalID, orderID uuid.UUID, newStatus string, pharmacistNote *string) (PharmacyOrder, error) {
	o, err := s.GetPharmacyOrder(ctx, tenantID, hospitalID, orderID)
	if err != nil {
		return PharmacyOrder{}, err
	}
	newStatus = strings.TrimSpace(strings.ToLower(newStatus))
	if newStatus != "verified" && newStatus != "dispensed" && newStatus != "cancelled" {
		return PharmacyOrder{}, fmt.Errorf("invalid status")
	}
	switch o.Status {
	case "ordered":
		if newStatus != "verified" && newStatus != "cancelled" {
			return PharmacyOrder{}, fmt.Errorf("invalid transition from ordered")
		}
	case "verified":
		if newStatus != "dispensed" && newStatus != "cancelled" {
			return PharmacyOrder{}, fmt.Errorf("invalid transition from verified")
		}
	case "dispensed", "cancelled":
		return PharmacyOrder{}, fmt.Errorf("order is terminal")
	default:
		return PharmacyOrder{}, fmt.Errorf("unknown order status")
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return PharmacyOrder{}, err
	}
	defer tx.Rollback(ctx)

	err = tx.QueryRow(ctx, `
		UPDATE pharmacy_orders
		SET status = $4,
		    dispensed_at = CASE WHEN $4 = 'dispensed' THEN COALESCE(dispensed_at, now()) ELSE dispensed_at END,
		    pharmacist_note = COALESCE($5, pharmacist_note),
		    updated_at = now()
		WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3
		RETURNING id, tenant_id, hospital_id, patient_id, encounter_id, service_catalog_id,
			drug_code, drug_name, dose, route, frequency, quantity_ordered::float8, unit, status,
			ordered_at, dispensed_at, pharmacist_note, created_at, updated_at`,
		orderID, tenantID, hospitalID, newStatus, pharmacistNote,
	).Scan(
		&o.ID, &o.TenantID, &o.HospitalID, &o.PatientID, &o.EncounterID, &o.ServiceCatalogID,
		&o.DrugCode, &o.DrugName, &o.Dose, &o.Route, &o.Frequency, &o.QuantityOrdered, &o.Unit, &o.Status,
		&o.OrderedAt, &o.DispensedAt, &o.PharmacistNote, &o.CreatedAt, &o.UpdatedAt,
	)
	if err != nil {
		return PharmacyOrder{}, err
	}

	if newStatus == "dispensed" && o.ServiceCatalogID != nil {
		dec := int(math.Ceil(o.QuantityOrdered))
		if dec < 1 {
			dec = 1
		}
		_, err = tx.Exec(ctx, `
			UPDATE service_catalog
			SET stock_on_hand = GREATEST(0, stock_on_hand - $3)
			WHERE id = $1 AND hospital_id = $2`,
			*o.ServiceCatalogID, hospitalID, dec)
		if err != nil {
			return PharmacyOrder{}, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return PharmacyOrder{}, err
	}
	return o, nil
}
