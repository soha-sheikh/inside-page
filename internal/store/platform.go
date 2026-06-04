package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"ipd/internal/emrpatient"
	"ipd/pkg/cache"
)

var (
	ErrChainNotFound    = errors.New("hospital chain not found")
	ErrHospitalNotFound = errors.New("hospital not found")
	ErrDuplicateMRN     = errors.New("patient with this registration number already exists at this hospital")

	ErrEncounterNotFound = errors.New("patient encounter not found")
	ErrEncounterClosed   = errors.New("patient encounter is already discharged")
	ErrBillNotFound      = errors.New("bill not found")
	ErrLabOrderNotFound  = errors.New("lab order not found")
	ErrInvalidBillState  = errors.New("invalid bill status for this operation")
	ErrCareUnitNotFound  = errors.New("care unit not found")
	ErrPharmacyNotFound        = errors.New("pharmacy order not found")
	ErrServiceCatalogNotFound  = errors.New("service catalog item not found")
)

func IsNotFound(err error) bool {
	return errors.Is(err, ErrChainNotFound) ||
		errors.Is(err, ErrHospitalNotFound) ||
		errors.Is(err, ErrEncounterNotFound) ||
		errors.Is(err, ErrBillNotFound) ||
		errors.Is(err, ErrLabOrderNotFound) ||
		errors.Is(err, ErrCareUnitNotFound) ||
		errors.Is(err, ErrPharmacyNotFound) ||
		errors.Is(err, ErrServiceCatalogNotFound) ||
		errors.Is(err, ErrBedNotFound) ||
		errors.Is(err, ErrPatientNotFound)
}

// PlatformStore owns tenant-scoped hospital and patient tables (platform database).
type PlatformStore struct {
	pool       *pgxpool.Pool
	authzCache *cache.AuthzCache
}

func NewPlatformStore(pool *pgxpool.Pool) *PlatformStore {
	return &PlatformStore{pool: pool}
}

