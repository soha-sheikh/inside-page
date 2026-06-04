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

var ErrBedNotFound = errors.New("bed not found")

type Bed struct {
	ID           uuid.UUID `json:"id"`
	TenantID     uuid.UUID `json:"tenant_id"`
	HospitalID   uuid.UUID `json:"hospital_id"`
	CareUnitID   uuid.UUID `json:"care_unit_id"`
	BedNumber    string    `json:"bed_number"`
	Status       string    `json:"status"`
	Active       bool      `json:"active"`
	CreatedAt    time.Time `json:"created_at"`
	CareUnitCode string    `json:"care_unit_code,omitempty"`
	CareUnitName string    `json:"care_unit_name,omitempty"`
	UnitType     string    `json:"unit_type,omitempty"`
	// Open encounter occupying this bed (if any).
	OccupantEncounterID *uuid.UUID `json:"occupant_encounter_id,omitempty"`
	OccupantPatientID   *uuid.UUID `json:"occupant_patient_id,omitempty"`
	OccupantDisplayName *string    `json:"occupant_display_name,omitempty"`
}

type BedOccupancySummary struct {
	CareUnitID   uuid.UUID `json:"care_unit_id"`
	CareUnitCode string    `json:"care_unit_code"`
	CareUnitName string    `json:"care_unit_name"`
	UnitType     string    `json:"unit_type"`
	TotalBeds    int       `json:"total_beds"`
	Occupied     int       `json:"occupied"`
	Available    int       `json:"available"`
	Maintenance  int       `json:"maintenance"`
}

func (s *PlatformStore) CreateBed(ctx context.Context, tenantID, hospitalID, careUnitID uuid.UUID, bedNumber string) (Bed, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return Bed{}, err
	}
	if err := s.assertActiveCareUnit(ctx, tenantID, hospitalID, careUnitID); err != nil {
		return Bed{}, err
	}
	bedNumber = strings.TrimSpace(bedNumber)
	if bedNumber == "" {
		return Bed{}, fmt.Errorf("bed_number is required")
	}
	var b Bed
	err := s.pool.QueryRow(ctx, `
		INSERT INTO beds (tenant_id, hospital_id, care_unit_id, bed_number)
		VALUES ($1, $2, $3, $4)
		RETURNING id, tenant_id, hospital_id, care_unit_id, bed_number, status, active, created_at`,
		tenantID, hospitalID, careUnitID, bedNumber,
	).Scan(&b.ID, &b.TenantID, &b.HospitalID, &b.CareUnitID, &b.BedNumber, &b.Status, &b.Active, &b.CreatedAt)
	return b, err
}

func (s *PlatformStore) ListBeds(ctx context.Context, tenantID, hospitalID uuid.UUID, careUnitID *uuid.UUID, status string) ([]Bed, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return nil, err
	}
	q := `SELECT b.id, b.tenant_id, b.hospital_id, b.care_unit_id, b.bed_number, b.status, b.active, b.created_at,
	             cu.code, cu.name, cu.unit_type,
	             e.id, e.patient_id, p.display_name
	      FROM beds b
	      JOIN care_units cu ON cu.id = b.care_unit_id
	      LEFT JOIN patient_encounters e ON e.current_bed_id = b.id AND e.discharged_at IS NULL
	      LEFT JOIN patients p ON p.id = e.patient_id AND p.deleted_at IS NULL
	      WHERE b.hospital_id = $1 AND b.tenant_id = $2 AND b.active = TRUE`
	args := []any{hospitalID, tenantID}
	n := 3
	if careUnitID != nil {
		q += fmt.Sprintf(" AND b.care_unit_id = $%d", n)
		args = append(args, *careUnitID)
		n++
	}
	status = strings.TrimSpace(strings.ToLower(status))
	if status != "" {
		q += fmt.Sprintf(" AND b.status = $%d", n)
		args = append(args, status)
	}
	q += " ORDER BY cu.code, b.bed_number"

	rows, err := s.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Bed
	for rows.Next() {
		var b Bed
		if err := rows.Scan(&b.ID, &b.TenantID, &b.HospitalID, &b.CareUnitID, &b.BedNumber, &b.Status, &b.Active, &b.CreatedAt,
			&b.CareUnitCode, &b.CareUnitName, &b.UnitType,
			&b.OccupantEncounterID, &b.OccupantPatientID, &b.OccupantDisplayName); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (s *PlatformStore) GetBedOccupancy(ctx context.Context, tenantID, hospitalID uuid.UUID) ([]BedOccupancySummary, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT cu.id, cu.code, cu.name, cu.unit_type,
		       COUNT(b.id) AS total,
		       COUNT(b.id) FILTER (WHERE b.status = 'occupied') AS occupied,
		       COUNT(b.id) FILTER (WHERE b.status = 'available') AS available,
		       COUNT(b.id) FILTER (WHERE b.status = 'maintenance') AS maintenance
		FROM care_units cu
		LEFT JOIN beds b ON b.care_unit_id = cu.id AND b.active = TRUE
		WHERE cu.hospital_id = $1 AND cu.tenant_id = $2 AND cu.active = TRUE
		GROUP BY cu.id, cu.code, cu.name, cu.unit_type
		ORDER BY cu.unit_type, cu.code`,
		hospitalID, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BedOccupancySummary
	for rows.Next() {
		var s BedOccupancySummary
		if err := rows.Scan(&s.CareUnitID, &s.CareUnitCode, &s.CareUnitName, &s.UnitType,
			&s.TotalBeds, &s.Occupied, &s.Available, &s.Maintenance); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (s *PlatformStore) UpdateBedStatus(ctx context.Context, tenantID, hospitalID, bedID uuid.UUID, status string) (Bed, error) {
	status = strings.TrimSpace(strings.ToLower(status))
	if status != "available" && status != "occupied" && status != "maintenance" {
		return Bed{}, fmt.Errorf("status must be available, occupied, or maintenance")
	}
	var b Bed
	err := s.pool.QueryRow(ctx, `
		UPDATE beds SET status = $4
		WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3 AND active = TRUE
		RETURNING id, tenant_id, hospital_id, care_unit_id, bed_number, status, active, created_at`,
		bedID, tenantID, hospitalID, status,
	).Scan(&b.ID, &b.TenantID, &b.HospitalID, &b.CareUnitID, &b.BedNumber, &b.Status, &b.Active, &b.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Bed{}, ErrBedNotFound
	}
	return b, err
}
