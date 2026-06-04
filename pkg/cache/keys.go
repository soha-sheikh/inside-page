package cache

import (
	"fmt"

	"github.com/google/uuid"
)

// TenantSlugKey is the cache key for tenant resolution by slug.
func (c *Cache) TenantSlugKey(slug string) string {
	return fmt.Sprintf("%s:tenant:slug:%s", c.cfg.KeyPrefix, slug)
}

// Config returns active cache configuration.
func (c *Cache) Config() Config {
	if c == nil {
		return Config{}
	}
	return c.cfg
}

func (c *Cache) tenantBySlugKey(slug string) string {
	return c.TenantSlugKey(slug)
}

func (c *Cache) tenantAccessKey(tenantID, userID uuid.UUID) string {
	return fmt.Sprintf("%s:authz:tenant_access:%s:%s", c.cfg.KeyPrefix, tenantID, userID)
}

func (c *Cache) hospitalRBACKey(tenantID, hospitalID, userID uuid.UUID) string {
	return fmt.Sprintf("%s:authz:rbac:%s:%s:%s", c.cfg.KeyPrefix, tenantID, hospitalID, userID)
}

func (c *Cache) hospitalRBACPrefix(tenantID, hospitalID uuid.UUID) string {
	return fmt.Sprintf("%s:authz:rbac:%s:%s:", c.cfg.KeyPrefix, tenantID, hospitalID)
}

func (c *Cache) tenantAuthzPrefix(tenantID uuid.UUID) string {
	return fmt.Sprintf("%s:authz:tenant_access:%s:", c.cfg.KeyPrefix, tenantID)
}
