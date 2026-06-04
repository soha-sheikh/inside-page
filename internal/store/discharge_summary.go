package store

import (
	"context"

	"github.com/google/uuid"
)

type DischargeSummary struct {
	Encounter      PatientEncounter       `json:"encounter"`
	Patient        Patient                `json:"patient"`
	Vitals         []VitalSign            `json:"vitals"`
	LabOrders      []LabOrder             `json:"lab_orders"`
	PharmacyOrders []PharmacyOrder        `json:"pharmacy_orders"`
	LocationEvents []EncounterLocationEvent `json:"location_events"`
	Bills          []PatientBill          `json:"bills"`
}

func (s *PlatformStore) GetDischargeSummary(ctx context.Context, tenantID, hospitalID, encounterID uuid.UUID) (DischargeSummary, error) {
	enc, err := s.GetEncounter(ctx, tenantID, hospitalID, encounterID)
	if err != nil {
		return DischargeSummary{}, err
	}
	pat, err := s.GetPatient(ctx, tenantID, hospitalID, enc.PatientID)
	if err != nil {
		return DischargeSummary{}, err
	}
	vitals, err := s.ListVitals(ctx, tenantID, hospitalID, enc.PatientID, &encounterID, 100)
	if err != nil {
		return DischargeSummary{}, err
	}
	if vitals == nil {
		vitals = []VitalSign{}
	}
	labs, err := s.ListLabOrders(ctx, tenantID, hospitalID, enc.PatientID)
	if err != nil {
		return DischargeSummary{}, err
	}
	var encLabs []LabOrder
	for _, l := range labs {
		if l.EncounterID != nil && *l.EncounterID == encounterID {
			encLabs = append(encLabs, l)
		}
	}
	if encLabs == nil {
		encLabs = []LabOrder{}
	}
	rx, err := s.ListPatientPharmacyOrders(ctx, tenantID, hospitalID, enc.PatientID)
	if err != nil {
		return DischargeSummary{}, err
	}
	var encRx []PharmacyOrder
	for _, r := range rx {
		if r.EncounterID != nil && *r.EncounterID == encounterID {
			encRx = append(encRx, r)
		}
	}
	if encRx == nil {
		encRx = []PharmacyOrder{}
	}
	events, err := s.ListEncounterLocationEvents(ctx, tenantID, hospitalID, encounterID)
	if err != nil {
		return DischargeSummary{}, err
	}
	if events == nil {
		events = []EncounterLocationEvent{}
	}
	bills, err := s.ListPatientBills(ctx, tenantID, hospitalID, enc.PatientID)
	if err != nil {
		return DischargeSummary{}, err
	}
	var encBills []PatientBill
	for _, b := range bills {
		if b.EncounterID != nil && *b.EncounterID == encounterID {
			encBills = append(encBills, b)
		}
	}
	if encBills == nil {
		encBills = []PatientBill{}
	}

	return DischargeSummary{
		Encounter:      enc,
		Patient:        pat,
		Vitals:         vitals,
		LabOrders:      encLabs,
		PharmacyOrders: encRx,
		LocationEvents: events,
		Bills:          encBills,
	}, nil
}
