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

// CareUnit is a ward, ICU bay block, or OT suite for ADT placement.
type CareUnit struct {
	ID          uuid.UUID `json:"id"`
	TenantID    uuid.UUID `json:"tenant_id"`
	HospitalID  uuid.UUID `json:"hospital_id"`
	UnitType    string    `json:"unit_type"`
	Name        string    `json:"name"`
	Code        string    `json:"code"`
	BedCapacity *int      `json:"bed_capacity,omitempty"`
	Active      bool      `json:"active"`
	CreatedAt   time.Time `json:"created_at"`
}

// EncounterLocationEvent logs a transfer between care units.
type EncounterLocationEvent struct {
	ID               uuid.UUID  `json:"id"`
	EncounterID      uuid.UUID  `json:"encounter_id"`
	FromCareUnitID   *uuid.UUID `json:"from_care_unit_id,omitempty"`
	ToCareUnitID     uuid.UUID  `json:"to_care_unit_id"`
	OccurredAt       time.Time  `json:"occurred_at"`
	Note             *string    `json:"note,omitempty"`
	FromCareUnitCode *string    `json:"from_care_unit_code,omitempty"`
	FromCareUnitName *string    `json:"from_care_unit_name,omitempty"`
	ToCareUnitCode   string     `json:"to_care_unit_code"`
	ToCareUnitName   string     `json:"to_care_unit_name"`
}

func (s *PlatformStore) assertActiveCareUnit(ctx context.Context, tenantID, hospitalID, unitID uuid.UUID) error {
	var ok bool
	err := s.pool.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM care_units
			WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3 AND active = TRUE)`,
		unitID, tenantID, hospitalID,
	).Scan(&ok)
	if err != nil {
		return err
	}
	if !ok {
		return ErrCareUnitNotFound
	}
	return nil
}

// ListCareUnits returns active units for a hospital, optionally filtered by unit_type (ward|icu|ot).
func (s *PlatformStore) ListCareUnits(ctx context.Context, tenantID, hospitalID uuid.UUID, unitType string) ([]CareUnit, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return nil, err
	}
	unitType = strings.TrimSpace(strings.ToLower(unitType))
	var rows pgx.Rows
	var err error
	if unitType == "" {
		rows, err = s.pool.Query(ctx, `
			SELECT id, tenant_id, hospital_id, unit_type, name, code, bed_capacity, active, created_at
			FROM care_units
			WHERE tenant_id = $1 AND hospital_id = $2 AND active = TRUE
			ORDER BY unit_type, code`,
			tenantID, hospitalID)
	} else {
		rows, err = s.pool.Query(ctx, `
			SELECT id, tenant_id, hospital_id, unit_type, name, code, bed_capacity, active, created_at
			FROM care_units
			WHERE tenant_id = $1 AND hospital_id = $2 AND active = TRUE AND unit_type = $3
			ORDER BY code`,
			tenantID, hospitalID, unitType)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CareUnit
	for rows.Next() {
		var u CareUnit
		if err := rows.Scan(&u.ID, &u.TenantID, &u.HospitalID, &u.UnitType, &u.Name, &u.Code, &u.BedCapacity, &u.Active, &u.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// CreateCareUnit registers a ward, ICU, or OT location.
func (s *PlatformStore) CreateCareUnit(ctx context.Context, tenantID, hospitalID uuid.UUID, unitType, name, code string, bedCapacity *int) (CareUnit, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return CareUnit{}, err
	}
	unitType = strings.TrimSpace(strings.ToLower(unitType))
	if unitType != "ward" && unitType != "icu" && unitType != "ot" {
		return CareUnit{}, fmt.Errorf("unit_type must be ward, icu, or ot")
	}
	name = strings.TrimSpace(name)
	code = strings.TrimSpace(strings.ToUpper(code))
	if name == "" || code == "" {
		return CareUnit{}, fmt.Errorf("name and code are required")
	}
	if bedCapacity != nil && *bedCapacity < 0 {
		return CareUnit{}, fmt.Errorf("bed_capacity must be non-negative")
	}
	var u CareUnit
	err := s.pool.QueryRow(ctx, `
		INSERT INTO care_units (tenant_id, hospital_id, unit_type, name, code, bed_capacity, active)
		VALUES ($1, $2, $3, $4, $5, $6, TRUE)
		RETURNING id, tenant_id, hospital_id, unit_type, name, code, bed_capacity, active, created_at`,
		tenantID, hospitalID, unitType, name, code, bedCapacity,
	).Scan(&u.ID, &u.TenantID, &u.HospitalID, &u.UnitType, &u.Name, &u.Code, &u.BedCapacity, &u.Active, &u.CreatedAt)
	return u, err
}

// TransferEncounter moves an open encounter to another care unit and logs the event.
func (s *PlatformStore) TransferEncounter(ctx context.Context, tenantID, hospitalID, encounterID, toCareUnitID uuid.UUID, note *string) error {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return err
	}
	if err := s.assertActiveCareUnit(ctx, tenantID, hospitalID, toCareUnitID); err != nil {
		return err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var fromID *uuid.UUID
	var fromBedID *uuid.UUID
	var discharged *time.Time
	err = tx.QueryRow(ctx, `
		SELECT current_care_unit_id, current_bed_id, discharged_at
		FROM patient_encounters
		WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3
		FOR UPDATE`,
		encounterID, tenantID, hospitalID,
	).Scan(&fromID, &fromBedID, &discharged)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrEncounterNotFound
	}
	if err != nil {
		return err
	}
	if discharged != nil {
		return ErrEncounterClosed
	}

	_, err = tx.Exec(ctx, `
		UPDATE patient_encounters
		SET current_care_unit_id = $4, current_bed_id = NULL, updated_at = now()
		WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3`,
		encounterID, tenantID, hospitalID, toCareUnitID)
	if err != nil {
		return err
	}
	if fromBedID != nil {
		if _, err := tx.Exec(ctx, `
			UPDATE beds SET status = 'available'
			WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3`,
			*fromBedID, tenantID, hospitalID); err != nil {
			return err
		}
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO encounter_location_events (encounter_id, from_care_unit_id, to_care_unit_id, note)
		VALUES ($1, $2, $3, $4)`,
		encounterID, fromID, toCareUnitID, note)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// ListEncounterLocationEvents returns transfer history for an encounter (newest first).
