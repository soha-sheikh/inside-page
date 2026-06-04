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

// PatientBill is an invoice header.
type PatientBill struct {
	ID             uuid.UUID  `json:"id"`
	TenantID       uuid.UUID  `json:"tenant_id"`
	HospitalID     uuid.UUID  `json:"hospital_id"`
	PatientID      uuid.UUID  `json:"patient_id"`
	EncounterID    *uuid.UUID `json:"encounter_id,omitempty"`
	BillNo         string     `json:"bill_no"`
	Status         string     `json:"status"`
	SubtotalCents  int        `json:"subtotal_cents"`
	TaxCents       int        `json:"tax_cents"`
	TotalCents     int        `json:"total_cents"`
	IssuedAt       *time.Time `json:"issued_at,omitempty"`
	PaidAt         *time.Time `json:"paid_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

// PatientBillLine is one charge line on a bill.
type PatientBillLine struct {
	ID                 uuid.UUID  `json:"id"`
	BillID             uuid.UUID  `json:"bill_id"`
	LineNo             int        `json:"line_no"`
	Description        string     `json:"description"`
	Quantity           float64    `json:"quantity"`
	UnitPriceCents     int        `json:"unit_price_cents"`
	LineTotalCents     int        `json:"line_total_cents"`
	ServiceCatalogID   *uuid.UUID `json:"service_catalog_id,omitempty"`
}

// BillPayment records cash (or future gateway) settlement.
type BillPayment struct {
	ID           uuid.UUID `json:"id"`
	BillID       uuid.UUID `json:"bill_id"`
	Method       string    `json:"method"`
	AmountCents  int       `json:"amount_cents"`
	Note         *string   `json:"note,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

// BillLineInput describes one line when creating a draft bill.
type BillLineInput struct {
	ServiceCatalogID *uuid.UUID `json:"service_catalog_id"`
	Description      string     `json:"description"`
	Quantity         float64    `json:"quantity"`
	UnitPriceCents   int        `json:"unit_price_cents"`
}

// BillDocument is a printable / UI-friendly view of a bill with context.
type BillDocument struct {
	Bill                 PatientBill       `json:"bill"`
	Lines                []PatientBillLine `json:"lines"`
	Payments             []BillPayment     `json:"payments"`
	PatientDisplayName   string            `json:"patient_display_name"`
	HospitalName         string            `json:"hospital_name"`
	ChainName            string            `json:"chain_name"`
	AmountPaidCents      int               `json:"amount_paid_cents"`
	BalanceDueCents      int               `json:"balance_due_cents"`
}

func newBillNo() string {
	return "BILL-" + strings.ReplaceAll(uuid.NewString(), "-", "")[:12]
}

// ListPatientBills returns invoice headers for a patient, newest activity first.
func (s *PlatformStore) ListPatientBills(ctx context.Context, tenantID, hospitalID, patientID uuid.UUID) ([]PatientBill, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return nil, err
	}
	if err := s.patientInHospital(ctx, tenantID, hospitalID, patientID); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, tenant_id, hospital_id, patient_id, encounter_id, bill_no, status,
		       subtotal_cents, tax_cents, total_cents, issued_at, paid_at, created_at
		FROM patient_bills
		WHERE tenant_id = $1 AND hospital_id = $2 AND patient_id = $3
		ORDER BY COALESCE(issued_at, created_at) DESC, created_at DESC`,
		tenantID, hospitalID, patientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PatientBill
	for rows.Next() {
		var b PatientBill
		if err := rows.Scan(&b.ID, &b.TenantID, &b.HospitalID, &b.PatientID, &b.EncounterID, &b.BillNo, &b.Status,
			&b.SubtotalCents, &b.TaxCents, &b.TotalCents, &b.IssuedAt, &b.PaidAt, &b.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func lineTotalCents(unit int, qty float64) int {
	if qty <= 0 {
		qty = 1
	}
	v := float64(unit) * qty
	return int(v + 0.5)
}

// CreateDraftBill inserts a draft bill with lines and computed totals.
func (s *PlatformStore) CreateDraftBill(ctx context.Context, tenantID, hospitalID, patientID uuid.UUID, encounterID *uuid.UUID, lines []BillLineInput) (PatientBill, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return PatientBill{}, err
	}
	if err := s.patientInHospital(ctx, tenantID, hospitalID, patientID); err != nil {
		return PatientBill{}, err
	}
	if encounterID != nil {
		e, err := s.GetEncounter(ctx, tenantID, hospitalID, *encounterID)
		if err != nil {
			return PatientBill{}, err
		}
		if e.PatientID != patientID {
			return PatientBill{}, fmt.Errorf("encounter does not belong to this patient")
		}
	}
	if len(lines) == 0 {
		return PatientBill{}, fmt.Errorf("at least one bill line is required")
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return PatientBill{}, err
	}
	defer tx.Rollback(ctx)

	billNo := newBillNo()
	var b PatientBill
	err = tx.QueryRow(ctx, `
		INSERT INTO patient_bills (tenant_id, hospital_id, patient_id, encounter_id, bill_no, status, subtotal_cents, tax_cents, total_cents)
		VALUES ($1, $2, $3, $4, $5, 'draft', 0, 0, 0)
		RETURNING id, tenant_id, hospital_id, patient_id, encounter_id, bill_no, status, subtotal_cents, tax_cents, total_cents, issued_at, paid_at, created_at`,
		tenantID, hospitalID, patientID, encounterID, billNo,
	).Scan(&b.ID, &b.TenantID, &b.HospitalID, &b.PatientID, &b.EncounterID, &b.BillNo, &b.Status, &b.SubtotalCents, &b.TaxCents, &b.TotalCents, &b.IssuedAt, &b.PaidAt, &b.CreatedAt)
	if err != nil {
		return PatientBill{}, err
	}

	subtotal := 0
	for i, ln := range lines {
		lineNo := i + 1
		desc := strings.TrimSpace(ln.Description)
		unit := ln.UnitPriceCents
		qty := ln.Quantity
		if qty <= 0 {
			qty = 1
		}
		var catID *uuid.UUID
		if ln.ServiceCatalogID != nil {
			name, price, err := s.serviceCatalogRow(ctx, hospitalID, *ln.ServiceCatalogID)
			if err != nil {
				return PatientBill{}, err
			}
			desc = name
			unit = price
			c := *ln.ServiceCatalogID
			catID = &c
		}
		if desc == "" {
			return PatientBill{}, fmt.Errorf("line %d: description or service_catalog_id required", lineNo)
		}
		if unit < 0 {
			return PatientBill{}, fmt.Errorf("line %d: invalid unit price", lineNo)
		}
		lt := lineTotalCents(unit, qty)
		subtotal += lt
		_, err = tx.Exec(ctx, `
			INSERT INTO patient_bill_lines (bill_id, line_no, description, quantity, unit_price_cents, line_total_cents, service_catalog_id)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			b.ID, lineNo, desc, qty, unit, lt, catID)
		if err != nil {
			return PatientBill{}, err
		}
	}

	tax := 0
	total := subtotal + tax
	_, err = tx.Exec(ctx, `
		UPDATE patient_bills SET subtotal_cents = $2, tax_cents = $3, total_cents = $4, updated_at = now() WHERE id = $1`,
		b.ID, subtotal, tax, total)
	if err != nil {
		return PatientBill{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return PatientBill{}, err
	}
	b.SubtotalCents = subtotal
	b.TaxCents = tax
	b.TotalCents = total
	return b, nil
}

