package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"ipd/internal/emrpatient"
)

var ErrImportBatchNotFound = errors.New("import batch not found")

// ImportPatientsFromEMR runs a synchronous import in one transaction.
func (s *PlatformStore) ImportPatientsFromEMR(ctx context.Context, tenantID, hospitalID uuid.UUID, filename string, rows []emrpatient.Row, parseErrs int) (ImportBatchResult, error) {
	chainID, err := s.HospitalForTenant(ctx, hospitalID, tenantID)
	if err != nil {
		return ImportBatchResult{}, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return ImportBatchResult{}, err
	}
	defer tx.Rollback(ctx)

	var batchID uuid.UUID
	err = tx.QueryRow(ctx, `
		INSERT INTO patient_import_batches (tenant_id, hospital_id, original_filename, status, row_total, parse_errors, started_at)
		VALUES ($1, $2, $3, 'processing', $4, $5, now())
		RETURNING id`,
		tenantID, hospitalID, filename, len(rows), parseErrs,
	).Scan(&batchID)
	if err != nil {
		return ImportBatchResult{}, err
	}

	inserted, skipped, failed, errMsgs := importPatientRowsTx(ctx, tx, tenantID, hospitalID, chainID, batchID, rows)

	_, err = tx.Exec(ctx, `
		UPDATE patient_import_batches
		SET status = 'completed', row_inserted = $2, row_skipped = $3, row_failed = $4,
		    parse_errors = $5, error_summary = $6, completed_at = now()
		WHERE id = $1`,
		batchID, inserted, skipped, failed, parseErrs, summarizeErrors(errMsgs),
	)
	if err != nil {
		return ImportBatchResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return ImportBatchResult{}, err
	}
	return ImportBatchResult{
		BatchID:       batchID,
		RowTotal:      len(rows),
		RowInserted:   inserted,
		RowSkipped:    skipped,
		RowFailed:     failed,
		ParseErrors:   parseErrs,
		ErrorMessages: errMsgs,
	}, nil
}

// CreatePendingImportBatch inserts a batch row in pending state (for async processing).
func (s *PlatformStore) CreatePendingImportBatch(ctx context.Context, tenantID, hospitalID uuid.UUID, filename string, rowCount, parseErrs int) (uuid.UUID, error) {
	var id uuid.UUID
	err := s.pool.QueryRow(ctx, `
		INSERT INTO patient_import_batches (tenant_id, hospital_id, original_filename, status, row_total, parse_errors)
		VALUES ($1, $2, $3, 'pending', $4, $5)
		RETURNING id`,
		tenantID, hospitalID, filename, rowCount, parseErrs,
	).Scan(&id)
	return id, err
}