type HospitalChain struct {
	ID        uuid.UUID `json:"id"`
	TenantID  uuid.UUID `json:"tenant_id"`
	Slug      string    `json:"slug"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type Hospital struct {
	ID        uuid.UUID `json:"id"`
	ChainID   uuid.UUID `json:"chain_id"`
	Name      string    `json:"name"`
	Code      string    `json:"code"`
	CreatedAt time.Time `json:"created_at"`
}

type Patient struct {
	ID                     uuid.UUID  `json:"id"`
	HospitalID             uuid.UUID  `json:"hospital_id"`
	ChainID                uuid.UUID  `json:"chain_id"`
	ExternalRegistrationNo *string    `json:"external_registration_no,omitempty"`
	DisplayName            string     `json:"display_name"`
	PhoneNorm              *string    `json:"phone_norm,omitempty"`
	DateOfBirth            *time.Time `json:"date_of_birth,omitempty"`
	Gender                 *string    `json:"gender,omitempty"`
	CityName               *string    `json:"city_name,omitempty"`
	StateName              *string    `json:"state_name,omitempty"`
	CountryName            *string    `json:"country_name,omitempty"`
	Pincode                *string    `json:"pincode,omitempty"`
	ContactEmail           *string    `json:"contact_email,omitempty"`
	Source                 string     `json:"source"`
	AuthUserID             *uuid.UUID `json:"auth_user_id,omitempty"`
	CreatedAt              time.Time  `json:"created_at"`
}

type ImportBatchResult struct {
	BatchID       uuid.UUID `json:"batch_id"`
	RowTotal      int       `json:"row_total"`
	RowInserted   int       `json:"row_inserted"`
	RowSkipped    int       `json:"row_skipped"`
	RowFailed     int       `json:"row_failed"`
	ParseErrors   int       `json:"parse_errors,omitempty"`
	ErrorMessages []string  `json:"error_messages,omitempty"`
}

func slugNorm(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// CreateChain inserts a chain for the tenant.
func (s *PlatformStore) CreateChain(ctx context.Context, tenantID uuid.UUID, slug, name string) (HospitalChain, error) {
	slug = slugNorm(slug)
	if slug == "" || name == "" {
		return HospitalChain{}, fmt.Errorf("slug and name are required")
	}
	var c HospitalChain
	err := s.pool.QueryRow(ctx, `
		INSERT INTO hospital_chains (tenant_id, slug, name)
		VALUES ($1, $2, $3)
		RETURNING id, tenant_id, slug, name, created_at`,
		tenantID, slug, strings.TrimSpace(name),
	).Scan(&c.ID, &c.TenantID, &c.Slug, &c.Name, &c.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return HospitalChain{}, fmt.Errorf("chain slug already exists for tenant: %w", err)
		}
		return HospitalChain{}, err
	}
	return c, nil
}

func (s *PlatformStore) ListChains(ctx context.Context, tenantID uuid.UUID) ([]HospitalChain, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, tenant_id, slug, name, created_at
		FROM hospital_chains
		WHERE tenant_id = $1 AND deleted_at IS NULL
		ORDER BY name`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []HospitalChain
	for rows.Next() {
		var c HospitalChain
		if err := rows.Scan(&c.ID, &c.TenantID, &c.Slug, &c.Name, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *PlatformStore) chainByID(ctx context.Context, chainID, tenantID uuid.UUID) (HospitalChain, error) {
	var c HospitalChain
	err := s.pool.QueryRow(ctx, `
		SELECT id, tenant_id, slug, name, created_at
		FROM hospital_chains
		WHERE id = $1 AND tenant_id = $2 AND deleted_at IS NULL`,
		chainID, tenantID,
	).Scan(&c.ID, &c.TenantID, &c.Slug, &c.Name, &c.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return HospitalChain{}, ErrChainNotFound
	}
	return c, err
}

// CreateHospital adds a hospital under a chain (tenant must own the chain).
func (s *PlatformStore) CreateHospital(ctx context.Context, tenantID, chainID uuid.UUID, name, code string) (Hospital, error) {
	if _, err := s.chainByID(ctx, chainID, tenantID); err != nil {
		return Hospital{}, err
	}
	code = strings.TrimSpace(strings.ToUpper(code))
	name = strings.TrimSpace(name)
	if code == "" || name == "" {
		return Hospital{}, fmt.Errorf("name and code are required")
	}
	var h Hospital
	err := s.pool.QueryRow(ctx, `
		INSERT INTO hospitals (chain_id, name, code)
		VALUES ($1, $2, $3)
		RETURNING id, chain_id, name, code, created_at`,
		chainID, name, code,
	).Scan(&h.ID, &h.ChainID, &h.Name, &h.Code, &h.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return Hospital{}, fmt.Errorf("hospital code already exists in this chain: %w", err)
		}
		return Hospital{}, err
	}
	if err := s.EnsureHospitalRBACDefaults(ctx, tenantID, h.ID); err != nil {
		_, _ = s.pool.Exec(ctx, `DELETE FROM hospitals WHERE id = $1`, h.ID)
		return Hospital{}, fmt.Errorf("rbac bootstrap: %w", err)
	}
	return h, nil
}

func (s *PlatformStore) ListHospitals(ctx context.Context, tenantID, chainID uuid.UUID) ([]Hospital, error) {
	if _, err := s.chainByID(ctx, chainID, tenantID); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT h.id, h.chain_id, h.name, h.code, h.created_at
		FROM hospitals h
		JOIN hospital_chains c ON c.id = h.chain_id
		WHERE h.chain_id = $1 AND c.tenant_id = $2 AND h.deleted_at IS NULL
		ORDER BY h.name`, chainID, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Hospital
	for rows.Next() {
		var h Hospital
		if err := rows.Scan(&h.ID, &h.ChainID, &h.Name, &h.Code, &h.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// HospitalForTenant returns hospital id and chain id if the hospital belongs to the tenant.
func (s *PlatformStore) HospitalForTenant(ctx context.Context, hospitalID, tenantID uuid.UUID) (chainID uuid.UUID, err error) {
	err = s.pool.QueryRow(ctx, `
		SELECT h.chain_id
		FROM hospitals h
		JOIN hospital_chains c ON c.id = h.chain_id
		WHERE h.id = $1 AND c.tenant_id = $2 AND h.deleted_at IS NULL AND c.deleted_at IS NULL`,
		hospitalID, tenantID,
	).Scan(&chainID)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, ErrHospitalNotFound
	}
	return chainID, err
}

func (s *PlatformStore) GetHospital(ctx context.Context, hospitalID, tenantID uuid.UUID) (Hospital, HospitalChain, error) {
	var h Hospital
	var c HospitalChain
	err := s.pool.QueryRow(ctx, `
		SELECT h.id, h.chain_id, h.name, h.code, h.created_at,
		       c.id, c.tenant_id, c.slug, c.name, c.created_at
		FROM hospitals h
		JOIN hospital_chains c ON c.id = h.chain_id
		WHERE h.id = $1 AND c.tenant_id = $2 AND h.deleted_at IS NULL AND c.deleted_at IS NULL`,
		hospitalID, tenantID,
	).Scan(&h.ID, &h.ChainID, &h.Name, &h.Code, &h.CreatedAt,
		&c.ID, &c.TenantID, &c.Slug, &c.Name, &c.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Hospital{}, HospitalChain{}, ErrHospitalNotFound
	}
	return h, c, err
}

// WalkInPatientInput is a real-time front-desk registration (no EMR number required).
type WalkInPatientInput struct {
	AuthUserID             *uuid.UUID
	ExternalRegistrationNo *string
	DisplayName            string
	Phone                  string
	DateOfBirth            *time.Time
	Gender                 string
	AddressLine            *string
	AreaName               *string
	CityName               *string
	StateName              *string
	CountryName            *string
	Pincode                *string
	IdentityType           *string
	IdentityNumber         *string
	RegistrationType       *string
	ContactEmail           string
}

func strPtr(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}

func normPhonePtr(s string) *string {
	d := emrpatient.NormalizePhoneDigits(s)
	if d == "" {
		return nil
	}
	return &d
}

// RegisterWalkInPatient creates one active patient row at a hospital.
func (s *PlatformStore) RegisterWalkInPatient(ctx context.Context, tenantID, hospitalID uuid.UUID, in WalkInPatientInput) (Patient, error) {
	chainID, err := s.HospitalForTenant(ctx, hospitalID, tenantID)
	if err != nil {
		return Patient{}, err
	}
	name := strings.TrimSpace(in.DisplayName)
	if name == "" {
		return Patient{}, fmt.Errorf("display_name is required")
	}
	var ext *string
	if in.ExternalRegistrationNo != nil {
		v := strings.TrimSpace(*in.ExternalRegistrationNo)
		if v != "" {
			ext = &v
		}
	}
	if ext != nil {
		var exists bool
		_ = s.pool.QueryRow(ctx, `
			SELECT EXISTS(SELECT 1 FROM patients
				WHERE hospital_id = $1 AND external_registration_no = $2 AND deleted_at IS NULL)`,
			hospitalID, *ext,
		).Scan(&exists)
		if exists {
			return Patient{}, ErrDuplicateMRN
		}
	}
	g := strings.TrimSpace(strings.ToLower(in.Gender))
	var gender *string
	if g != "" {
		gender = &g
	}
	var id uuid.UUID
	var createdAt time.Time
	err = s.pool.QueryRow(ctx, `
		INSERT INTO patients (
			tenant_id, hospital_id, chain_id, import_batch_id,
			auth_user_id,
			external_registration_no, display_name, phone_norm, date_of_birth, gender,
			address_line, area_name, city_name, state_name, country_name, pincode,
			identity_type, identity_number, registration_type, encoded_at, contact_email, source
		) VALUES (
			$1, $2, $3, NULL,
			$4,
			$5, $6, $7, $8, $9,
			$10, $11, $12, $13, $14, $15,
			$16, $17, $18, now(), $19, 'walk_in'
		)
		RETURNING id, created_at`,
		tenantID, hospitalID, chainID,
		in.AuthUserID,
		ext, name, normPhonePtr(in.Phone), in.DateOfBirth, gender,
		strPtr(deref(in.AddressLine)), strPtr(deref(in.AreaName)), strPtr(deref(in.CityName)),
		strPtr(deref(in.StateName)), strPtr(deref(in.CountryName)), strPtr(deref(in.Pincode)),
		strPtr(deref(in.IdentityType)), strPtr(deref(in.IdentityNumber)), strPtr(deref(in.RegistrationType)),
		strPtr(in.ContactEmail),
	).Scan(&id, &createdAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return Patient{}, ErrDuplicateMRN
		}
		return Patient{}, err
	}
	var authCopy *uuid.UUID
	if in.AuthUserID != nil {
		u := *in.AuthUserID
		authCopy = &u
	}
	return Patient{
		ID:                     id,
		HospitalID:             hospitalID,
		ChainID:                chainID,
		ExternalRegistrationNo: ext,
		DisplayName:            name,
		PhoneNorm:              normPhonePtr(in.Phone),
		DateOfBirth:            in.DateOfBirth,
		Gender:                 gender,
		CityName:               strPtr(deref(in.CityName)),
		StateName:              strPtr(deref(in.StateName)),
		CountryName:            strPtr(deref(in.CountryName)),
		Pincode:                strPtr(deref(in.Pincode)),
		ContactEmail:           strPtr(in.ContactEmail),
		Source:                 "walk_in",
		AuthUserID:             authCopy,
		CreatedAt:              createdAt,
	}, nil
}

func deref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func nullableStr(s string) any {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return s
}

func summarizeErrors(msgs []string) *string {
	if len(msgs) == 0 {
		return nil
	}
	s := strings.Join(msgs, "; ")
	if len(s) > 8000 {
		s = s[:8000] + "..."
	}
	return &s
}

// ListPatients returns recent patients for a hospital (tenant-scoped).
// search matches display name, MRN, normalized phone, or contact email (case-insensitive substring).
func (s *PlatformStore) ListPatients(ctx context.Context, tenantID, hospitalID uuid.UUID, limit, offset int, search string) ([]Patient, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 500 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	search = strings.TrimSpace(search)
	var rows pgx.Rows
	var err error
	if search == "" {
		rows, err = s.pool.Query(ctx, `
		SELECT id, hospital_id, chain_id, external_registration_no, display_name, phone_norm,
		       date_of_birth, gender, city_name, state_name, country_name, pincode, contact_email, source, auth_user_id, created_at
		FROM patients
		WHERE tenant_id = $1 AND hospital_id = $2 AND deleted_at IS NULL
		ORDER BY created_at DESC
		LIMIT $3 OFFSET $4`,
			tenantID, hospitalID, limit, offset,
		)
	} else {
		pat := "%" + strings.ToLower(search) + "%"
		rows, err = s.pool.Query(ctx, `
		SELECT id, hospital_id, chain_id, external_registration_no, display_name, phone_norm,
		       date_of_birth, gender, city_name, state_name, country_name, pincode, contact_email, source, auth_user_id, created_at
		FROM patients
		WHERE tenant_id = $1 AND hospital_id = $2 AND deleted_at IS NULL
		  AND (
		    lower(display_name) LIKE $5
		    OR lower(coalesce(external_registration_no, '')) LIKE $5
		    OR lower(coalesce(phone_norm, '')) LIKE $5
		    OR lower(coalesce(contact_email, '')) LIKE $5
		  )
		ORDER BY created_at DESC
		LIMIT $3 OFFSET $4`,
			tenantID, hospitalID, limit, offset, pat,
		)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Patient
	for rows.Next() {
		var p Patient
		if err := rows.Scan(&p.ID, &p.HospitalID, &p.ChainID, &p.ExternalRegistrationNo, &p.DisplayName, &p.PhoneNorm,
			&p.DateOfBirth, &p.Gender, &p.CityName, &p.StateName, &p.CountryName, &p.Pincode, &p.ContactEmail, &p.Source, &p.AuthUserID, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
