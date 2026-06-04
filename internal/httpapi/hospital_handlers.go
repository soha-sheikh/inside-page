package httpapi

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"ipd/internal/emrpatient"
	"ipd/internal/notify"
	"ipd/internal/payment"
	"ipd/internal/store"
	"ipd/internal/tenant"
)

type hospitalHandlers struct {
	platform      *store.PlatformStore
	notifications *notify.Service
	payments      *payment.Service
}

func registerHospitalRoutes(v1 *gin.RouterGroup, platform *store.PlatformStore, notifications *notify.Service, payments *payment.Service) {
	h := &hospitalHandlers{platform: platform, notifications: notifications, payments: payments}
	registerOrgUnitRoutes(v1, h)
	registerClinicalRoutes(v1, h)
	v1.POST("/chains", h.createChain)
	v1.GET("/chains", h.listChains)
	v1.POST("/chains/:chain_id/hospitals", h.createHospital)
	v1.GET("/chains/:chain_id/hospitals", h.listHospitals)
	v1.GET("/hospitals/:hospital_id", h.getHospital)
	v1.POST("/hospitals/:hospital_id/patients/register", h.walkInRegister)
	v1.POST("/hospitals/:hospital_id/patients/import-csv", h.importCSV)
	v1.GET("/hospitals/:hospital_id/import-batches", h.listImportBatches)
	v1.GET("/hospitals/:hospital_id/patients", h.listPatients)
	v1.GET("/hospitals/:hospital_id/patients/:patient_id", h.getPatient)
	v1.PATCH("/hospitals/:hospital_id/patients/:patient_id/auth-user", h.patchPatientAuthUser)
	v1.DELETE("/hospitals/:hospital_id/patients/:patient_id", h.softDeletePatient)
	v1.POST("/hospitals/:hospital_id/patients/:patient_id/purge", h.hardPurgePatient)
	v1.POST("/hospitals/:hospital_id/patients/:patient_id/gdpr-anonymize", h.anonymizePatient)
	v1.GET("/import-batches/:batch_id", h.getImportBatch)

	v1.GET("/hospitals/:hospital_id/rbac/permissions-catalog", h.rbacPermissionCatalog)
	v1.GET("/hospitals/:hospital_id/rbac/my-permissions", h.getMyHospitalRBACPermissions)
	v1.GET("/hospitals/:hospital_id/rbac/roles", h.listHospitalRBACRoles)
	v1.POST("/hospitals/:hospital_id/rbac/roles", h.createHospitalRBACRole)
	v1.PATCH("/hospitals/:hospital_id/rbac/roles/:role_id", h.patchHospitalRBACRoleGrants)
	v1.GET("/hospitals/:hospital_id/rbac/roles/:role_id/grants", h.getHospitalRBACRoleGrants)
	v1.GET("/hospitals/:hospital_id/rbac/assignments", h.listHospitalRBACAssignments)
	v1.PUT("/hospitals/:hospital_id/rbac/users/:user_id/roles", h.replaceHospitalUserRoles)

	registerHMSModuleRoutes(v1, h)
	registerFinanceRoutes(v1, h.platform)
}

// CreateChainRequestBody is the JSON body for POST /v1/chains.
type CreateChainRequestBody struct {
	Slug string `json:"slug" binding:"required"`
	Name string `json:"name" binding:"required"`
}

