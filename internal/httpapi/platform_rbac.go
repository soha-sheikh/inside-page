package httpapi

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"ipd/internal/store"
)

// Platform JWT role names (must match auth DB users.role CHECK and JWT claim).
const (
	PlatformRoleUser     = "user"
	PlatformRoleAdmin    = "admin"
	PlatformRoleStaff    = "staff"
	PlatformRoleBilling  = "billing"
	PlatformRoleLab      = "lab"
	PlatformRoleDoctor   = "doctor"
	PlatformRoleNurse    = "nurse"
	PlatformRolePharmacy = "pharmacy"
	PlatformRoleBoard    = "board"
)

func platformRoleString(c *gin.Context) string {
	v, ok := c.Get(platformAuthRoleKey)
	if !ok {
		return ""
	}
	s, _ := v.(string)
	return strings.TrimSpace(strings.ToLower(s))
}

func isHospitalOperationalRole(role string) bool {
	switch role {
	case PlatformRoleAdmin, PlatformRoleStaff, PlatformRoleBilling, PlatformRoleLab,
		PlatformRoleDoctor, PlatformRoleNurse, PlatformRolePharmacy, PlatformRoleBoard:
		return true
	default:
		return false
	}
}

// requireTenantMember allows unauthenticated local dev (JWT off) or any
// authenticated principal that already passed tenantAccessMiddleware.
func requireTenantMember(c *gin.Context) bool {
	if !platformJWTEnforced(c) {
		return true
	}
	if _, ok := platformAuthUserID(c); ok {
		return true
	}
	c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
	return false
}

// requireHospitalStaff allows unauthenticated local dev (JWT off), platform admin,
// or hospital-scoped RBAC permission core.hospital_staff (from assignments at this site).
func requireHospitalStaff(c *gin.Context) bool {
	if !platformJWTEnforced(c) {
		return true
	}
	if platformIsAdmin(c) {
		return true
	}
	if ps, ok := hospitalRBACPermSet(c); ok {
		if _, has := ps[store.PermHospitalStaff]; has {
			return true
		}
	}
	c.JSON(http.StatusForbidden, gin.H{
		"error":    "forbidden",
		"detail":   "hospital staff permission required at this hospital",
		"rbac":     "require_hospital_staff",
		"got_role": platformRoleString(c),
	})
	return false
}

// hospitalStaffOrLinkedPatient allows platform admin or hospital-scoped staff to act on any patient,
// or a normal user only when JWT sub matches patients.auth_user_id.
func hospitalStaffOrLinkedPatient(c *gin.Context, patientAuthUserID *uuid.UUID) bool {
	if !platformJWTEnforced(c) {
		return true
	}
	if platformIsAdmin(c) {
		return true
	}
	if ps, ok := hospitalRBACPermSet(c); ok {
		if _, has := ps[store.PermHospitalStaff]; has {
			return true
		}
	}
	uid, ok := platformAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return false
	}
	if patientAuthUserID != nil && *patientAuthUserID == uid {
		return true
	}
	c.JSON(http.StatusForbidden, gin.H{
		"error":  "forbidden",
		"detail": "linked patient account or hospital staff role required",
		"rbac":   "hospital_staff_or_linked_patient",
	})
	return false
}

// requireBillingDesk allows local dev, platform admin, or core.billing_desk at this hospital.
func requireBillingDesk(c *gin.Context) bool {
	if !platformJWTEnforced(c) {
		return true
	}
	r := platformRoleString(c)
	if platformIsAdmin(c) {
		return true
	}
	if ps, ok := hospitalRBACPermSet(c); ok {
		if _, has := ps[store.PermBillingDesk]; has {
			return true
		}
	}
	c.JSON(http.StatusForbidden, gin.H{
		"error":    "forbidden",
		"detail":   "billing desk permission required at this hospital",
		"rbac":     "require_billing_desk",
		"got_role": r,
	})
	return false
}

// requireHospitalRbacManage allows local dev, platform admin JWT, or core.rbac_manage at this hospital.
func requireHospitalRbacManage(c *gin.Context) bool {
	if !platformJWTEnforced(c) {
		return true
	}
	if platformIsAdmin(c) {
		return true
	}
	if ps, ok := hospitalRBACPermSet(c); ok {
		if _, has := ps[store.PermRBACManage]; has {
			return true
		}
	}
	c.JSON(http.StatusForbidden, gin.H{
		"error":    "forbidden",
		"detail":   "hospital access administrator required (platform admin or core.rbac_manage at this site)",
		"rbac":     "require_hospital_rbac_manage",
		"got_role": platformRoleString(c),
	})
	return false
}
