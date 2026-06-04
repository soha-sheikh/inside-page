package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type VitalSign struct {
	ID               uuid.UUID  `json:"id"`
	TenantID         uuid.UUID  `json:"tenant_id"`
	HospitalID       uuid.UUID  `json:"hospital_id"`
	PatientID        uuid.UUID  `json:"patient_id"`
	EncounterID      *uuid.UUID `json:"encounter_id,omitempty"`
	RecordedAt       time.Time  `json:"recorded_at"`
	TemperatureC     *float64   `json:"temperature_c,omitempty"`
	PulseBPM         *int       `json:"pulse_bpm,omitempty"`
	BPSystolic       *int       `json:"bp_systolic,omitempty"`
	BPDiastolic      *int       `json:"bp_diastolic,omitempty"`
	RespiratoryRate  *int       `json:"respiratory_rate,omitempty"`
	SpO2Percent      *float64   `json:"spo2_percent,omitempty"`
	WeightKg         *float64   `json:"weight_kg,omitempty"`
	HeightCm         *float64   `json:"height_cm,omitempty"`
	BloodSugarMgDl   *float64   `json:"blood_sugar_mg_dl,omitempty"`
	Notes            *string    `json:"notes,omitempty"`
	RecordedBy       *string    `json:"recorded_by,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
}

type VitalSignInput struct {
	EncounterID     *uuid.UUID
	TemperatureC    *float64
	PulseBPM        *int
	BPSystolic      *int
	BPDiastolic     *int
	RespiratoryRate *int
	SpO2Percent     *float64
	WeightKg        *float64
	HeightCm        *float64
	BloodSugarMgDl  *float64
	Notes           *string
	RecordedBy      *string
}

func (s *PlatformStore) RecordVitals(ctx context.Context, tenantID, hospitalID, patientID uuid.UUID, in VitalSignInput) (VitalSign, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return VitalSign{}, err
	}
	if err := s.patientInHospital(ctx, tenantID, hospitalID, patientID); err != nil {
		return VitalSign{}, err
	}
	if in.EncounterID != nil {
		e, err := s.GetEncounter(ctx, tenantID, hospitalID, *in.EncounterID)
		if err != nil {
			return VitalSign{}, err
		}
		if e.PatientID != patientID {
			return VitalSign{}, fmt.Errorf("encounter does not belong to this patient")
		}
	}
	var v VitalSign
	err := s.pool.QueryRow(ctx, `
		INSERT INTO vital_signs
		  (tenant_id, hospital_id, patient_id, encounter_id,
		   temperature_c, pulse_bpm, bp_systolic, bp_diastolic,
		   respiratory_rate, spo2_percent, weight_kg, height_cm,
		   blood_sugar_mg_dl, notes, recorded_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
		RETURNING id, tenant_id, hospital_id, patient_id, encounter_id, recorded_at,
		          temperature_c, pulse_bpm, bp_systolic, bp_diastolic,
		          respiratory_rate, spo2_percent, weight_kg, height_cm,
		          blood_sugar_mg_dl, notes, recorded_by, created_at`,
		tenantID, hospitalID, patientID, in.EncounterID,
		in.TemperatureC, in.PulseBPM, in.BPSystolic, in.BPDiastolic,
		in.RespiratoryRate, in.SpO2Percent, in.WeightKg, in.HeightCm,
		in.BloodSugarMgDl, in.Notes, in.RecordedBy,
	).Scan(&v.ID, &v.TenantID, &v.HospitalID, &v.PatientID, &v.EncounterID, &v.RecordedAt,
		&v.TemperatureC, &v.PulseBPM, &v.BPSystolic, &v.BPDiastolic,
		&v.RespiratoryRate, &v.SpO2Percent, &v.WeightKg, &v.HeightCm,
		&v.BloodSugarMgDl, &v.Notes, &v.RecordedBy, &v.CreatedAt)
	return v, err
}

func (s *PlatformStore) ListVitals(ctx context.Context, tenantID, hospitalID, patientID uuid.UUID, encounterID *uuid.UUID, limit int) ([]VitalSign, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 500 {
		limit = 50
	}

	var rows interface {
		Next() bool
		Scan(dest ...any) error
		Close()
		Err() error
	}
	var err error
	if encounterID != nil {
		rows, err = s.pool.Query(ctx, `
			SELECT id, tenant_id, hospital_id, patient_id, encounter_id, recorded_at,
			       temperature_c, pulse_bpm, bp_systolic, bp_diastolic,
			       respiratory_rate, spo2_percent, weight_kg, height_cm,
			       blood_sugar_mg_dl, notes, recorded_by, created_at
			FROM vital_signs
			WHERE tenant_id = $1 AND hospital_id = $2 AND patient_id = $3 AND encounter_id = $4
			ORDER BY recorded_at DESC LIMIT $5`,
			tenantID, hospitalID, patientID, *encounterID, limit)
	} else {
		rows, err = s.pool.Query(ctx, `
			SELECT id, tenant_id, hospital_id, patient_id, encounter_id, recorded_at,
			       temperature_c, pulse_bpm, bp_systolic, bp_diastolic,
			       respiratory_rate, spo2_percent, weight_kg, height_cm,
			       blood_sugar_mg_dl, notes, recorded_by, created_at
			FROM vital_signs
			WHERE tenant_id = $1 AND hospital_id = $2 AND patient_id = $3
			ORDER BY recorded_at DESC LIMIT $4`,
			tenantID, hospitalID, patientID, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []VitalSign
	for rows.Next() {
		var v VitalSign
		if err := rows.Scan(&v.ID, &v.TenantID, &v.HospitalID, &v.PatientID, &v.EncounterID, &v.RecordedAt,
			&v.TemperatureC, &v.PulseBPM, &v.BPSystolic, &v.BPDiastolic,
			&v.RespiratoryRate, &v.SpO2Percent, &v.WeightKg, &v.HeightCm,
			&v.BloodSugarMgDl, &v.Notes, &v.RecordedBy, &v.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
