package store

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"ipd/internal/db"
	"ipd/internal/emrpatient"
	"ipd/internal/testutil"
)

func TestPlatformStore_chainHospitalPatient(t *testing.T) {
	dsn := testutil.MustPostgresDSN(t)
	if err := db.Migrate(dsn); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	pool, err := db.NewPool(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	s := NewPlatformStore(pool)

	var tenantID uuid.UUID
	if err := pool.QueryRow(ctx, `SELECT id FROM tenants WHERE slug = 'demo'`).Scan(&tenantID); err != nil {
		t.Fatal(err)
	}

	suffix := uuid.NewString()[:8]
	chain, err := s.CreateChain(ctx, tenantID, "test-chain-"+suffix, "Test Chain")
	if err != nil {
		t.Fatal(err)
	}

	h, err := s.CreateHospital(ctx, tenantID, chain.ID, "Test Site", "T"+suffix[:1]+suffix[2:4])
	if err != nil {
		t.Fatal(err)
	}

	dob := time.Date(1990, 5, 1, 0, 0, 0, 0, time.UTC)
	pat, err := s.RegisterWalkInPatient(ctx, tenantID, h.ID, WalkInPatientInput{
		DisplayName: "Walk In User",
		Phone:       "9988776655",
		DateOfBirth: &dob,
		Gender:      "female",
	})
	if err != nil {
		t.Fatal(err)
	}
	if pat.HospitalID != h.ID {
		t.Fatalf("hospital id mismatch")
	}
	if pat.Source != "walk_in" {
		t.Fatalf("source: %q", pat.Source)
	}

	list, err := s.ListPatients(ctx, tenantID, h.ID, 10, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(list) < 1 {
		t.Fatal("expected at least one patient")
	}
}

func TestPlatformStore_bulkImport_idempotent(t *testing.T) {
	dsn := testutil.MustPostgresDSN(t)
	if err := db.Migrate(dsn); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	pool, err := db.NewPool(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	s := NewPlatformStore(pool)
	var tenantID uuid.UUID
	if err := pool.QueryRow(ctx, `SELECT id FROM tenants WHERE slug = 'demo'`).Scan(&tenantID); err != nil {
		t.Fatal(err)
	}

	suffix := uuid.NewString()[:8]
	chain, err := s.CreateChain(ctx, tenantID, "bulk-chain-"+suffix, "Bulk Chain")
	if err != nil {
		t.Fatal(err)
	}
	h, err := s.CreateHospital(ctx, tenantID, chain.ID, "Bulk Hospital", "B"+suffix[:2])
	if err != nil {
		t.Fatal(err)
	}

	rows := []emrpatient.Row{
		{Line: 2, RegistrationNo: "910000001", PatientName: "Import One", MobileNo: "9111111111", Gender: "male"},
		{Line: 3, RegistrationNo: "910000001", PatientName: "Duplicate MR", MobileNo: "9222222222", Gender: "male"},
	}
	res, err := s.ImportPatientsFromEMR(ctx, tenantID, h.ID, "unit.csv", rows, 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.RowInserted != 1 || res.RowSkipped != 1 {
		t.Fatalf("inserted=%d skipped=%d", res.RowInserted, res.RowSkipped)
	}
}