// @Summary Create hospital chain
// @Description Creates a hospital chain (corporate group) under the current tenant.
// @Tags hospital
// @Accept json
// @Produce json
// @Param X-Tenant-Slug header string true "Tenant slug"
// @Param body body CreateChainRequestBody true "Chain"
// @Success 201 {object} map[string]interface{}
// @Router /v1/chains [post]
func (h *hospitalHandlers) createChain(c *gin.Context) {
	if !requirePlatformAdmin(c) {
		return
	}
	t, err := tenant.FromContext(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tenant context"})
		return
	}
	var req CreateChainRequestBody
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	chain, err := h.platform.CreateChain(c.Request.Context(), t.ID, req.Slug, req.Name)
	if err != nil {
		log.Printf("WARN %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
		return
	}
	c.JSON(http.StatusCreated, chain)
}

// @Summary List hospital chains
// @Tags hospital
// @Produce json
// @Param X-Tenant-Slug header string true "Tenant slug"
// @Success 200 {array} store.HospitalChain
// @Router /v1/chains [get]
func (h *hospitalHandlers) listChains(c *gin.Context) {
	if !requireTenantMember(c) {
		return
	}
	t, err := tenant.FromContext(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tenant context"})
		return
	}
	chains, err := h.platform.ListChains(c.Request.Context(), t.ID)
	if err != nil {
		log.Printf("ERROR %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}
	if chains == nil {
		chains = []store.HospitalChain{}
	}
	c.JSON(http.StatusOK, chains)
}

// CreateHospitalRequestBody is the JSON body for POST /v1/chains/{chain_id}/hospitals.
type CreateHospitalRequestBody struct {
	Name string `json:"name" binding:"required"`
	Code string `json:"code" binding:"required"`
}

// @Summary Create hospital
// @Tags hospital
// @Accept json
// @Produce json
// @Param X-Tenant-Slug header string true "Tenant slug"
// @Param chain_id path string true "Chain UUID"
// @Param body body CreateHospitalRequestBody true "Hospital"
// @Success 201 {object} store.Hospital
// @Router /v1/chains/{chain_id}/hospitals [post]
func (h *hospitalHandlers) createHospital(c *gin.Context) {
	if !requirePlatformAdmin(c) {
		return
	}
	t, err := tenant.FromContext(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tenant context"})
		return
	}
	chainID, err := uuid.Parse(c.Param("chain_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_chain_id"})
		return
	}
	var req CreateHospitalRequestBody
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	hosp, err := h.platform.CreateHospital(c.Request.Context(), t.ID, chainID, req.Name, req.Code)
	if err != nil {
		if errors.Is(err, store.ErrChainNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "chain_not_found"})
			return
		}
		log.Printf("WARN %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
		return
	}
	c.JSON(http.StatusCreated, hosp)
}

// @Summary List hospitals in a chain
// @Tags hospital
// @Produce json
// @Param X-Tenant-Slug header string true "Tenant slug"
// @Param chain_id path string true "Chain UUID"
// @Success 200 {array} store.Hospital
// @Router /v1/chains/{chain_id}/hospitals [get]
func (h *hospitalHandlers) listHospitals(c *gin.Context) {
	if !requireTenantMember(c) {
		return
	}
	t, err := tenant.FromContext(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tenant context"})
		return
	}
	chainID, err := uuid.Parse(c.Param("chain_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_chain_id"})
		return
	}
	list, err := h.platform.ListHospitals(c.Request.Context(), t.ID, chainID)
	if err != nil {
		if errors.Is(err, store.ErrChainNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "chain_not_found"})
			return
		}
		log.Printf("ERROR %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}
	if list == nil {
		list = []store.Hospital{}
	}
	c.JSON(http.StatusOK, list)
}

// @Summary Get hospital
// @Tags hospital
// @Produce json
// @Param X-Tenant-Slug header string true "Tenant slug"
// @Param hospital_id path string true "Hospital UUID"
// @Success 200 {object} map[string]interface{}
// @Router /v1/hospitals/{hospital_id} [get]
func (h *hospitalHandlers) getHospital(c *gin.Context) {
	if !requireHospitalStaff(c) {
		return
	}
	t, err := tenant.FromContext(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tenant context"})
		return
	}
	hospitalID, err := uuid.Parse(c.Param("hospital_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_hospital_id"})
		return
	}
	hosp, chain, err := h.platform.GetHospital(c.Request.Context(), hospitalID, t.ID)
	if err != nil {
		if errors.Is(err, store.ErrHospitalNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "hospital_not_found"})
			return
		}
		log.Printf("ERROR %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"hospital": hosp, "chain": chain})
}

type walkInRequest struct {
	AuthUserID             *string `json:"auth_user_id"`
	ExternalRegistrationNo *string `json:"external_registration_no"`
	DisplayName            string  `json:"display_name" binding:"required"`
	Phone                  string  `json:"phone"`
	DateOfBirth            *string `json:"date_of_birth"`
	Gender                 string  `json:"gender"`
	AddressLine            *string `json:"address_line"`
	AreaName               *string `json:"area_name"`
	CityName               *string `json:"city_name"`
	StateName              *string `json:"state_name"`
	CountryName            *string `json:"country_name"`
	Pincode                *string `json:"pincode"`
	IdentityType           *string `json:"identity_type"`
	IdentityNumber         *string `json:"identity_number"`
	RegistrationType       *string `json:"registration_type"`
	ContactEmail           string  `json:"contact_email"`
}

