package httpapi

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"ipd/internal/store"
	"ipd/internal/tenant"
)

func registerOrgUnitRoutes(v1 *gin.RouterGroup, h *hospitalHandlers) {
	v1.GET("/org-units", h.listOrgUnits)
	v1.POST("/org-units", h.createOrgUnit)
	v1.GET("/org-units/:org_unit_id", h.getOrgUnit)
	v1.DELETE("/org-units/:org_unit_id", h.deleteOrgUnit)
}

// CreateOrgUnitRequestBody is the JSON body for POST /v1/org-units.
type CreateOrgUnitRequestBody struct {
	Name string `json:"name" binding:"required"`
	Path string `json:"path" binding:"required"`
}

// @Summary List org units
// @Tags org_unit
// @Produce json
// @Param X-Tenant-Slug header string true "Tenant slug"
// @Success 200 {array} store.OrgUnit
// @Router /v1/org-units [get]
func (h *hospitalHandlers) listOrgUnits(c *gin.Context) {
	if !requireTenantMember(c) {
		return
	}
	t, err := tenant.FromContext(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tenant context"})
		return
	}
	list, err := h.platform.ListOrgUnits(c.Request.Context(), t.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if list == nil {
		list = []store.OrgUnit{}
	}
	c.JSON(http.StatusOK, list)
}

// @Summary Create org unit (platform admin when JWT enforced)
// @Tags org_unit
// @Accept json
// @Produce json
// @Param X-Tenant-Slug header string true "Tenant slug"
// @Param body body CreateOrgUnitRequestBody true "Org unit"
// @Success 201 {object} store.OrgUnit
// @Router /v1/org-units [post]
func (h *hospitalHandlers) createOrgUnit(c *gin.Context) {
	if !requirePlatformAdmin(c) {
		return
	}
	t, err := tenant.FromContext(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tenant context"})
		return
	}
	var req CreateOrgUnitRequestBody
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	u, err := h.platform.CreateOrgUnit(c.Request.Context(), t.ID, req.Name, req.Path)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, u)
}

// @Summary Get org unit
// @Tags org_unit
// @Produce json
// @Param X-Tenant-Slug header string true "Tenant slug"
// @Param org_unit_id path string true "Org unit UUID"
// @Success 200 {object} store.OrgUnit
// @Router /v1/org-units/{org_unit_id} [get]
func (h *hospitalHandlers) getOrgUnit(c *gin.Context) {
	if !requireTenantMember(c) {
		return
	}
	t, err := tenant.FromContext(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tenant context"})
		return
	}
	id, err := uuid.Parse(c.Param("org_unit_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_org_unit_id"})
		return
	}
	u, err := h.platform.GetOrgUnit(c.Request.Context(), t.ID, id)
	if err != nil {
		if errors.Is(err, store.ErrOrgUnitNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "org_unit_not_found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, u)
}

// @Summary Soft-delete org unit (platform admin when JWT enforced)
// @Tags org_unit
// @Param X-Tenant-Slug header string true "Tenant slug"
// @Param org_unit_id path string true "Org unit UUID"
// @Success 204 "No Content"
// @Router /v1/org-units/{org_unit_id} [delete]
func (h *hospitalHandlers) deleteOrgUnit(c *gin.Context) {
	if !requirePlatformAdmin(c) {
		return
	}
	t, err := tenant.FromContext(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tenant context"})
		return
	}
	id, err := uuid.Parse(c.Param("org_unit_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_org_unit_id"})
		return
	}
	if err := h.platform.SoftDeleteOrgUnit(c.Request.Context(), t.ID, id); err != nil {
		if errors.Is(err, store.ErrOrgUnitNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "org_unit_not_found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}
