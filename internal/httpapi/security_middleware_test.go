package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"ipd/internal/tenant"
)

type fakeTenantAccessChecker struct {
	allowed    bool
	err        error
	seenTenant uuid.UUID
	seenUser   uuid.UUID
}

func (f *fakeTenantAccessChecker) UserHasTenantAccess(ctx context.Context, tenantID, authUserID uuid.UUID) (bool, error) {
	_ = ctx
	f.seenTenant = tenantID
	f.seenUser = authUserID
	return f.allowed, f.err
}

func TestTenantAccessMiddleware_forbidsUserWithoutTenantMembership(t *testing.T) {
	tid := uuid.New()
	uid := uuid.New()
	checker := &fakeTenantAccessChecker{allowed: false}

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Request = c.Request.WithContext(tenant.WithContext(c.Request.Context(), tenant.Tenant{ID: tid, Slug: "demo"}))
		c.Set(platformAuthUserIDKey, uid)
		c.Set(platformAuthRoleKey, "staff")
		c.Next()
	})
	r.Use(tenantAccessMiddleware(checker))
	r.GET("/secure", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/secure", nil)
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusForbidden, w.Code)
	require.Contains(t, w.Body.String(), "require_tenant_access")
	require.Equal(t, tid, checker.seenTenant)
	require.Equal(t, uid, checker.seenUser)
}

func TestTenantAccessMiddleware_allowsScopedTenantUser(t *testing.T) {
	tid := uuid.New()
	uid := uuid.New()
	checker := &fakeTenantAccessChecker{allowed: true}

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Request = c.Request.WithContext(tenant.WithContext(c.Request.Context(), tenant.Tenant{ID: tid, Slug: "demo"}))
		c.Set(platformAuthUserIDKey, uid)
		c.Set(platformAuthRoleKey, "staff")
		c.Next()
	})
	r.Use(tenantAccessMiddleware(checker))
	r.GET("/secure", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/secure", nil)
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusNoContent, w.Code)
}

func TestRequireHospitalStaff_requiresHospitalScopedPermission(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set(platformAuthUserIDKey, uuid.New())
	c.Set(platformAuthRoleKey, "staff")

	ok := requireHospitalStaff(c)

	require.False(t, ok)
	require.Equal(t, http.StatusForbidden, w.Code)
	require.Contains(t, w.Body.String(), "require_hospital_staff")
}

func TestRequireBillingDesk_requiresHospitalScopedPermission(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set(platformAuthUserIDKey, uuid.New())
	c.Set(platformAuthRoleKey, "billing")

	ok := requireBillingDesk(c)

	require.False(t, ok)
	require.Equal(t, http.StatusForbidden, w.Code)
	require.Contains(t, w.Body.String(), "require_billing_desk")
}

func TestRequireHospitalStaff_allowsPlatformAdmin(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set(platformAuthUserIDKey, uuid.New())
	c.Set(platformAuthRoleKey, "admin")

	require.True(t, requireHospitalStaff(c))
	require.Equal(t, http.StatusOK, w.Code)
}

func TestRequireTenantMember_allowsAuthenticatedTenantUser(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set(platformAuthUserIDKey, uuid.New())
	c.Set(platformAuthRoleKey, "staff")

	require.True(t, requireTenantMember(c))
	require.Equal(t, http.StatusOK, w.Code)
}