func parseDOBPtr(s *string) (*time.Time, error) {
	if s == nil {
		return nil, nil
	}
	v := strings.TrimSpace(*s)
	if v == "" {
		return nil, nil
	}
	layouts := []string{time.DateOnly, time.RFC3339, "02/01/2006"}
	for _, l := range layouts {
		if t, err := time.ParseInLocation(l, v, time.UTC); err == nil {
			return &t, nil
		}
	}
	return nil, fmt.Errorf("invalid date_of_birth %q", v)
}

// @Summary Walk-in patient registration
// @Description Real-time single patient registration at a hospital (optional EMR/MRN if already issued).
// @Tags patient
// @Accept json
// @Produce json
// @Param X-Tenant-Slug header string true "Tenant slug"
// @Param hospital_id path string true "Hospital UUID"
// @Param body body walkInRequest true "Patient"
// @Success 201 {object} store.Patient
// @Router /v1/hospitals/{hospital_id}/patients/register [post]
func (h *hospitalHandlers) walkInRegister(c *gin.Context) {
	if !requireHospitalStaff(c) {
		return
	}
	t, err := tenant.FromContext(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tenant context"})
		return
	}
	hospitalID, err := uuid.Parse(c.Param("hospital_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_hospital_id"})
		return
	}
	var req walkInRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	dob, err := parseDOBPtr(req.DateOfBirth)
	if err != nil {
		log.Printf("WARN %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
		return
	}
	in := store.WalkInPatientInput{
		ExternalRegistrationNo: req.ExternalRegistrationNo,
		DisplayName:            req.DisplayName,
		Phone:                  req.Phone,
		DateOfBirth:            dob,
		Gender:                 req.Gender,
		AddressLine:            req.AddressLine,
		AreaName:               req.AreaName,
		CityName:               req.CityName,
		StateName:              req.StateName,
		CountryName:            req.CountryName,
		Pincode:                req.Pincode,
		IdentityType:           req.IdentityType,
		IdentityNumber:         req.IdentityNumber,
		RegistrationType:       req.RegistrationType,
		ContactEmail:           req.ContactEmail,
	}
	if req.AuthUserID != nil && strings.TrimSpace(*req.AuthUserID) != "" {
		uid, err := uuid.Parse(strings.TrimSpace(*req.AuthUserID))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_auth_user_id"})
			return
		}
		in.AuthUserID = &uid
	}
	pat, err := h.platform.RegisterWalkInPatient(c.Request.Context(), t.ID, hospitalID, in)
	if err != nil {
		if errors.Is(err, store.ErrHospitalNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "hospital_not_found"})
			return
		}
		if errors.Is(err, store.ErrDuplicateMRN) {
			c.JSON(http.StatusConflict, gin.H{"error": "duplicate_registration_no"})
			return
		}
		log.Printf("WARN %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
		return
	}
	c.JSON(http.StatusCreated, pat)
}

