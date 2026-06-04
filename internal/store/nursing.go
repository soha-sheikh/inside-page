package store

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

type NursingNote struct {
	ID                  uuid.UUID `json:"id"`
	TenantID            uuid.UUID `json:"tenant_id"`
	HospitalID          uuid.UUID `json:"hospital_id"`
	EncounterID         uuid.UUID `json:"encounter_id"`
	NoteText            string    `json:"note_text"`
	NoteType            string    `json:"note_type"`
	RecordedByDisplay   *string   `json:"recorded_by_display,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
}

func (s *PlatformStore) CreateNursingNote(ctx context.Context, tenantID, hospitalID, encounterID uuid.UUID, noteText, noteType string, recordedBy *string) (NursingNote, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return NursingNote{}, err
	}
	if _, err := s.GetEncounter(ctx, tenantID, hospitalID, encounterID); err != nil {
		return NursingNote{}, err
	}
	noteText = strings.TrimSpace(noteText)
	if noteText == "" {
		return NursingNote{}, errors.New("note_text required")
	}
	if noteType == "" {
		noteType = "general"
	}
	switch noteType {
	case "general", "assessment", "handoff":
	default:
		return NursingNote{}, errors.New("invalid note_type")
	}
	var n NursingNote
	err := s.pool.QueryRow(ctx, `
		INSERT INTO nursing_notes (tenant_id, hospital_id, encounter_id, note_text, note_type, recorded_by_display)
		VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING id, tenant_id, hospital_id, encounter_id, note_text, note_type, recorded_by_display, created_at`,
		tenantID, hospitalID, encounterID, noteText, noteType, recordedBy,
	).Scan(&n.ID, &n.TenantID, &n.HospitalID, &n.EncounterID, &n.NoteText, &n.NoteType, &n.RecordedByDisplay, &n.CreatedAt)
	return n, err
}

func (s *PlatformStore) ListNursingNotes(ctx context.Context, tenantID, hospitalID, encounterID uuid.UUID, limit int) ([]NursingNote, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return nil, err
	}
	if _, err := s.GetEncounter(ctx, tenantID, hospitalID, encounterID); err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, tenant_id, hospital_id, encounter_id, note_text, note_type, recorded_by_display, created_at
		FROM nursing_notes WHERE tenant_id = $1 AND hospital_id = $2 AND encounter_id = $3
		ORDER BY created_at DESC LIMIT $4`,
		tenantID, hospitalID, encounterID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []NursingNote
	for rows.Next() {
		var n NursingNote
		if err := rows.Scan(&n.ID, &n.TenantID, &n.HospitalID, &n.EncounterID, &n.NoteText, &n.NoteType, &n.RecordedByDisplay, &n.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}
