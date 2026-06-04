package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// LabOrder is a lab requisition with optional result text.
type LabOrder struct {
	ID                 uuid.UUID  `json:"id"`
	TenantID           uuid.UUID  `json:"tenant_id"`
	HospitalID         uuid.UUID  `json:"hospital_id"`
	PatientID          uuid.UUID  `json:"patient_id"`
	EncounterID        *uuid.UUID `json:"encounter_id,omitempty"`
	ServiceCatalogID   *uuid.UUID `json:"service_catalog_id,omitempty"`
	TestCode           string     `json:"test_code"`
	TestName           string     `json:"test_name"`
	Status             string     `json:"status"`
	ResultText         *string    `json:"result_text,omitempty"`
	OrderedAt          time.Time  `json:"ordered_at"`
	CompletedAt        *time.Time `json:"completed_at,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
}

// CreateLabOrder places a lab order (optionally linked to an encounter).
// When serviceCatalogID is set, test_code and test_name are taken from the catalog (kind must be lab).
func (s *PlatformStore) CreateLabOrder(ctx context.Context, tenantID, hospitalID, patientID uuid.UUID, encounterID, serviceCatalogID *uuid.UUID, testCode, testName string) (LabOrder, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return LabOrder{}, err
	}
	if err := s.patientInHospital(ctx, tenantID, hospitalID, patientID); err != nil {
		return LabOrder{}, err
	}
	if encounterID != nil {
		e, err := s.GetEncounter(ctx, tenantID, hospitalID, *encounterID)
		if err != nil {
			return LabOrder{}, err
		}
		if e.PatientID != patientID {
			return LabOrder{}, fmt.Errorf("encounter does not belong to this patient")
		}
	}
	var catID *uuid.UUID
	if serviceCatalogID != nil {
		it, err := s.GetServiceCatalogItem(ctx, tenantID, hospitalID, *serviceCatalogID)
		if err != nil {
			return LabOrder{}, err
		}
		if it.CatalogKind != "lab" {
			return LabOrder{}, fmt.Errorf("service_catalog_id must reference a laboratory catalog item")
		}
		testCode = it.Code
		testName = it.Name
		c := *serviceCatalogID
		catID = &c
	} else {
		testCode = strings.TrimSpace(testCode)
		testName = strings.TrimSpace(testName)
		if testCode == "" || testName == "" {
			return LabOrder{}, fmt.Errorf("test_code and test_name are required unless service_catalog_id is set")
		}
	}
	var o LabOrder
	err := s.pool.QueryRow(ctx, `
		INSERT INTO lab_orders (tenant_id, hospital_id, patient_id, encounter_id, service_catalog_id, test_code, test_name)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, tenant_id, hospital_id, patient_id, encounter_id, service_catalog_id, test_code, test_name, status, result_text, ordered_at, completed_at, created_at`,
		tenantID, hospitalID, patientID, encounterID, catID, testCode, testName,
	).Scan(&o.ID, &o.TenantID, &o.HospitalID, &o.PatientID, &o.EncounterID, &o.ServiceCatalogID, &o.TestCode, &o.TestName, &o.Status, &o.ResultText, &o.OrderedAt, &o.CompletedAt, &o.CreatedAt)
	return o, err
}

// ListLabOrders lists lab orders for a patient at a hospital.
func (s *PlatformStore) ListLabOrders(ctx context.Context, tenantID, hospitalID, patientID uuid.UUID) ([]LabOrder, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return nil, err
	}
	if err := s.patientInHospital(ctx, tenantID, hospitalID, patientID); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, tenant_id, hospital_id, patient_id, encounter_id, service_catalog_id, test_code, test_name, status, result_text, ordered_at, completed_at, created_at
		FROM lab_orders
		WHERE tenant_id = $1 AND hospital_id = $2 AND patient_id = $3
		ORDER BY ordered_at DESC`,
		tenantID, hospitalID, patientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LabOrder
	for rows.Next() {
		var o LabOrder
		if err := rows.Scan(&o.ID, &o.TenantID, &o.HospitalID, &o.PatientID, &o.EncounterID, &o.ServiceCatalogID, &o.TestCode, &o.TestName, &o.Status, &o.ResultText, &o.OrderedAt, &o.CompletedAt, &o.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// GetLabOrder returns one lab order scoped to tenant+hospital.
func (s *PlatformStore) GetLabOrder(ctx context.Context, tenantID, hospitalID, labOrderID uuid.UUID) (LabOrder, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return LabOrder{}, err
	}
	var o LabOrder
	err := s.pool.QueryRow(ctx, `
		SELECT id, tenant_id, hospital_id, patient_id, encounter_id, service_catalog_id, test_code, test_name, status, result_text, ordered_at, completed_at, created_at
		FROM lab_orders
		WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3`,
		labOrderID, tenantID, hospitalID,
	).Scan(&o.ID, &o.TenantID, &o.HospitalID, &o.PatientID, &o.EncounterID, &o.ServiceCatalogID, &o.TestCode, &o.TestName, &o.Status, &o.ResultText, &o.OrderedAt, &o.CompletedAt, &o.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return LabOrder{}, ErrLabOrderNotFound
	}
	return o, err
}

// CompleteLabOrder records result text and marks the order completed.
func (s *PlatformStore) CompleteLabOrder(ctx context.Context, tenantID, hospitalID, labOrderID uuid.UUID, resultText string) error {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var catID *uuid.UUID
	err = tx.QueryRow(ctx, `
		SELECT service_catalog_id FROM lab_orders
		WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3 FOR UPDATE`,
		labOrderID, tenantID, hospitalID,
	).Scan(&catID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrLabOrderNotFound
	}
	if err != nil {
		return err
	}

	ct, err := tx.Exec(ctx, `
		UPDATE lab_orders
		SET status = 'completed',
		    result_text = $4,
		    completed_at = now(),
		    updated_at = now()
		WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3 AND status = 'ordered'`,
		labOrderID, tenantID, hospitalID, resultText)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrLabOrderNotFound
	}

	if catID != nil {
		_, err = tx.Exec(ctx, `
			UPDATE service_catalog
			SET stock_on_hand = GREATEST(0, stock_on_hand - 1)
			WHERE id = $1 AND hospital_id = $2`,
			*catID, hospitalID)
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