// @Summary Bulk patient import (EMR CSV)
// @Description Multipart upload of EMR export CSV (same columns as typical Patient Data sheet).
// @Tags patient
// @Accept multipart/form-data
// @Produce json
// @Param X-Tenant-Slug header string true "Tenant slug"
// @Param hospital_id path string true "Hospital UUID"
// @Param file formData file true "CSV file"
// @Param async formData string false "Set to 1 for async import (202 + batch_id; poll GET /v1/import-batches/{id})"
// @Success 200 {object} store.ImportBatchResult
// @Success 202 {object} map[string]interface{} "async_accepted"
// @Router /v1/hospitals/{hospital_id}/patients/import-csv [post]
func (h *hospitalHandlers) importCSV(c *gin.Context) {
	if !requireHospitalStaff(c) {
		return
	}
	t, err := tenant.FromContext(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tenant context"})
		return
	}
	hospitalID, err := uuid.Parse(c.Param("hospital_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_hospital_id"})
		return
	}
	fh, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing_file", "detail": "use multipart field name \"file\""})
		return
	}
	f, err := fh.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "open_upload"})
		return
	}
	defer f.Close()

	rows, parseErrs := emrpatient.ReadAll(f)
	pe := len(parseErrs)

	if _, err := h.platform.HospitalForTenant(c.Request.Context(), hospitalID, t.ID); err != nil {
		if errors.Is(err, store.ErrHospitalNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "hospital_not_found"})
			return
		}
		log.Printf("ERROR %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}

	async := strings.TrimSpace(c.Query("async")) == "1" || strings.TrimSpace(c.PostForm("async")) == "1"
	if async {
		batchID, err := h.platform.CreatePendingImportBatch(c.Request.Context(), t.ID, hospitalID, fh.Filename, len(rows), pe)
		if err != nil {
			log.Printf("ERROR %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
			return
		}
		bid := batchID
		rCopy := rows
		peCopy := pe
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
			defer cancel()
			_ = h.platform.ExecuteImportBatch(ctx, bid, rCopy, peCopy)
		}()
		c.JSON(http.StatusAccepted, gin.H{
			"batch_id": bid.String(),
			"status":   "pending",
			"poll_url": fmt.Sprintf("/v1/import-batches/%s", bid.String()),
		})
		return
	}

	res, err := h.platform.ImportPatientsFromEMR(c.Request.Context(), t.ID, hospitalID, fh.Filename, rows, pe)
	if err != nil {
		if errors.Is(err, store.ErrHospitalNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "hospital_not_found"})
			return
		}
		log.Printf("ERROR %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}
	c.JSON(http.StatusOK, res)
}

// @Summary List patients at hospital
// @Tags patient
// @Produce json
// @Param X-Tenant-Slug header string true "Tenant slug"
// @Param hospital_id path string true "Hospital UUID"
// @Param limit query int false "Page size (max 500, default 50)"
// @Param offset query int false "Offset"
// @Param q query string false "Search display name, MRN, phone, or contact email (substring)"
// @Success 200 {array} store.Patient
// @Router /v1/hospitals/{hospital_id}/patients [get]
func (h *hospitalHandlers) listPatients(c *gin.Context) {
	if !requireHospitalStaff(c) {
		return
	}
	t, err := tenant.FromContext(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tenant context"})
		return
	}
	hospitalID, err := uuid.Parse(c.Param("hospital_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_hospital_id"})
		return
	}
	limit, _ := strconv.Atoi(c.Query("limit"))
	offset, _ := strconv.Atoi(c.Query("offset"))
	q := strings.TrimSpace(c.Query("q"))
	list, err := h.platform.ListPatients(c.Request.Context(), t.ID, hospitalID, limit, offset, q)
	if err != nil {
		if errors.Is(err, store.ErrHospitalNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "hospital_not_found"})
			return
		}
		log.Printf("ERROR %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}
	if list == nil {
		list = []store.Patient{}
	}
	c.JSON(http.StatusOK, list)
}

// @Summary Get one patient (admin or linked auth user when JWT enforced)
// @Tags patient
// @Produce json
// @Param X-Tenant-Slug header string true "Tenant slug"
// @Param hospital_id path string true "Hospital UUID"
// @Param patient_id path string true "Patient UUID"
// @Success 200 {object} store.Patient
// @Router /v1/hospitals/{hospital_id}/patients/{patient_id} [get]
func (h *hospitalHandlers) getPatient(c *gin.Context) {
	t, err := tenant.FromContext(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tenant context"})
		return
	}
	hospitalID, err := uuid.Parse(c.Param("hospital_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_hospital_id"})
		return
	}
	patientID, err := uuid.Parse(c.Param("patient_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_patient_id"})
		return
	}
	p, err := h.platform.GetPatient(c.Request.Context(), t.ID, hospitalID, patientID)
	if err != nil {
		if errors.Is(err, store.ErrHospitalNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "hospital_not_found"})
			return
		}
		if errors.Is(err, store.ErrPatientNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "patient_not_found"})
			return
		}
		log.Printf("ERROR %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}
	if !hospitalStaffOrLinkedPatient(c, p.AuthUserID) {
		return
	}
	c.JSON(http.StatusOK, p)
}

