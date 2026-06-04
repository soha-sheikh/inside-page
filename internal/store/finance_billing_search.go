package store

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
)

type HisBillingSearchRequest struct {
	Source      string // his1|his2|both (default both)
	Phone       string
	PatientName string
	MRN         string
	InvoiceNo   string
	BillNo      string
	FromDate    *time.Time
	ToDate      *time.Time
	Limit       int
	Offset      int
}

type HisBillingSearchResult struct {
	Source         string
	RowID          int64
	TenantID       uuid.UUID
	HospitalID     uuid.UUID
	InvoiceNo      *string
	BillNo         *string
	Date           *time.Time
	PatientName    *string
	PhoneNorm      *string
	MRN             *string
	GrossAmount    *string
	NetAmount      *string
	PatientPayable *string
}

func normalizeDigits(s string) string {
	s = strings.TrimSpace(s)
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func normalizeMrn(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	// Keep alnum; HIS2 mrn_norm removes other chars.
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if (r >= '0' && r <= '9') || (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func prefixLower(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	return strings.ToLower(s) + "%"
}

func (s *PlatformStore) SearchHisBillingExports(ctx context.Context, tenantID, hospitalID uuid.UUID, req HisBillingSearchRequest) ([]HisBillingSearchResult, error) {
	if req.Limit <= 0 {
		req.Limit = 50
	}
	if req.Limit > 200 {
		req.Limit = 200
	}
	if req.Offset < 0 {
		req.Offset = 0
	}

	src := strings.TrimSpace(strings.ToLower(req.Source))
	includeHis1 := src == "" || src == "both" || src == "his1"
	includeHis2 := src == "" || src == "both" || src == "his2"

	phoneNorm := normalizeDigits(req.Phone)
	mrnNorm := normalizeMrn(req.MRN)
	patientNamePrefix := prefixLower(req.PatientName)

	// For HIS grouping keys, interpret "invoice_no" and "bill_no" interchangeably (ERP variants).
	// - HIS1 uses invoice_no
	// - HIS2 uses bill_no
	his1Invoice := strings.TrimSpace(req.InvoiceNo)
	if his1Invoice == "" {
		his1Invoice = strings.TrimSpace(req.BillNo)
	}
	his2Bill := strings.TrimSpace(req.BillNo)
	if his2Bill == "" {
		his2Bill = strings.TrimSpace(req.InvoiceNo)
	}

	fetchLimit := req.Limit * 2
	if fetchLimit < req.Limit {
		fetchLimit = req.Limit
	}
	if fetchLimit > 200 {
		fetchLimit = 200
	}

	var all []HisBillingSearchResult

	if includeHis1 {
		res1, err := s.searchHis1(ctx, tenantID, hospitalID, his1Invoice, mrnNorm, phoneNorm, patientNamePrefix, req.FromDate, req.ToDate, fetchLimit)
		if err != nil {
			return nil, err
		}
		all = append(all, res1...)
	}
	if includeHis2 {
		res2, err := s.searchHis2(ctx, tenantID, hospitalID, his2Bill, mrnNorm, phoneNorm, patientNamePrefix, req.FromDate, req.ToDate, fetchLimit)
		if err != nil {
			return nil, err
		}
		all = append(all, res2...)
	}

	sort.Slice(all, func(i, j int) bool {
		di, dj := all[i].Date, all[j].Date
		if di == nil && dj == nil {
			return all[i].RowID > all[j].RowID
		}
		if di == nil {
			return false
		}
		if dj == nil {
			return true
		}
		if di.Equal(*dj) {
			return all[i].RowID > all[j].RowID
		}
		return di.After(*dj)
	})

	start := req.Offset
	if start > len(all) {
		return []HisBillingSearchResult{}, nil
	}
	end := start + req.Limit
	if end > len(all) {
		end = len(all)
	}
	return all[start:end], nil
}

func (s *PlatformStore) searchHis1(
	ctx context.Context,
	tenantID, hospitalID uuid.UUID,
	invoiceNo, mrn, phoneNorm, patientNamePrefix string,
	fromDate, toDate *time.Time,
	limit int,
) ([]HisBillingSearchResult, error) {
	conds := []string{"tenant_id = $1", "hospital_id = $2"}
	args := []any{tenantID, hospitalID}
	argN := 3

	if phoneNorm != "" {
		conds = append(conds, fmt.Sprintf("phone_norm = $%d", argN))
		args = append(args, phoneNorm)
		argN++
	}
	if patientNamePrefix != "" {
		conds = append(conds, fmt.Sprintf("patient_name_norm LIKE $%d", argN))
		args = append(args, patientNamePrefix)
		argN++
	}
	if invoiceNo != "" {
		conds = append(conds, fmt.Sprintf("invoice_no = $%d", argN))
		args = append(args, invoiceNo)
		argN++
	}
	// HIS1: MRN approximation: registration_no
	if mrn != "" {
		conds = append(conds, fmt.Sprintf("registration_no = $%d", argN))
		args = append(args, mrn)
		argN++
	}
	if fromDate != nil {
		conds = append(conds, fmt.Sprintf("invoice_date >= $%d", argN))
		args = append(args, *fromDate)
		argN++
	}
	if toDate != nil {
		conds = append(conds, fmt.Sprintf("invoice_date <= $%d", argN))
		args = append(args, *toDate)
		argN++
	}

	query := fmt.Sprintf(`
		SELECT
			id,
			invoice_no,
			invoice_date,
			patient_name,
			phone_norm,
			registration_no,
			gross_amount::text,
			net_amount::text,
			patient_payable::text
		FROM his1_billing_export_rows
		WHERE %s
		ORDER BY invoice_date DESC NULLS LAST, id DESC
		LIMIT $%d`, strings.Join(conds, " AND "), argN)
	args = append(args, limit)

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []HisBillingSearchResult
	for rows.Next() {
		var (
			rowID        int64
			invNo        sql.NullString
			docDate      sql.NullTime
			pName        sql.NullString
			phoneN       sql.NullString
			regNo        sql.NullString
			gross        sql.NullString
			net          sql.NullString
			payable      sql.NullString
		)
		if err := rows.Scan(&rowID, &invNo, &docDate, &pName, &phoneN, &regNo, &gross, &net, &payable); err != nil {
			return nil, err
		}
		var datePtr *time.Time
		if docDate.Valid {
			t := docDate.Time
			datePtr = &t
		}
		var invPtr *string
		if invNo.Valid {
			v := invNo.String
			invPtr = &v
		}
		var pPtr *string
		if pName.Valid {
			v := pName.String
			pPtr = &v
		}
		var phonePtr *string
		if phoneN.Valid {
			v := phoneN.String
			phonePtr = &v
		}
		var mrnPtr *string
		if regNo.Valid {
			v := regNo.String
			mrnPtr = &v
		}
		var grossPtr *string
		if gross.Valid {
			v := gross.String
			grossPtr = &v
		}
		var netPtr *string
		if net.Valid {
			v := net.String
			netPtr = &v
		}
		var payPtr *string
		if payable.Valid {
			v := payable.String
			payPtr = &v
		}

		out = append(out, HisBillingSearchResult{
			Source:          "his1",
			RowID:           rowID,
			TenantID:        tenantID,
			HospitalID:      hospitalID,
			InvoiceNo:       invPtr,
			Date:            datePtr,
			PatientName:     pPtr,
			PhoneNorm:       phonePtr,
			MRN:             mrnPtr,
			GrossAmount:     grossPtr,
			NetAmount:       netPtr,
			PatientPayable:  payPtr,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *PlatformStore) searchHis2(
	ctx context.Context,
	tenantID, hospitalID uuid.UUID,
	billNo, mrn, phoneNorm, patientNamePrefix string,
	fromDate, toDate *time.Time,
	limit int,
) ([]HisBillingSearchResult, error) {
	conds := []string{"tenant_id = $1", "hospital_id = $2"}
	args := []any{tenantID, hospitalID}
	argN := 3

	if phoneNorm != "" {
		conds = append(conds, fmt.Sprintf("phone_norm = $%d", argN))
		args = append(args, phoneNorm)
		argN++
	}
	if patientNamePrefix != "" {
		conds = append(conds, fmt.Sprintf("patient_name_norm LIKE $%d", argN))
		args = append(args, patientNamePrefix)
		argN++
	}
	if billNo != "" {
		conds = append(conds, fmt.Sprintf("bill_no = $%d", argN))
		args = append(args, billNo)
		argN++
	}
	if mrn != "" {
		conds = append(conds, fmt.Sprintf("mrn_norm = $%d", argN))
		args = append(args, mrn)
		argN++
	}
	if fromDate != nil {
		conds = append(conds, fmt.Sprintf("posted_date >= $%d", argN))
		args = append(args, *fromDate)
		argN++
	}
	if toDate != nil {
		conds = append(conds, fmt.Sprintf("posted_date <= $%d", argN))
		args = append(args, *toDate)
		argN++
	}

	query := fmt.Sprintf(`
		SELECT
			id,
			bill_no,
			posted_date,
			patient_name,
			phone_norm,
			mrn_norm,
			gross_amount::text,
			net_amt_w_taxes::text,
			patient_amt_wo_taxes::text
		FROM his2_billing_export_rows
		WHERE %s
		ORDER BY posted_date DESC NULLS LAST, id DESC
		LIMIT $%d`, strings.Join(conds, " AND "), argN)
	args = append(args, limit)

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []HisBillingSearchResult
	for rows.Next() {
		var (
			rowID        int64
			bNo          sql.NullString
			docDate      sql.NullTime
			pName        sql.NullString
			phoneN       sql.NullString
			mrnN         sql.NullString
			gross        sql.NullString
			net          sql.NullString
			payable      sql.NullString
		)
		if err := rows.Scan(&rowID, &bNo, &docDate, &pName, &phoneN, &mrnN, &gross, &net, &payable); err != nil {
			return nil, err
		}
		var datePtr *time.Time
		if docDate.Valid {
			t := docDate.Time
			datePtr = &t
		}
		var billPtr *string
		if bNo.Valid {
			v := bNo.String
			billPtr = &v
		}
		var pPtr *string
		if pName.Valid {
			v := pName.String
			pPtr = &v
		}
		var phonePtr *string
		if phoneN.Valid {
			v := phoneN.String
			phonePtr = &v
		}
		var mrnPtr *string
		if mrnN.Valid {
			v := mrnN.String
			mrnPtr = &v
		}
		var grossPtr *string
		if gross.Valid {
			v := gross.String
			grossPtr = &v
		}
		var netPtr *string
		if net.Valid {
			v := net.String
			netPtr = &v
		}
		var payPtr *string
		if payable.Valid {
			v := payable.String
			payPtr = &v
		}

		out = append(out, HisBillingSearchResult{
			Source:          "his2",
			RowID:           rowID,
			TenantID:        tenantID,
			HospitalID:      hospitalID,
			BillNo:         billPtr,
			Date:            datePtr,
			PatientName:     pPtr,
			PhoneNorm:       phonePtr,
			MRN:             mrnPtr,
			GrossAmount:     grossPtr,
			NetAmount:       netPtr,
			PatientPayable:  payPtr,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

