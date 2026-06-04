package store

import (
	"context"

	"github.com/google/uuid"

	"ipd/internal/tenant"
	"ipd/pkg/cache"
)

// SetAuthzCache attaches a Redis cache for hot authorization lookups.
func (s *PlatformStore) SetAuthzCache(c *cache.AuthzCache) {
	if c == nil {
		s.authzCache = nil
		return
	}
	s.authzCache = c
}

func (s *PlatformStore) userHasTenantAccessCached(ctx context.Context, tenantID, authUserID uuid.UUID) (bool, bool, error) {
	if s.authzCache == nil {
		return false, false, nil
	}
	return s.authzCache.GetTenantAccess(ctx, tenantID, authUserID)
}

func (s *PlatformStore) userHospitalRBACCached(ctx context.Context, tenantID, hospitalID, authUserID uuid.UUID) ([]string, bool, error) {
	if s.authzCache == nil {
		return nil, false, nil
	}
	return s.authzCache.GetHospitalRBAC(ctx, tenantID, hospitalID, authUserID)
}

func (s *PlatformStore) invalidateAuthzUser(ctx context.Context, tenantID, hospitalID, authUserID uuid.UUID) {
	if s.authzCache != nil {
		_ = s.authzCache.InvalidateUser(ctx, tenantID, hospitalID, authUserID)
	}
}

func (s *PlatformStore) invalidateAuthzHospital(ctx context.Context, tenantID, hospitalID uuid.UUID) {
	if s.authzCache != nil {
		_ = s.authzCache.InvalidateHospital(ctx, tenantID, hospitalID)
	}
}

type cachedTenantRow struct {
	ID   uuid.UUID `json:"id"`
	Slug string    `json:"slug"`
	Name string    `json:"name"`
}

// CachedTenantStore wraps tenant resolution with Redis.
type CachedTenantStore struct {
	inner *TenantStore
	cache *cache.Cache
}

func NewCachedTenantStore(inner *TenantStore, c *cache.Cache) *CachedTenantStore {
	return &CachedTenantStore{inner: inner, cache: c}
}

func (s *CachedTenantStore) ResolveBySlug(ctx context.Context, slug string) (tenant.Tenant, error) {
	if s.cache != nil && s.cache.Enabled() {
		var row cachedTenantRow
		if ok, err := s.cache.GetJSON(ctx, s.cache.TenantSlugKey(slug), &row); err != nil {
			return tenant.Tenant{}, err
		} else if ok {
			return tenant.Tenant{ID: row.ID, Slug: row.Slug, Name: row.Name}, nil
		}
	}
	t, err := s.inner.ResolveBySlug(ctx, slug)
	if err != nil {
		return t, err
	}
	if s.cache != nil && s.cache.Enabled() {
		_ = s.cache.SetJSON(ctx, s.cache.TenantSlugKey(slug), cachedTenantRow{
			ID: t.ID, Slug: t.Slug, Name: t.Name,
		}, s.cache.Config().TenantTTL)
	}
	return t, nil
}
