package emrpatient

import (
	"os"
	"testing"
)

func TestReadAll_sampleFixture(t *testing.T) {
	f, err := os.Open("../../testdata/emr_patients_sample.csv")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })

	rows, perrs := ReadAll(f)
	if len(perrs) != 0 {
		t.Fatalf("parse errors: %+v", perrs)
	}
	if len(rows) != 2 {
		t.Fatalf("want 2 rows, got %d", len(rows))
	}
	if rows[0].RegistrationNo != "900000001" {
		t.Fatalf("RegistrationNo: %q", rows[0].RegistrationNo)
	}
	if rows[0].PatientName != "Mrs. SAMPLE ONE" {
		t.Fatalf("PatientName: %q", rows[0].PatientName)
	}
	if rows[0].MobileNo != "9876543210" {
		t.Fatalf("MobileNo: %q", rows[0].MobileNo)
	}
	if rows[0].Gender != "female" {
		t.Fatalf("Gender: %q", rows[0].Gender)
	}
	if rows[0].DateOfBirth == nil {
		t.Fatal("expected DateOfBirth")
	}
	if rows[0].IdentityNumber != "901000000000" {
		t.Fatalf("IdentityNumber: %q", rows[0].IdentityNumber)
	}
}

func TestNormalizeRegistrationNo_floatString(t *testing.T) {
	if normalizeRegistrationNo("500023584") != "500023584" {
		t.Fail()
	}
	if normalizeRegistrationNo("500023584.0") != "500023584" {
		t.Fail()
	}
}
