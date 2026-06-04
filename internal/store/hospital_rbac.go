package store

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Hospital RBAC permission keys (stable API contract; validated on write).
const (
	PermHospitalStaff = "core.hospital_staff"
	PermBillingDesk   = "core.billing_desk"
	PermLabDesk       = "core.lab_desk"
	PermPharmacyDesk  = "core.pharmacy_desk"
	PermRBACManage    = "core.rbac_manage"
)

var hospitalRBACPermissionSet = map[string]struct{}{
	PermHospitalStaff: {},
	PermBillingDesk:   {},
	PermLabDesk:       {},
	PermPharmacyDesk:  {},
	PermRBACManage:    {},
}

func ValidHospitalRBACPermissionKey(k string) bool {
	_, ok := hospitalRBACPermissionSet[strings.TrimSpace(k)]
	return ok
}

func AllHospitalRBACPermissionKeys() []string {
	return []string{
		PermHospitalStaff,
		PermBillingDesk,
		PermLabDesk,
		PermPharmacyDesk,
		PermRBACManage,
	}
}

var slugHospitalRBAC = regexp.MustCompile(`^[a-z][a-z0-9_-]{1,62}$`)

var (
	ErrHospitalRBACRoleNotFound = errors.New("hospital rbac role not found")
	ErrHospitalRBACReservedSlug = errors.New("reserved role slug")
	ErrHospitalRBACInvalidSlug  = errors.New("invalid role slug")
)

type HospitalRBACRole struct {
	ID          uuid.UUID `json:"id"`
	TenantID    uuid.UUID `json:"tenant_id"`
	HospitalID  uuid.UUID `json:"hospital_id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description string    `json:"description,omitempty"`
	IsSystem    bool      `json:"is_system"`
	Active      bool      `json:"active"`
	CreatedAt   string    `json:"created_at"`
	UpdatedAt   string    `json:"updated_at"`
}

type HospitalRBACAssignmentRow struct {
	AuthUserID uuid.UUID `json:"auth_user_id"`
	RoleID     uuid.UUID `json:"role_id"`
	RoleName   string    `json:"role_name"`
	RoleSlug   string    `json:"role_slug"`
	IsSystem   bool      `json:"is_system"`
}

type CreateHospitalRBACRoleInput struct {
	Name        string
	Slug        string
	Description string
	Permissions []string
}

// UserHospitalRBACPermissionKeys returns distinct permission keys granted via role assignments.
func (s *PlatformStore) UserHospitalRBACPermissionKeys(ctx context.Context, tenantID, hospitalID, authUserID uuid.UUID) ([]string, error) {
	if keys, ok, err := s.userHospitalRBACCached(ctx, tenantID, hospitalID, authUserID); err != nil {
		return nil, err
	} else if ok {
		return keys, nil
	}
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT DISTINCT g.permission_key
		FROM hospital_rbac_assignments a
		JOIN hospital_rbac_roles r ON r.id = a.role_id AND r.active = true AND r.deleted_at IS NULL
		JOIN hospital_rbac_grants g ON g.role_id = r.id
		WHERE a.tenant_id = $1 AND a.hospital_id = $2 AND a.auth_user_id = $3
		ORDER BY 1`,
		tenantID, hospitalID, authUserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if s.authzCache != nil {
		_ = s.authzCache.SetHospitalRBAC(ctx, tenantID, hospitalID, authUserID, out)
	}
	return out, nil
}

func (s *PlatformStore) UserHasHospitalRBACPermission(ctx context.Context, tenantID, hospitalID, authUserID uuid.UUID, key string) (bool, error) {
	keys, err := s.UserHospitalRBACPermissionKeys(ctx, tenantID, hospitalID, authUserID)
	if err != nil {
		return false, err
	}
	for _, k := range keys {
		if k == key {
			return true, nil
		}
	}
	return false, nil
}