func (s *PlatformStore) ListEncounterLocationEvents(ctx context.Context, tenantID, hospitalID, encounterID uuid.UUID) ([]EncounterLocationEvent, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return nil, err
	}
	_, err := s.GetEncounter(ctx, tenantID, hospitalID, encounterID)
	if err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT el.id, el.encounter_id, el.from_care_unit_id, el.to_care_unit_id, el.occurred_at, el.note,
		       f.code, f.name, t.code, t.name
		FROM encounter_location_events el
		LEFT JOIN care_units f ON f.id = el.from_care_unit_id
		JOIN care_units t ON t.id = el.to_care_unit_id
		WHERE el.encounter_id = $1
		ORDER BY el.occurred_at DESC`,
		encounterID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []EncounterLocationEvent
	for rows.Next() {
		var ev EncounterLocationEvent
		var fromCode, fromName *string
		if err := rows.Scan(
			&ev.ID, &ev.EncounterID, &ev.FromCareUnitID, &ev.ToCareUnitID, &ev.OccurredAt, &ev.Note,
			&fromCode, &fromName, &ev.ToCareUnitCode, &ev.ToCareUnitName,
		); err != nil {
			return nil, err
		}
		ev.FromCareUnitCode = fromCode
		ev.FromCareUnitName = fromName
		out = append(out, ev)
	}
	return out, rows.Err()
}

// OTUtilization summarizes operating-theatre suites by counting open encounters placed there.
type OTUtilization struct {
	CareUnitID       uuid.UUID `json:"care_unit_id"`
	Code             string    `json:"code"`
	Name             string    `json:"name"`
	Capacity         *int      `json:"capacity,omitempty"`
	ActiveEncounters int       `json:"active_encounters"`
}

// ListOTUtilization returns one row per active OT care unit at the hospital.
func (s *PlatformStore) ListOTUtilization(ctx context.Context, tenantID, hospitalID uuid.UUID) ([]OTUtilization, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT cu.id, cu.code, cu.name, cu.bed_capacity,
		       COUNT(e.id)::int
		FROM care_units cu
		LEFT JOIN patient_encounters e
		  ON e.current_care_unit_id = cu.id
		 AND e.tenant_id = cu.tenant_id
		 AND e.hospital_id = cu.hospital_id
		 AND e.discharged_at IS NULL
		WHERE cu.tenant_id = $1 AND cu.hospital_id = $2
		  AND cu.active = TRUE AND cu.unit_type = 'ot'
		GROUP BY cu.id, cu.code, cu.name, cu.bed_capacity
		ORDER BY cu.code`,
		tenantID, hospitalID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []OTUtilization
	for rows.Next() {
		var u OTUtilization
		if err := rows.Scan(&u.CareUnitID, &u.Code, &u.Name, &u.Capacity, &u.ActiveEncounters); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}
