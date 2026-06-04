package store

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var (
	ErrBedNotAvailable = errors.New("bed is not available for assignment")
	ErrBedInUse        = errors.New("another open encounter is already using this bed")
	ErrBedUnitType     = errors.New("bed assignment is only supported for ward and icu units")
	ErrEncounterNoBed  = errors.New("encounter has no bed assignment to release")
)

// AssignEncounterToBed attaches an open encounter to a ward/ICU bed, updates bed status,
// aligns the encounter's care unit with the bed's unit, and logs an ADT event when the unit changes.
func (s *PlatformStore) AssignEncounterToBed(ctx context.Context, tenantID, hospitalID, encounterID, bedID uuid.UUID) error {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var fromUnit *uuid.UUID
	var fromBed *uuid.UUID
	var discharged *time.Time
	err = tx.QueryRow(ctx, `
		SELECT current_care_unit_id, current_bed_id, discharged_at
		FROM patient_encounters
		WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3
		FOR UPDATE`,
		encounterID, tenantID, hospitalID,
	).Scan(&fromUnit, &fromBed, &discharged)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrEncounterNotFound
	}
	if err != nil {
		return err
	}
	if discharged != nil {
		return ErrEncounterClosed
	}

	var bedCareUnit uuid.UUID
	var unitType string
	var bedStatus string
	err = tx.QueryRow(ctx, `
		SELECT b.care_unit_id, cu.unit_type, b.status
		FROM beds b
		JOIN care_units cu ON cu.id = b.care_unit_id AND cu.active = TRUE
		WHERE b.id = $1 AND b.tenant_id = $2 AND b.hospital_id = $3 AND b.active = TRUE
		FOR UPDATE`,
		bedID, tenantID, hospitalID,
	).Scan(&bedCareUnit, &unitType, &bedStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrBedNotFound
	}
	if err != nil {
		return err
	}
	ut := strings.ToLower(strings.TrimSpace(unitType))
	if ut != "ward" && ut != "icu" {
		return ErrBedUnitType
	}

	var other uuid.UUID
	err = tx.QueryRow(ctx, `
		SELECT id FROM patient_encounters
		WHERE current_bed_id = $1 AND discharged_at IS NULL AND id <> $2
		LIMIT 1`,
		bedID, encounterID,
	).Scan(&other)
	if err == nil {
		return ErrBedInUse
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	if fromBed != nil && *fromBed == bedID {
		return tx.Commit(ctx)
	}

	if strings.ToLower(bedStatus) != "available" {
		return ErrBedNotAvailable
	}

	if fromBed != nil {
		_, err = tx.Exec(ctx, `
			UPDATE beds SET status = 'available'
			WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3`,
			*fromBed, tenantID, hospitalID)
		if err != nil {
			return err
		}
	}

	_, err = tx.Exec(ctx, `
		UPDATE beds SET status = 'occupied'
		WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3`,
		bedID, tenantID, hospitalID)
	if err != nil {
		return err
	}

	unitChanged := fromUnit == nil || *fromUnit != bedCareUnit
	_, err = tx.Exec(ctx, `
		UPDATE patient_encounters
		SET current_bed_id = $4, current_care_unit_id = $5, updated_at = now()
		WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3`,
		encounterID, tenantID, hospitalID, bedID, bedCareUnit)
	if err != nil {
		return err
	}

	if unitChanged {
		_, err = tx.Exec(ctx, `
			INSERT INTO encounter_location_events (encounter_id, from_care_unit_id, to_care_unit_id)
			VALUES ($1, $2, $3)`,
			encounterID, fromUnit, bedCareUnit)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

// ReleaseEncounterFromBed clears current_bed_id and marks the bed available (open encounters only).
func (s *PlatformStore) ReleaseEncounterFromBed(ctx context.Context, tenantID, hospitalID, encounterID uuid.UUID) error {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var bedID *uuid.UUID
	var discharged *time.Time
	err = tx.QueryRow(ctx, `
		SELECT current_bed_id, discharged_at
		FROM patient_encounters
		WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3
		FOR UPDATE`,
		encounterID, tenantID, hospitalID,
	).Scan(&bedID, &discharged)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrEncounterNotFound
	}
	if err != nil {
		return err
	}
	if discharged != nil {
		return ErrEncounterClosed
	}
	if bedID == nil {
		return ErrEncounterNoBed
	}

	_, err = tx.Exec(ctx, `
		UPDATE beds SET status = 'available'
		WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3`,
		*bedID, tenantID, hospitalID)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		UPDATE patient_encounters SET current_bed_id = NULL, updated_at = now()
		WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3`,
		encounterID, tenantID, hospitalID)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}
