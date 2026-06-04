package store

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// MISSummary is operational intelligence for dashboards (MIS-lite).
type MISSummary struct {
	HospitalID              uuid.UUID `json:"hospital_id"`
	OpenEncounters          int       `json:"open_encounters"`
	BedsTotal               int       `json:"beds_total"`
	BedsOccupied            int       `json:"beds_occupied"`
	BedsAvailable           int       `json:"beds_available"`
	LabOrdersPending        int       `json:"lab_orders_pending"`
	PharmacyOrdersQueued    int       `json:"pharmacy_orders_queued"`
	DraftBills              int       `json:"draft_bills"`
	OutstandingClaimsCents  int64     `json:"outstanding_claims_cents"`
	OPDAppointmentsToday    int       `json:"opd_appointments_today"`
	CensusWindowDays        int       `json:"census_window_days"`
}

func (s *PlatformStore) GetHospitalMISSummary(ctx context.Context, tenantID, hospitalID uuid.UUID) (MISSummary, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return MISSummary{}, err
	}
	var m MISSummary
	m.HospitalID = hospitalID
	m.CensusWindowDays = 1
	startOfDay := time.Now().UTC().Truncate(24 * time.Hour)
	endOfDay := startOfDay.Add(24 * time.Hour)

	err := s.pool.QueryRow(ctx, `
		WITH enc AS (
			SELECT COUNT(*)::int AS n FROM patient_encounters
			WHERE tenant_id = $1 AND hospital_id = $2 AND discharged_at IS NULL
		),
		bed AS (
			SELECT
				COUNT(*) FILTER (WHERE active)::int AS total,
				COUNT(*) FILTER (WHERE active AND status = 'occupied')::int AS occ,
				COUNT(*) FILTER (WHERE active AND status = 'available')::int AS avail
			FROM beds WHERE tenant_id = $1 AND hospital_id = $2
		),
		lab AS (
			SELECT COUNT(*)::int AS n FROM lab_orders
			WHERE tenant_id = $1 AND hospital_id = $2 AND status = 'ordered'
		),
		rx AS (
			SELECT COUNT(*)::int AS n FROM pharmacy_orders
			WHERE tenant_id = $1 AND hospital_id = $2 AND status IN ('ordered', 'verified')
		),
		bills AS (
			SELECT COUNT(*)::int AS n FROM patient_bills
			WHERE tenant_id = $1 AND hospital_id = $2 AND status = 'draft'
		),
		claims AS (
			SELECT COALESCE(SUM(claim_amount_cents), 0)::bigint AS cents FROM insurance_claims
			WHERE tenant_id = $1 AND hospital_id = $2 AND status IN ('draft', 'submitted')
		),
		opd AS (
			SELECT COUNT(*)::int AS n FROM opd_appointments
			WHERE tenant_id = $1 AND hospital_id = $2 AND scheduled_at >= $3 AND scheduled_at < $4
		)
		SELECT enc.n, bed.total, bed.occ, bed.avail, lab.n, rx.n, bills.n, claims.cents, opd.n
		FROM enc, bed, lab, rx, bills, claims, opd`,
		tenantID, hospitalID, startOfDay, endOfDay,
	).Scan(&m.OpenEncounters, &m.BedsTotal, &m.BedsOccupied, &m.BedsAvailable,
		&m.LabOrdersPending, &m.PharmacyOrdersQueued, &m.DraftBills, &m.OutstandingClaimsCents, &m.OPDAppointmentsToday)
	return m, err
}
