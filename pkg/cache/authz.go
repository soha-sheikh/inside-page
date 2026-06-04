package cache

import (
	"context"

	"github.com/google/uuid"
)

// AuthzCache caches tenant access and hospital RBAC permission keys.
type AuthzCache struct {
	*Cache
}

func NewAuthzCache(c *Cache) *AuthzCache {
	if c == nil {
		return nil
	}
	return &AuthzCache{Cache: c}
}

func (a *AuthzCache) GetTenantAccess(ctx context.Context, tenantID, userID uuid.UUID) (bool, bool, error) {
	if a == nil || !a.Enabled() {
		return false, false, nil
	}
	var allowed bool
	ok, err := a.GetJSON(ctx, a.tenantAccessKey(tenantID, userID), &allowed)
	return allowed, ok, err
}

func (a *AuthzCache) SetTenantAccess(ctx context.Context, tenantID, userID uuid.UUID, allowed bool) error {
	if a == nil || !a.Enabled() {
		return nil
	}
	return a.SetJSON(ctx, a.tenantAccessKey(tenantID, userID), allowed, a.cfg.TenantAccessTTL)
}

func (a *AuthzCache) GetHospitalRBAC(ctx context.Context, tenantID, hospitalID, userID uuid.UUID) ([]string, bool, error) {
	if a == nil || !a.Enabled() {
		return nil, false, nil
	}
	var keys []string
	ok, err := a.GetJSON(ctx, a.hospitalRBACKey(tenantID, hospitalID, userID), &keys)
	return keys, ok, err
}

func (a *AuthzCache) SetHospitalRBAC(ctx context.Context, tenantID, hospitalID, userID uuid.UUID, keys []string) error {
	if a == nil || !a.Enabled() {
		return nil
	}
	return a.SetJSON(ctx, a.hospitalRBACKey(tenantID, hospitalID, userID), keys, a.cfg.RBACTTL)
}

func (a *AuthzCache) InvalidateUser(ctx context.Context, tenantID, hospitalID, userID uuid.UUID) error {
	if a == nil || !a.Enabled() {
		return nil
	}
	return a.Delete(ctx, a.tenantAccessKey(tenantID, userID), a.hospitalRBACKey(tenantID, hospitalID, userID))
}

func (a *AuthzCache) InvalidateHospital(ctx context.Context, tenantID, hospitalID uuid.UUID) error {
	if a == nil || !a.Enabled() {
		return nil
	}
	return a.DeleteByPrefix(ctx, a.hospitalRBACPrefix(tenantID, hospitalID))
}