// UserHasTenantAccess returns true when the auth user is linked to this tenant via
// hospital-scoped RBAC assignments or a patient account linkage.
func (s *PlatformStore) UserHasTenantAccess(ctx context.Context, tenantID, authUserID uuid.UUID) (bool, error) {
	if allowed, hit, err := s.userHasTenantAccessCached(ctx, tenantID, authUserID); err != nil {
		return false, err
	} else if hit {
		return allowed, nil
	}
	var ok bool
	err := s.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM hospital_rbac_assignments a
			WHERE a.tenant_id = $1 AND a.auth_user_id = $2
			UNION ALL
			SELECT 1
			FROM patients p
			WHERE p.tenant_id = $1 AND p.auth_user_id = $2 AND p.deleted_at IS NULL
			LIMIT 1
		)`,
		tenantID, authUserID,
	).Scan(&ok)
	if err != nil {
		return false, err
	}
	if s.authzCache != nil {
		_ = s.authzCache.SetTenantAccess(ctx, tenantID, authUserID, ok)
	}
	return ok, nil
}

type systemHospitalRBACRoleSpec struct {
	Slug        string
	Name        string
	Description string
	Permissions []string
}

func systemHospitalRBACRoleSpecs() []systemHospitalRBACRoleSpec {
	return []systemHospitalRBACRoleSpec{
		{
			Slug:        "hospital_master",
			Name:        "Hospital master administrator",
			Description: "Full operational access at this site and can manage roles and user assignments.",
			Permissions: AllHospitalRBACPermissionKeys(),
		},
		{
			Slug:        "clinical_staff",
			Name:        "Clinical operations staff",
			Description: "Operational access for clinical, nursing, OPD, and reporting workflows at this site.",
			Permissions: []string{PermHospitalStaff},
		},
		{
			Slug:        "billing_desk",
			Name:        "Billing desk",
			Description: "Billing and cashier access for this site.",
			Permissions: []string{PermHospitalStaff, PermBillingDesk},
		},
		{
			Slug:        "lab_desk",
			Name:        "Laboratory desk",
			Description: "Laboratory worklist and result-entry access for this site.",
			Permissions: []string{PermHospitalStaff, PermLabDesk},
		},
		{
			Slug:        "pharmacy_desk",
			Name:        "Pharmacy desk",
			Description: "Medication queue and dispensing access for this site.",
			Permissions: []string{PermHospitalStaff, PermPharmacyDesk},
		},
	}
}

func (s *PlatformStore) ensureSystemHospitalRBACRole(ctx context.Context, tenantID, hospitalID uuid.UUID, spec systemHospitalRBACRoleSpec) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO hospital_rbac_roles (tenant_id, hospital_id, name, slug, description, is_system, active)
		VALUES ($1, $2, $3, $4, $5, true, true)
		ON CONFLICT (hospital_id, slug) DO UPDATE
		SET name = EXCLUDED.name,
		    description = EXCLUDED.description,
		    active = true,
		    deleted_at = NULL,
		    updated_at = now()`,
		tenantID, hospitalID, spec.Name, spec.Slug, spec.Description)
	if err != nil {
		return err
	}
	var roleID uuid.UUID
	err = s.pool.QueryRow(ctx, `
		SELECT id FROM hospital_rbac_roles
		WHERE tenant_id = $1 AND hospital_id = $2 AND slug = $3 AND deleted_at IS NULL`,
		tenantID, hospitalID, spec.Slug,
	).Scan(&roleID)
	if err != nil {
		return err
	}
	for _, p := range spec.Permissions {
		if _, err := s.pool.Exec(ctx, `
			INSERT INTO hospital_rbac_grants (role_id, permission_key) VALUES ($1, $2)
			ON CONFLICT (role_id, permission_key) DO NOTHING`,
			roleID, p); err != nil {
			return err
		}
	}
	return nil
}

// EnsureHospitalRBACDefaults creates the built-in system roles and grants for a new hospital.
func (s *PlatformStore) EnsureHospitalRBACDefaults(ctx context.Context, tenantID, hospitalID uuid.UUID) error {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return err
	}
	for _, spec := range systemHospitalRBACRoleSpecs() {
		if err := s.ensureSystemHospitalRBACRole(ctx, tenantID, hospitalID, spec); err != nil {
			return err
		}
	}
	return nil
}