// ExecuteImportBatch claims a pending batch, imports rows in one transaction, then marks completed or failed.
func (s *PlatformStore) ExecuteImportBatch(ctx context.Context, batchID uuid.UUID, rows []emrpatient.Row, parseErrs int) error {
	ct, err := s.pool.Exec(ctx, `
		UPDATE patient_import_batches
		SET status = 'processing', started_at = COALESCE(started_at, now())
		WHERE id = $1 AND status = 'pending'`, batchID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return fmt.Errorf("import batch not pending or not found: %s", batchID)
	}

	var tenantID, hospitalID uuid.UUID
	err = s.pool.QueryRow(ctx, `
		SELECT tenant_id, hospital_id FROM patient_import_batches WHERE id = $1`, batchID,
	).Scan(&tenantID, &hospitalID)
	if err != nil {
		return err
	}

	chainID, err := s.HospitalForTenant(ctx, hospitalID, tenantID)
	if err != nil {
		msg := err.Error()
		if len(msg) > 2000 {
			msg = msg[:2000]
		}
		_, _ = s.pool.Exec(ctx, `
			UPDATE patient_import_batches
			SET status = 'failed', completed_at = now(), error_summary = $2
			WHERE id = $1`, batchID, msg)
		return err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		_, _ = s.pool.Exec(ctx, `
			UPDATE patient_import_batches SET status = 'failed', completed_at = now(), error_summary = 'begin tx failed'
			WHERE id = $1`, batchID)
		return err
	}
	defer tx.Rollback(ctx)

	inserted, skipped, failed, errMsgs := importPatientRowsTx(ctx, tx, tenantID, hospitalID, chainID, batchID, rows)

	_, err = tx.Exec(ctx, `
		UPDATE patient_import_batches
		SET status = 'completed', row_inserted = $2, row_skipped = $3, row_failed = $4,
		    parse_errors = $5, error_summary = $6, completed_at = now()
		WHERE id = $1`,
		batchID, inserted, skipped, failed, parseErrs, summarizeErrors(errMsgs),
	)
	if err != nil {
		_, _ = s.pool.Exec(ctx, `
			UPDATE patient_import_batches SET status = 'failed', completed_at = now(), error_summary = $2
			WHERE id = $1`, batchID, err.Error()[:min(2000, len(err.Error()))])
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		_, _ = s.pool.Exec(ctx, `
			UPDATE patient_import_batches SET status = 'failed', completed_at = now(), error_summary = $2
			WHERE id = $1`, batchID, err.Error()[:min(2000, len(err.Error()))])
		return err
	}
	return nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func importPatientRowsTx(ctx context.Context, tx pgx.Tx, tenantID, hospitalID, chainID, batchID uuid.UUID, rows []emrpatient.Row) (inserted, skipped, failed int, errMsgs []string) {
	for _, r := range rows {
		if r.RegistrationNo == "" {
			failed++
			if len(errMsgs) < 20 {
				errMsgs = append(errMsgs, fmt.Sprintf("line %d: missing RegistrationNo", r.Line))
			}
			continue
		}
		var exists bool
		_ = tx.QueryRow(ctx, `
			SELECT EXISTS(SELECT 1 FROM patients
				WHERE hospital_id = $1 AND external_registration_no = $2 AND deleted_at IS NULL)`,
			hospitalID, r.RegistrationNo,
		).Scan(&exists)
		if exists {
			skipped++
			continue
		}
		var phone *string
		if r.MobileNo != "" {
			p := r.MobileNo
			phone = &p
		}
		var dob any
		if r.DateOfBirth != nil {
			dob = *r.DateOfBirth
		}
		var g *string
		if r.Gender != "" {
			g = &r.Gender
		}
		var enc any
		if r.EncodedDate != nil {
			enc = *r.EncodedDate
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO patients (
				tenant_id, hospital_id, chain_id, import_batch_id,
				external_registration_no, display_name, phone_norm, date_of_birth, gender,
				address_line, area_name, city_name, state_name, country_name, pincode,
				identity_type, identity_number, registration_type, encoded_at, source
			) VALUES (
				$1, $2, $3, $4,
				$5, $6, $7, $8, $9,
				$10, $11, $12, $13, $14, $15,
				$16, $17, $18, $19, 'bulk_import'
			)`,
			tenantID, hospitalID, chainID, batchID,
			r.RegistrationNo, r.PatientName, phone, dob, g,
			nullableStr(r.Address), nullableStr(r.AreaName), nullableStr(r.CityName),
			nullableStr(r.StateName), nullableStr(r.CountryName), nullableStr(r.Pincode),
			nullableStr(r.IdentityType), nullableStr(r.IdentityNumber), nullableStr(r.RegistrationType),
			enc,
		)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				skipped++
				continue
			}
			failed++
			if len(errMsgs) < 20 {
				errMsgs = append(errMsgs, fmt.Sprintf("line %d: %v", r.Line, err))
			}
			continue
		}
		inserted++
	}
	return inserted, skipped, failed, errMsgs
}

// ImportBatchStatus is returned by GET import batch polling.
type ImportBatchStatus struct {
	ID           uuid.UUID  `json:"id"`
	HospitalID   uuid.UUID  `json:"hospital_id"`
	OriginalFile *string    `json:"original_filename,omitempty"`
	Status       string     `json:"status"`
	RowTotal     int        `json:"row_total"`
	RowInserted  int        `json:"row_inserted"`
	RowSkipped   int        `json:"row_skipped"`
	RowFailed    int        `json:"row_failed"`
	ParseErrors  int        `json:"parse_errors"`
	ErrorSummary *string    `json:"error_summary,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	StartedAt    *time.Time `json:"started_at,omitempty"`
	CompletedAt  *time.Time `json:"completed_at,omitempty"`
}

func (s *PlatformStore) GetImportBatch(ctx context.Context, tenantID, batchID uuid.UUID) (ImportBatchStatus, error) {
	var st ImportBatchStatus
	err := s.pool.QueryRow(ctx, `
		SELECT b.id, b.hospital_id, b.original_filename, b.status,
		       b.row_total, b.row_inserted, b.row_skipped, b.row_failed, b.parse_errors,
		       b.error_summary, b.created_at, b.started_at, b.completed_at
		FROM patient_import_batches b
		WHERE b.id = $1 AND b.tenant_id = $2`, batchID, tenantID,
	).Scan(&st.ID, &st.HospitalID, &st.OriginalFile, &st.Status,
		&st.RowTotal, &st.RowInserted, &st.RowSkipped, &st.RowFailed, &st.ParseErrors,
		&st.ErrorSummary, &st.CreatedAt, &st.StartedAt, &st.CompletedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ImportBatchStatus{}, ErrImportBatchNotFound
	}
	return st, err
}

func (s *PlatformStore) ListImportBatches(ctx context.Context, tenantID, hospitalID uuid.UUID, status string, limit int) ([]ImportBatchStatus, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}

	q := `
		SELECT b.id, b.hospital_id, b.original_filename, b.status,
		       b.row_total, b.row_inserted, b.row_skipped, b.row_failed, b.parse_errors,
		       b.error_summary, b.created_at, b.started_at, b.completed_at
		FROM patient_import_batches b
		WHERE b.tenant_id = $1 AND b.hospital_id = $2`
	args := []any{tenantID, hospitalID}

	if status != "" {
		q += " AND b.status = $3"
		args = append(args, status)
		q += " ORDER BY b.created_at DESC LIMIT $4"
		args = append(args, limit)
	} else {
		q += " ORDER BY b.created_at DESC LIMIT $3"
		args = append(args, limit)
	}

	rows, err := s.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ImportBatchStatus
	for rows.Next() {
		var st ImportBatchStatus
		if err := rows.Scan(&st.ID, &st.HospitalID, &st.OriginalFile, &st.Status,
			&st.RowTotal, &st.RowInserted, &st.RowSkipped, &st.RowFailed, &st.ParseErrors,
			&st.ErrorSummary, &st.CreatedAt, &st.StartedAt, &st.CompletedAt); err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, rows.Err()
}