// IssueBill moves draft -> issued.
func (s *PlatformStore) IssueBill(ctx context.Context, tenantID, hospitalID, billID uuid.UUID) error {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return err
	}
	ct, err := s.pool.Exec(ctx, `
		UPDATE patient_bills
		SET status = 'issued', issued_at = now(), updated_at = now()
		WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3 AND status = 'draft'`,
		billID, tenantID, hospitalID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		var st string
		err := s.pool.QueryRow(ctx, `SELECT status FROM patient_bills WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3`, billID, tenantID, hospitalID).Scan(&st)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrBillNotFound
		}
		if err != nil {
			return err
		}
		_ = st
		return ErrInvalidBillState
	}
	return nil
}

// RecordCashPayment appends a cash payment; marks bill paid when cumulative amount reaches total.
func (s *PlatformStore) RecordCashPayment(ctx context.Context, tenantID, hospitalID, billID uuid.UUID, amountCents int, note *string) error {
	if amountCents <= 0 {
		return fmt.Errorf("amount_cents must be positive")
	}
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var status string
	var total int
	err = tx.QueryRow(ctx, `
		SELECT status, total_cents FROM patient_bills
		WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3 FOR UPDATE`,
		billID, tenantID, hospitalID,
	).Scan(&status, &total)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrBillNotFound
		}
		return err
	}
	if status != "issued" && status != "paid" {
		return ErrInvalidBillState
	}
	if status == "paid" {
		return fmt.Errorf("bill already fully paid")
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO bill_payments (bill_id, method, amount_cents, note)
		VALUES ($1, 'cash', $2, $3)`,
		billID, amountCents, note)
	if err != nil {
		return err
	}

	var paid int
	err = tx.QueryRow(ctx, `SELECT COALESCE(SUM(amount_cents), 0) FROM bill_payments WHERE bill_id = $1`, billID).Scan(&paid)
	if err != nil {
		return err
	}
	if paid >= total {
		_, err = tx.Exec(ctx, `
			UPDATE patient_bills SET status = 'paid', paid_at = now(), updated_at = now() WHERE id = $1`,
			billID)
	} else {
		_, err = tx.Exec(ctx, `UPDATE patient_bills SET updated_at = now() WHERE id = $1`, billID)
	}
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// RecordPaymentFromIntent records a gateway settlement linked to payment_intents (idempotent per intent).
func (s *PlatformStore) RecordPaymentFromIntent(ctx context.Context, tenantID, hospitalID, billID, paymentIntentID uuid.UUID, method string, amountCents int, note *string) error {
	if amountCents <= 0 {
		return fmt.Errorf("amount_cents must be positive")
	}
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var exists bool
	err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM bill_payments WHERE payment_intent_id = $1)`, paymentIntentID).Scan(&exists)
	if err != nil {
		return err
	}
	if exists {
		return tx.Commit(ctx)
	}

	var status string
	var total int
	err = tx.QueryRow(ctx, `
		SELECT status, total_cents FROM patient_bills
		WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3 FOR UPDATE`,
		billID, tenantID, hospitalID,
	).Scan(&status, &total)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrBillNotFound
		}
		return err
	}
	if status != "issued" && status != "paid" {
		return ErrInvalidBillState
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO bill_payments (bill_id, method, amount_cents, note, payment_intent_id)
		VALUES ($1, $2, $3, $4, $5)`,
		billID, method, amountCents, note, paymentIntentID)
	if err != nil {
		return err
	}

	var paid int
	err = tx.QueryRow(ctx, `SELECT COALESCE(SUM(amount_cents), 0) FROM bill_payments WHERE bill_id = $1`, billID).Scan(&paid)
	if err != nil {
		return err
	}
	if paid >= total {
		_, err = tx.Exec(ctx, `
			UPDATE patient_bills SET status = 'paid', paid_at = now(), updated_at = now() WHERE id = $1`,
			billID)
	} else {
		_, err = tx.Exec(ctx, `UPDATE patient_bills SET updated_at = now() WHERE id = $1`, billID)
	}
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// GetBillDocument returns bill, lines, payments, and display labels for demo / print.
func (s *PlatformStore) GetBillDocument(ctx context.Context, tenantID, hospitalID, billID uuid.UUID) (BillDocument, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return BillDocument{}, err
	}
	var doc BillDocument
	var patientName, hospName, chainName string
	err := s.pool.QueryRow(ctx, `
		SELECT b.id, b.tenant_id, b.hospital_id, b.patient_id, b.encounter_id, b.bill_no, b.status,
		       b.subtotal_cents, b.tax_cents, b.total_cents, b.issued_at, b.paid_at, b.created_at,
		       p.display_name, h.name, hc.name
		FROM patient_bills b
		JOIN patients p ON p.id = b.patient_id AND p.deleted_at IS NULL
		JOIN hospitals h ON h.id = b.hospital_id
		JOIN hospital_chains hc ON hc.id = h.chain_id
		WHERE b.id = $1 AND b.tenant_id = $2 AND b.hospital_id = $3`,
		billID, tenantID, hospitalID,
	).Scan(
		&doc.Bill.ID, &doc.Bill.TenantID, &doc.Bill.HospitalID, &doc.Bill.PatientID, &doc.Bill.EncounterID, &doc.Bill.BillNo, &doc.Bill.Status,
		&doc.Bill.SubtotalCents, &doc.Bill.TaxCents, &doc.Bill.TotalCents, &doc.Bill.IssuedAt, &doc.Bill.PaidAt, &doc.Bill.CreatedAt,
		&patientName, &hospName, &chainName,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return BillDocument{}, ErrBillNotFound
	}
	if err != nil {
		return BillDocument{}, err
	}
	doc.PatientDisplayName = patientName
	doc.HospitalName = hospName
	doc.ChainName = chainName

	rows, err := s.pool.Query(ctx, `
		SELECT id, bill_id, line_no, description, quantity::float8, unit_price_cents, line_total_cents, service_catalog_id
		FROM patient_bill_lines WHERE bill_id = $1 ORDER BY line_no`, billID)
	if err != nil {
		return BillDocument{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var ln PatientBillLine
		if err := rows.Scan(&ln.ID, &ln.BillID, &ln.LineNo, &ln.Description, &ln.Quantity, &ln.UnitPriceCents, &ln.LineTotalCents, &ln.ServiceCatalogID); err != nil {
			return BillDocument{}, err
		}
		doc.Lines = append(doc.Lines, ln)
	}
	if err := rows.Err(); err != nil {
		return BillDocument{}, err
	}

	payRows, err := s.pool.Query(ctx, `
		SELECT id, bill_id, method, amount_cents, note, created_at
		FROM bill_payments WHERE bill_id = $1 ORDER BY created_at`, billID)
	if err != nil {
		return BillDocument{}, err
	}
	defer payRows.Close()
	for payRows.Next() {
		var p BillPayment
		if err := payRows.Scan(&p.ID, &p.BillID, &p.Method, &p.AmountCents, &p.Note, &p.CreatedAt); err != nil {
			return BillDocument{}, err
		}
		doc.Payments = append(doc.Payments, p)
		doc.AmountPaidCents += p.AmountCents
	}
	if err := payRows.Err(); err != nil {
		return BillDocument{}, err
	}
	doc.BalanceDueCents = doc.Bill.TotalCents - doc.AmountPaidCents
	if doc.BalanceDueCents < 0 {
		doc.BalanceDueCents = 0
	}
	return doc, nil
}
