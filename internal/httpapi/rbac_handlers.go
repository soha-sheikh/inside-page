package httpapi

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"ipd/internal/store"
	"ipd/internal/tenant"
)

type myHospitalRBACPermissionsResponse struct {
	AuthUserID     uuid.UUID `json:"auth_user_id"`
	HospitalID     uuid.UUID `json:"hospital_id"`
	PlatformAdmin  bool      `json:"platform_admin"`
	PermissionKeys []string  `json:"permission_keys"`
}

func (h *hospitalHandlers) getMyHospitalRBACPermissions(c *gin.Context) {
	t, err := tenant.FromContext(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tenant context"})
		return
	}
	hid, err := uuid.Parse(c.Param("hospital_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_hospital_id"})
		return
	}
	authUserID, ok := platformAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	keys, err := h.platform.UserHospitalRBACPermissionKeys(c.Request.Context(), t.ID, hid, authUserID)
	if err != nil {
		if errors.Is(err, store.ErrHospitalNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "hospital_not_found"})
			return
		}
		log.Printf("ERROR %s: %v", c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}
	if keys == nil {
		keys = []string{}
	}
	c.JSON(http.StatusOK, myHospitalRBACPermissionsResponse{
		AuthUserID:     authUserID,
		HospitalID:     hid,
		PlatformAdmin:  platformIsAdmin(c),
		PermissionKeys: keys,
	})
}

func (h *hospitalHandlers) rbacPermissionCatalog(c *gin.Context) {
	if !requireHospitalStaff(c) {
		return
	}
	type item struct {
		Key   string `json:"key"`
		Label string `json:"label"`
	}
	out := []item{
		{store.PermHospitalStaff, "Clinical & hospital operations (encounters, patients, OPD, nursing, ADT, beds, vitals, pharmacy queue, imports)"},
		{store.PermBillingDesk, "Billing desk (draft/issue invoices, catalog pricing, insurance claims & payers)"},
		{store.PermLabDesk, "Laboratory (result entry on lab orders)"},
		{store.PermPharmacyDesk, "Pharmacy (dispense / queue management)"},
		{store.PermRBACManage, "Hospital access control (create roles, edit grants, assign users at this site)"},
	}
	c.JSON(http.StatusOK, gin.H{"permissions": out})
}

func (h *hospitalHandlers) listHospitalRBACRoles(c *gin.Context) {
	if !requireHospitalStaff(c) {
		return
	}
	t, err := tenant.FromContext(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tenant context"})
		return
	}
	hid, err := uuid.Parse(c.Param("hospital_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_hospital_id"})
		return
	}
	list, err := h.platform.ListHospitalRBACRoles(c.Request.Context(), t.ID, hid)
	if err != nil {
		log.Printf("ERROR %s: %v", c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}
	if list == nil {
		list = []store.HospitalRBACRole{}
	}
	c.JSON(http.StatusOK, list)
}

type rbacCreateRoleBody struct {
	Name           string   `json:"name" binding:"required"`
	Slug           string   `json:"slug" binding:"required"`
	Description    string   `json:"description"`
	PermissionKeys []string `json:"permission_keys" binding:"required"`
}

func (h *hospitalHandlers) createHospitalRBACRole(c *gin.Context) {
	if !requireHospitalRbacManage(c) {
		return
	}
	t, err := tenant.FromContext(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tenant context"})
		return
	}
	hid, err := uuid.Parse(c.Param("hospital_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_hospital_id"})
		return
	}
	var body rbacCreateRoleBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	r, err := h.platform.CreateHospitalRBACRole(c.Request.Context(), t.ID, hid, store.CreateHospitalRBACRoleInput{
		Name:        body.Name,
		Slug:        body.Slug,
		Description: body.Description,
		Permissions: body.PermissionKeys,
	})
	if err != nil {
		if errors.Is(err, store.ErrHospitalRBACReservedSlug) || errors.Is(err, store.ErrHospitalRBACInvalidSlug) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		log.Printf("WARN %s: %v", c.Request.URL.Path, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request", "detail": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, r)
}

type rbacPatchRoleGrantsBody struct {
	PermissionKeys []string `json:"permission_keys" binding:"required"`
}

func (h *hospitalHandlers) patchHospitalRBACRoleGrants(c *gin.Context) {
	if !requireHospitalRbacManage(c) {
		return
	}
	t, err := tenant.FromContext(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tenant context"})
		return
	}
	hid, err := uuid.Parse(c.Param("hospital_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_hospital_id"})
		return
	}
	rid, err := uuid.Parse(c.Param("role_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_role_id"})
		return
	}
	var body rbacPatchRoleGrantsBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	r, err := h.platform.ReplaceHospitalRBACRoleGrants(c.Request.Context(), t.ID, hid, rid, body.PermissionKeys)
	if err != nil {
		if errors.Is(err, store.ErrHospitalRBACRoleNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "role_not_found"})
			return
		}
		log.Printf("WARN %s: %v", c.Request.URL.Path, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request", "detail": err.Error()})
		return
	}
	c.JSON(http.StatusOK, r)
}

func (h *hospitalHandlers) getHospitalRBACRoleGrants(c *gin.Context) {
	if !requireHospitalStaff(c) {
		return
	}
	t, err := tenant.FromContext(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tenant context"})
		return
	}
	hid, err := uuid.Parse(c.Param("hospital_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_hospital_id"})
		return
	}
	rid, err := uuid.Parse(c.Param("role_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_role_id"})
		return
	}
	keys, err := h.platform.GetHospitalRBACRoleGrants(c.Request.Context(), t.ID, hid, rid)
	if err != nil {
		if errors.Is(err, store.ErrHospitalRBACRoleNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "role_not_found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"permission_keys": keys})
}

func (h *hospitalHandlers) listHospitalRBACAssignments(c *gin.Context) {
	if !requireHospitalRbacManage(c) {
		return
	}
	t, err := tenant.FromContext(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tenant context"})
		return
	}
	hid, err := uuid.Parse(c.Param("hospital_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_hospital_id"})
		return
	}
	list, err := h.platform.ListHospitalRBACAssignments(c.Request.Context(), t.ID, hid)
	if err != nil {
		log.Printf("ERROR %s: %v", c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}
	if list == nil {
		list = []store.HospitalRBACAssignmentRow{}
	}
	c.JSON(http.StatusOK, gin.H{"assignments": list})
}

type rbacPutUserRolesBody struct {
	RoleIDs []string `json:"role_ids" binding:"required"`
}

func (h *hospitalHandlers) replaceHospitalUserRoles(c *gin.Context) {
	if !requireHospitalRbacManage(c) {
		return
	}
	t, err := tenant.FromContext(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tenant context"})
		return
	}
	hid, err := uuid.Parse(c.Param("hospital_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_hospital_id"})
		return
	}
	targetUser, err := uuid.Parse(c.Param("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_user_id"})
		return
	}
	var body rbacPutUserRolesBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	var roleIDs []uuid.UUID
	for _, s := range body.RoleIDs {
		id, err := uuid.Parse(strings.TrimSpace(s))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_role_id", "detail": s})
			return
		}
		roleIDs = append(roleIDs, id)
	}
	platformAdmin := platformIsAdmin(c)
	if err := h.platform.ReplaceHospitalUserRoleAssignments(c.Request.Context(), t.ID, hid, targetUser, roleIDs, platformAdmin); err != nil {
		log.Printf("WARN %s: %v", c.Request.URL.Path, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request", "detail": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