func (s *PlatformStore) ListHospitalRBACRoles(ctx context.Context, tenantID, hospitalID uuid.UUID) ([]HospitalRBACRole, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, tenant_id, hospital_id, name, slug, COALESCE(description, ''), is_system, active,
		       to_char(created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
		       to_char(updated_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
		FROM hospital_rbac_roles
		WHERE tenant_id = $1 AND hospital_id = $2 AND deleted_at IS NULL
		ORDER BY is_system DESC, name`,
		tenantID, hospitalID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []HospitalRBACRole
	for rows.Next() {
		var r HospitalRBACRole
		if err := rows.Scan(&r.ID, &r.TenantID, &r.HospitalID, &r.Name, &r.Slug, &r.Description, &r.IsSystem, &r.Active, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *PlatformStore) CreateHospitalRBACRole(ctx context.Context, tenantID, hospitalID uuid.UUID, in CreateHospitalRBACRoleInput) (HospitalRBACRole, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return HospitalRBACRole{}, err
	}
	slug := strings.TrimSpace(strings.ToLower(in.Slug))
	if slug == "hospital_master" {
		return HospitalRBACRole{}, ErrHospitalRBACReservedSlug
	}
	if !slugHospitalRBAC.MatchString(slug) {
		return HospitalRBACRole{}, ErrHospitalRBACInvalidSlug
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return HospitalRBACRole{}, fmt.Errorf("name required")
	}
	var perms []string
	for _, p := range in.Permissions {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if !ValidHospitalRBACPermissionKey(p) {
			return HospitalRBACRole{}, fmt.Errorf("unknown permission: %s", p)
		}
		perms = append(perms, p)
	}
	if len(perms) == 0 {
		return HospitalRBACRole{}, fmt.Errorf("at least one permission required")
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return HospitalRBACRole{}, err
	}
	defer tx.Rollback(ctx)

	var r HospitalRBACRole
	err = tx.QueryRow(ctx, `
		INSERT INTO hospital_rbac_roles (tenant_id, hospital_id, name, slug, description, is_system, active)
		VALUES ($1, $2, $3, $4, NULLIF(trim(both from $5), ''), false, true)
		RETURNING id, tenant_id, hospital_id, name, slug, COALESCE(description, ''), is_system, active,
		          to_char(created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
		          to_char(updated_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')`,
		tenantID, hospitalID, name, slug, in.Description,
	).Scan(&r.ID, &r.TenantID, &r.HospitalID, &r.Name, &r.Slug, &r.Description, &r.IsSystem, &r.Active, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return HospitalRBACRole{}, fmt.Errorf("role slug already exists at this hospital")
		}
		return HospitalRBACRole{}, err
	}
	for _, p := range perms {
		if _, err := tx.Exec(ctx, `INSERT INTO hospital_rbac_grants (role_id, permission_key) VALUES ($1, $2)`, r.ID, p); err != nil {
			return HospitalRBACRole{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return HospitalRBACRole{}, err
	}
	return r, nil
}

// ReplaceHospitalRBACRoleGrants overwrites grants for a custom role (not system).
func (s *PlatformStore) ReplaceHospitalRBACRoleGrants(ctx context.Context, tenantID, hospitalID, roleID uuid.UUID, permissions []string) (HospitalRBACRole, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return HospitalRBACRole{}, err
	}
	var isSys bool
	err := s.pool.QueryRow(ctx, `
		SELECT is_system FROM hospital_rbac_roles
		WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3 AND deleted_at IS NULL`,
		roleID, tenantID, hospitalID,
	).Scan(&isSys)
	if errors.Is(err, pgx.ErrNoRows) {
		return HospitalRBACRole{}, ErrHospitalRBACRoleNotFound
	}
	if err != nil {
		return HospitalRBACRole{}, err
	}
	if isSys {
		return HospitalRBACRole{}, fmt.Errorf("cannot modify grants on system role")
	}
	var perms []string
	for _, p := range permissions {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if !ValidHospitalRBACPermissionKey(p) {
			return HospitalRBACRole{}, fmt.Errorf("unknown permission: %s", p)
		}
		perms = append(perms, p)
	}
	if len(perms) == 0 {
		return HospitalRBACRole{}, fmt.Errorf("at least one permission required")
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return HospitalRBACRole{}, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `DELETE FROM hospital_rbac_grants WHERE role_id = $1`, roleID); err != nil {
		return HospitalRBACRole{}, err
	}
	for _, p := range perms {
		if _, err := tx.Exec(ctx, `INSERT INTO hospital_rbac_grants (role_id, permission_key) VALUES ($1, $2)`, roleID, p); err != nil {
			return HospitalRBACRole{}, err
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE hospital_rbac_roles SET updated_at = now() WHERE id = $1`, roleID); err != nil {
		return HospitalRBACRole{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return HospitalRBACRole{}, err
	}
	s.invalidateAuthzHospital(ctx, tenantID, hospitalID)
	var r HospitalRBACRole
	err = s.pool.QueryRow(ctx, `
		SELECT id, tenant_id, hospital_id, name, slug, COALESCE(description, ''), is_system, active,
		       to_char(created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
		       to_char(updated_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
		FROM hospital_rbac_roles WHERE id = $1`, roleID,
	).Scan(&r.ID, &r.TenantID, &r.HospitalID, &r.Name, &r.Slug, &r.Description, &r.IsSystem, &r.Active, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		return HospitalRBACRole{}, err
	}
	return r, nil
}

func (s *PlatformStore) GetHospitalRBACRoleGrants(ctx context.Context, tenantID, hospitalID, roleID uuid.UUID) ([]string, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return nil, err
	}
	var n int
	if err := s.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM hospital_rbac_roles
		WHERE id = $1 AND tenant_id = $2 AND hospital_id = $3 AND deleted_at IS NULL`,
		roleID, tenantID, hospitalID,
	).Scan(&n); err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, ErrHospitalRBACRoleNotFound
	}
	rows, err := s.pool.Query(ctx, `
		SELECT g.permission_key
		FROM hospital_rbac_grants g
		WHERE g.role_id = $1
		ORDER BY g.permission_key`, roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

func (s *PlatformStore) ListHospitalRBACAssignments(ctx context.Context, tenantID, hospitalID uuid.UUID) ([]HospitalRBACAssignmentRow, error) {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT a.auth_user_id, a.role_id, r.name, r.slug, r.is_system
		FROM hospital_rbac_assignments a
		JOIN hospital_rbac_roles r ON r.id = a.role_id AND r.deleted_at IS NULL AND r.active = true
		WHERE a.tenant_id = $1 AND a.hospital_id = $2
		ORDER BY a.auth_user_id, r.name`,
		tenantID, hospitalID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []HospitalRBACAssignmentRow
	for rows.Next() {
		var row HospitalRBACAssignmentRow
		if err := rows.Scan(&row.AuthUserID, &row.RoleID, &row.RoleName, &row.RoleSlug, &row.IsSystem); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

// ReplaceHospitalUserRoleAssignments replaces all role bindings for one user at a hospital.
// If platformAdmin is false, assigning the hospital_master system role is forbidden.
func (s *PlatformStore) ReplaceHospitalUserRoleAssignments(ctx context.Context, tenantID, hospitalID, authUserID uuid.UUID, roleIDs []uuid.UUID, platformAdmin bool) error {
	if _, err := s.HospitalForTenant(ctx, hospitalID, tenantID); err != nil {
		return err
	}
	if len(roleIDs) == 0 {
		_, err := s.pool.Exec(ctx, `
			DELETE FROM hospital_rbac_assignments
			WHERE tenant_id = $1 AND hospital_id = $2 AND auth_user_id = $3`,
			tenantID, hospitalID, authUserID)
		if err == nil {
			s.invalidateAuthzUser(ctx, tenantID, hospitalID, authUserID)
		}
		return err
	}

	rows, err := s.pool.Query(ctx, `
		SELECT id, slug, is_system FROM hospital_rbac_roles
		WHERE tenant_id = $1 AND hospital_id = $2 AND id = ANY($3::uuid[]) AND deleted_at IS NULL AND active = true`,
		tenantID, hospitalID, roleIDs)
	if err != nil {
		return err
	}
	defer rows.Close()
	seen := make(map[uuid.UUID]struct{})
	for rows.Next() {
		var id uuid.UUID
		var slug string
		var isSys bool
		if err := rows.Scan(&id, &slug, &isSys); err != nil {
			return err
		}
		seen[id] = struct{}{}
		if !platformAdmin && isSys && slug == "hospital_master" {
			return fmt.Errorf("only platform administrators may assign the hospital_master role")
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, rid := range roleIDs {
		if _, ok := seen[rid]; !ok {
			return fmt.Errorf("invalid or unknown role_id for this hospital")
		}
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `
		DELETE FROM hospital_rbac_assignments
		WHERE tenant_id = $1 AND hospital_id = $2 AND auth_user_id = $3`,
		tenantID, hospitalID, authUserID); err != nil {
		return err
	}
	for _, rid := range roleIDs {
		if _, err := tx.Exec(ctx, `
			INSERT INTO hospital_rbac_assignments (tenant_id, hospital_id, auth_user_id, role_id)
			VALUES ($1, $2, $3, $4)`,
			tenantID, hospitalID, authUserID, rid); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.invalidateAuthzUser(ctx, tenantID, hospitalID, authUserID)
	return nil
}
