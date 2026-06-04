package store

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// ServiceCatalogItem is a hospital-scoped billable service, lab test, medicine, or ward charge.
type ServiceCatalogItem struct {
	ID             uuid.UUID `json:"id"`
	TenantID       uuid.UUID `json:"tenant_id"`
	HospitalID     uuid.UUID `json:"hospital_id"`
	Code           string    `json:"code"`
	Name           string    `json:"name"`
	UnitPriceCents int       `json:"unit_price_cents"`
	Active         bool      `json:"active"`
	CatalogKind    string    `json:"catalog_kind"`
	Icd10Code      *string   `json:"icd10_code,omitempty"`
	Icd11Code      *string   `json:"icd11_code,omitempty"`
	SnomedCT       *string   `json:"snomed_ct,omitempty"`
	LoincCode      *string   `json:"loinc_code,omitempty"`
	StockOnHand    int       `json:"stock_on_hand"`
	DefaultUnit    string    `json:"default_unit"`
}

func (s *PlatformStore) CreateServiceCatalogItem(ctx context.Context, tenantID, hospitalID uuid.UUID, code, name string, unitPriceCents int) (ServiceCatalogItem, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return ServiceCatalogItem{}, err
	}
	code = strings.TrimSpace(strings.ToUpper(code))
	name = strings.TrimSpace(name)
	if code == "" || name == "" || unitPriceCents < 0 {
		return ServiceCatalogItem{}, fmt.Errorf("code, name and non-negative unit_price_cents are required")
	}
	var it ServiceCatalogItem
	err := s.pool.QueryRow(ctx, `
		INSERT INTO service_catalog (tenant_id, hospital_id, code, name, unit_price_cents, catalog_kind, stock_on_hand, default_unit)
		VALUES ($1, $2, $3, $4, $5, 'service', 0, 'each')
		RETURNING id, tenant_id, hospital_id, code, name, unit_price_cents, active,
			catalog_kind, icd10_code, icd11_code, snomed_ct, loinc_code, stock_on_hand, default_unit`,
		tenantID, hospitalID, code, name, unitPriceCents,
	).Scan(&it.ID, &it.TenantID, &it.HospitalID, &it.Code, &it.Name, &it.UnitPriceCents, &it.Active,
		&it.CatalogKind, &it.Icd10Code, &it.Icd11Code, &it.SnomedCT, &it.LoincCode, &it.StockOnHand, &it.DefaultUnit)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ServiceCatalogItem{}, fmt.Errorf("service code already exists at this hospital: %w", err)
		}
		return ServiceCatalogItem{}, err
	}
	return it, err
}

// ListServiceCatalog returns active catalog rows; catalogKind filters by kind (service|medicine|lab|ward) when non-empty.
func (s *PlatformStore) ListServiceCatalog(ctx context.Context, tenantID, hospitalID uuid.UUID, catalogKind string) ([]ServiceCatalogItem, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return nil, err
	}
	catalogKind = strings.TrimSpace(strings.ToLower(catalogKind))
	var rows pgx.Rows
	var err error
	if catalogKind == "" {
		rows, err = s.pool.Query(ctx, `
			SELECT id, tenant_id, hospital_id, code, name, unit_price_cents, active,
			       catalog_kind, icd10_code, icd11_code, snomed_ct, loinc_code, stock_on_hand, default_unit
			FROM service_catalog
			WHERE hospital_id = $1 AND active = TRUE
			ORDER BY catalog_kind, code`, hospitalID)
	} else {
		rows, err = s.pool.Query(ctx, `
			SELECT id, tenant_id, hospital_id, code, name, unit_price_cents, active,
			       catalog_kind, icd10_code, icd11_code, snomed_ct, loinc_code, stock_on_hand, default_unit
			FROM service_catalog
			WHERE hospital_id = $1 AND active = TRUE AND catalog_kind = $2
			ORDER BY code`, hospitalID, catalogKind)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ServiceCatalogItem
	for rows.Next() {
		var it ServiceCatalogItem
		if err := rows.Scan(&it.ID, &it.TenantID, &it.HospitalID, &it.Code, &it.Name, &it.UnitPriceCents, &it.Active,
			&it.CatalogKind, &it.Icd10Code, &it.Icd11Code, &it.SnomedCT, &it.LoincCode, &it.StockOnHand, &it.DefaultUnit); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

// GetServiceCatalogItem returns one catalog row scoped to tenant and hospital.
func (s *PlatformStore) GetServiceCatalogItem(ctx context.Context, tenantID, hospitalID, catalogID uuid.UUID) (ServiceCatalogItem, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return ServiceCatalogItem{}, err
	}
	var it ServiceCatalogItem
	err := s.pool.QueryRow(ctx, `
		SELECT id, tenant_id, hospital_id, code, name, unit_price_cents, active,
		       catalog_kind, icd10_code, icd11_code, snomed_ct, loinc_code, stock_on_hand, default_unit
		FROM service_catalog
		WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3 AND active = TRUE`,
		catalogID, tenantID, hospitalID,
	).Scan(&it.ID, &it.TenantID, &it.HospitalID, &it.Code, &it.Name, &it.UnitPriceCents, &it.Active,
		&it.CatalogKind, &it.Icd10Code, &it.Icd11Code, &it.SnomedCT, &it.LoincCode, &it.StockOnHand, &it.DefaultUnit)
	if errors.Is(err, pgx.ErrNoRows) {
		return ServiceCatalogItem{}, ErrServiceCatalogNotFound
	}
	return it, err
}

func (s *PlatformStore) serviceCatalogRow(ctx context.Context, hospitalID, catalogID uuid.UUID) (name string, unitCents int, err error) {
	err = s.pool.QueryRow(ctx, `
		SELECT name, unit_price_cents FROM service_catalog
		WHERE id = $1 AND hospital_id = $2 AND active = TRUE`,
		catalogID, hospitalID,
	).Scan(&name, &unitCents)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", 0, fmt.Errorf("service catalog item not found")
	}
	return name, unitCents, err
}