// PatchPatientAuthUserRequestBody links a patient row to an auth service user id.
type PatchPatientAuthUserRequestBody struct {
	AuthUserID string `json:"auth_user_id" binding:"required"`
}

// @Summary Link patient to auth user id (platform admin only when JWT enforced)
// @Tags patient
// @Accept json
// @Produce json
// @Param X-Tenant-Slug header string true "Tenant slug"
// @Param hospital_id path string true "Hospital UUID"
// @Param patient_id path string true "Patient UUID"
// @Param body body PatchPatientAuthUserRequestBody true "Auth user UUID"
// @Success 204 "No Content"
// @Router /v1/hospitals/{hospital_id}/patients/{patient_id}/auth-user [patch]
func (h *hospitalHandlers) patchPatientAuthUser(c *gin.Context) {
	if !requirePlatformAdmin(c) {
		return
	}
	t, err := tenant.FromContext(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tenant context"})
		return
	}
	hospitalID, err := uuid.Parse(c.Param("hospital_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_hospital_id"})
		return
	}
	patientID, err := uuid.Parse(c.Param("patient_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_patient_id"})
		return
	}
	var body PatchPatientAuthUserRequestBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	authUID, err := uuid.Parse(strings.TrimSpace(body.AuthUserID))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_auth_user_id"})
		return
	}
	if err := h.platform.LinkPatientAuthUser(c.Request.Context(), t.ID, hospitalID, patientID, authUID); err != nil {
		if errors.Is(err, store.ErrHospitalNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "hospital_not_found"})
			return
		}
		if errors.Is(err, store.ErrPatientNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "patient_not_found"})
			return
		}
		log.Printf("ERROR %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}
	c.Status(http.StatusNoContent)
}

// @Summary Soft-delete patient (admin or linked user when JWT enforced)
// @Tags patient
// @Param X-Tenant-Slug header string true "Tenant slug"
// @Param hospital_id path string true "Hospital UUID"
// @Param patient_id path string true "Patient UUID"
// @Success 204 "No Content"
// @Router /v1/hospitals/{hospital_id}/patients/{patient_id} [delete]
func (h *hospitalHandlers) softDeletePatient(c *gin.Context) {
	t, err := tenant.FromContext(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tenant context"})
		return
	}
	hospitalID, err := uuid.Parse(c.Param("hospital_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_hospital_id"})
		return
	}
	patientID, err := uuid.Parse(c.Param("patient_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_patient_id"})
		return
	}
	p, err := h.platform.GetPatient(c.Request.Context(), t.ID, hospitalID, patientID)
	if err != nil {
		if errors.Is(err, store.ErrHospitalNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "hospital_not_found"})
			return
		}
		if errors.Is(err, store.ErrPatientNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "patient_not_found"})
			return
		}
		log.Printf("ERROR %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}
	if !patientWriteAllowed(c, p.AuthUserID) {
		return
	}
	if err := h.platform.SoftDeletePatient(c.Request.Context(), t.ID, hospitalID, patientID); err != nil {
		log.Printf("ERROR %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}
	c.Status(http.StatusNoContent)
}

// PurgePatientRequestBody must set confirm to the literal purge.
type PurgePatientRequestBody struct {
	Confirm string `json:"confirm" binding:"required"`
}

// @Summary Hard-delete patient row (platform admin only when JWT enforced)
// @Tags patient
// @Accept json
// @Param X-Tenant-Slug header string true "Tenant slug"
// @Param hospital_id path string true "Hospital UUID"
// @Param patient_id path string true "Patient UUID"
// @Param body body PurgePatientRequestBody true "Confirm purge"
// @Success 204 "No Content"
// @Router /v1/hospitals/{hospital_id}/patients/{patient_id}/purge [post]
func (h *hospitalHandlers) hardPurgePatient(c *gin.Context) {
	if !requirePlatformAdmin(c) {
		return
	}
	t, err := tenant.FromContext(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tenant context"})
		return
	}
	hospitalID, err := uuid.Parse(c.Param("hospital_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_hospital_id"})
		return
	}
	patientID, err := uuid.Parse(c.Param("patient_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_patient_id"})
		return
	}
	var body PurgePatientRequestBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	if strings.TrimSpace(body.Confirm) != "purge" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "confirm_must_be_purge"})
		return
	}
	if err := h.platform.HardDeletePatient(c.Request.Context(), t.ID, hospitalID, patientID); err != nil {
		if errors.Is(err, store.ErrPatientNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "patient_not_found"})
			return
		}
		log.Printf("ERROR %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}
	c.Status(http.StatusNoContent)
}

