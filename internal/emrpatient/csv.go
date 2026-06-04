package emrpatient

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

// Row is one normalized row from the EMR export (e.g. Patient Data_July sheet).
type Row struct {
	Line             int
	RegistrationType string
	RegistrationNo   string
	EncodedDate      *time.Time
	PatientName      string
	MobileNo         string
	DateOfBirth      *time.Time
	Gender           string
	Address          string
	AreaName         string
	IdentityType     string
	IdentityNumber   string
	CityName         string
	StateName        string
	CountryName      string
	Pincode          string
	DoctorName       string
	DepartmentName   string
	Specialisation   string
	ReferralTypeName string
}

// ParseError records a row that could not be parsed (still counts toward totals).
type ParseError struct {
	Line   int
	Reason string
}

// Reader reads EMR patient CSV rows (header must match known export).
func ReadAll(r io.Reader) ([]Row, []ParseError) {
	cr := csv.NewReader(r)
	cr.ReuseRecord = true
	cr.TrimLeadingSpace = true

	header, err := cr.Read()
	if err != nil {
		return nil, []ParseError{{Line: 1, Reason: fmt.Sprintf("header: %v", err)}}
	}
	idx := mapHeaders(header)

	var rows []Row
	var perrs []ParseError
	line := 1
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		line++
		if err != nil {
			perrs = append(perrs, ParseError{Line: line, Reason: err.Error()})
			continue
		}
		if allEmpty(rec) {
			continue
		}
		row, perr := parseRecord(line, rec, idx)
		if perr != nil {
			perrs = append(perrs, *perr)
			continue
		}
		rows = append(rows, row)
	}
	return rows, perrs
}

func mapHeaders(header []string) map[string]int {
	m := make(map[string]int, len(header))
	for i, h := range header {
		m[strings.TrimSpace(strings.ToLower(h))] = i
	}
	return m
}

func get(rec []string, idx map[string]int, col string) string {
	i, ok := idx[strings.ToLower(col)]
	if !ok || i >= len(rec) {
		return ""
	}
	return strings.TrimSpace(rec[i])
}

func parseRecord(line int, rec []string, idx map[string]int) (Row, *ParseError) {
	name := get(rec, idx, "PatientName")
	if name == "" {
		return Row{}, &ParseError{Line: line, Reason: "missing PatientName"}
	}
	regNo := normalizeRegistrationNo(get(rec, idx, "RegistrationNo"))
	row := Row{
		Line:             line,
		RegistrationType: get(rec, idx, "RegistrationType"),
		RegistrationNo:   regNo,
		PatientName:      name,
		MobileNo:         normalizePhone(get(rec, idx, "MobileNo")),
		Gender:           normalizeGender(get(rec, idx, "Gender")),
		Address:          get(rec, idx, "Address"),
		AreaName:         get(rec, idx, "AreaName"),
		IdentityType:     get(rec, idx, "IdentityTypeID"),
		IdentityNumber:   normalizeIdentityNumber(get(rec, idx, "IdentityNumber")),
		CityName:         get(rec, idx, "CityName"),
		StateName:        get(rec, idx, "StateName"),
		CountryName:      get(rec, idx, "CountryName"),
		Pincode:          get(rec, idx, "Localpin"),
		DoctorName:       get(rec, idx, "DoctorName"),
		DepartmentName:   get(rec, idx, "DepartmentName"),
		Specialisation:   get(rec, idx, "Specialisation"),
		ReferralTypeName: get(rec, idx, "ReferralTypeName"),
	}
	if s := get(rec, idx, "EncodedDate"); s != "" {
		d, err := parseDMY(s)
		if err != nil {
			return Row{}, &ParseError{Line: line, Reason: "EncodedDate: " + err.Error()}
		}
		row.EncodedDate = d
	}
	if s := get(rec, idx, "DateofBirth"); s != "" {
		d, err := parseDMY(s)
		if err != nil {
			// EMR sheets sometimes contain junk (e.g. "Jan-13"); keep row, omit DOB.
			row.DateOfBirth = nil
		} else {
			row.DateOfBirth = d
		}
	}
	return row, nil
}

func allEmpty(rec []string) bool {
	for _, s := range rec {
		if strings.TrimSpace(s) != "" {
			return false
		}
	}
	return true
}

func parseDMY(s string) (*time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	layouts := []string{"02/01/2006", "2/1/2006", "02/1/2006", "2/01/2006"}
	for _, l := range layouts {
		if t, err := time.ParseInLocation(l, s, time.UTC); err == nil {
			return &t, nil
		}
	}
	return nil, fmt.Errorf("expected DD/MM/YYYY, got %q", s)
}

func normalizeRegistrationNo(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	// Excel sometimes exports numbers as floats.
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return strconv.FormatInt(int64(f+0.5), 10)
	}
	return s
}

// NormalizePhoneDigits keeps only ASCII digits (for indexing / dedup hints).
func NormalizePhoneDigits(s string) string {
	return normalizePhone(s)
}

func normalizePhone(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func normalizeGender(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	switch s {
	case "m", "male", "1":
		return "male"
	case "f", "female", "2":
		return "female"
	case "o", "other", "3":
		return "other"
	default:
		return s
	}
}

func normalizeIdentityNumber(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	// Scientific notation from spreadsheet export.
	if strings.ContainsAny(strings.ToLower(s), "e") {
		if f, err := strconv.ParseFloat(s, 64); err == nil {
			return strconv.FormatInt(int64(f+0.5), 10)
		}
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil && !strings.Contains(s, " ") {
		// Plain numeric string that fits float path
		if strings.Index(s, ".") >= 0 {
			return strconv.FormatInt(int64(f+0.5), 10)
		}
	}
	return s
}