// AnonymizePatientRequestBody must set confirm to ANONYMIZE_PATIENT.
type AnonymizePatientRequestBody struct {
	Confirm string `json:"confirm" binding:"required"`
}

// @Summary Anonymize patient demographics (admin or linked user when JWT enforced)
// @Tags patient
// @Accept json
// @Param X-Tenant-Slug header string true "Tenant slug"
// @Param hospital_id path string true "Hospital UUID"
// @Param patient_id path string true "Patient UUID"
// @Param body body AnonymizePatientRequestBody true "Confirm"
// @Success 204 "No Content"
// @Router /v1/hospitals/{hospital_id}/patients/{patient_id}/gdpr-anonymize [post]
func (h *hospitalHandlers) anonymizePatient(c *gin.Context) {
	t, err := tenant.FromContext(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tenant context"})
		return
	}
	hospitalID, err := uuid.Parse(c.Param("hospital_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_hospital_id"})
		return
	}
	patientID, err := uuid.Parse(c.Param("patient_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_patient_id"})
		return
	}
	var body AnonymizePatientRequestBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	if strings.TrimSpace(body.Confirm) != "ANONYMIZE_PATIENT" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_confirm"})
		return
	}
	p, err := h.platform.GetPatient(c.Request.Context(), t.ID, hospitalID, patientID)
	if err != nil {
		if errors.Is(err, store.ErrHospitalNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "hospital_not_found"})
			return
		}
		if errors.Is(err, store.ErrPatientNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "patient_not_found"})
			return
		}
		log.Printf("ERROR %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}
	if !patientWriteAllowed(c, p.AuthUserID) {
		return
	}
	if err := h.platform.AnonymizePatientGDPR(c.Request.Context(), t.ID, hospitalID, patientID); err != nil {
		log.Printf("ERROR %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}
	c.Status(http.StatusNoContent)
}

// @Summary Poll import batch status
// @Tags patient
// @Produce json
// @Param X-Tenant-Slug header string true "Tenant slug"
// @Param batch_id path string true "Batch UUID"
// @Success 200 {object} store.ImportBatchStatus
// @Router /v1/import-batches/{batch_id} [get]
func (h *hospitalHandlers) getImportBatch(c *gin.Context) {
	if !requireTenantMember(c) {
		return
	}
	t, err := tenant.FromContext(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tenant context"})
		return
	}
	batchID, err := uuid.Parse(c.Param("batch_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_batch_id"})
		return
	}
	st, err := h.platform.GetImportBatch(c.Request.Context(), t.ID, batchID)
	if err != nil {
		if errors.Is(err, store.ErrImportBatchNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "import_batch_not_found"})
			return
		}
		log.Printf("ERROR %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}
	c.JSON(http.StatusOK, st)
}

// @Summary List import batches for one hospital
// @Tags patient
// @Produce json
// @Param X-Tenant-Slug header string true "Tenant slug"
// @Param hospital_id path string true "Hospital UUID"
// @Param status query string false "Optional status filter"
// @Param limit query int false "Max rows (default 50, max 200)"
// @Success 200 {array} store.ImportBatchStatus
// @Router /v1/hospitals/{hospital_id}/import-batches [get]
func (h *hospitalHandlers) listImportBatches(c *gin.Context) {
	if !requireHospitalStaff(c) {
		return
	}
	t, err := tenant.FromContext(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "tenant context"})
		return
	}
	hospitalID, err := uuid.Parse(c.Param("hospital_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_hospital_id"})
		return
	}
	status := strings.TrimSpace(c.Query("status"))
	limit, _ := strconv.Atoi(c.Query("limit"))
	list, err := h.platform.ListImportBatches(c.Request.Context(), t.ID, hospitalID, status, limit)
	if err != nil {
		log.Printf("ERROR %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}
	if list == nil {
		list = []store.ImportBatchStatus{}
	}
	c.JSON(http.StatusOK, list)
}
