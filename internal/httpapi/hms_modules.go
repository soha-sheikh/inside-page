package httpapi

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"ipd/internal/store"
	"ipd/internal/tenant"
)

func registerHMSModuleRoutes(v1 *gin.RouterGroup, h *hospitalHandlers) {
	v1.POST("/hospitals/:hospital_id/insurance/payers", h.createInsurancePayer)
	v1.GET("/hospitals/:hospital_id/insurance/payers", h.listInsurancePayers)
	v1.POST("/hospitals/:hospital_id/insurance/claims", h.createInsuranceClaim)
	v1.GET("/hospitals/:hospital_id/insurance/claims", h.listInsuranceClaims)
	v1.PATCH("/hospitals/:hospital_id/insurance/claims/:claim_id", h.patchInsuranceClaim)

	v1.POST("/hospitals/:hospital_id/opd/appointments", h.createOPDAppointment)
	v1.GET("/hospitals/:hospital_id/opd/appointments", h.listOPDAppointments)
	v1.PATCH("/hospitals/:hospital_id/opd/appointments/:appt_id", h.patchOPDAppointment)

	v1.POST("/hospitals/:hospital_id/encounters/:encounter_id/nursing-notes", h.createNursingNote)
	v1.GET("/hospitals/:hospital_id/encounters/:encounter_id/nursing-notes", h.listNursingNotes)

	v1.GET("/hospitals/:hospital_id/mis/summary", h.getMISSummary)
}

// --- Insurance ---

type createPayerBody struct {
	Name string `json:"name" binding:"required"`
	Code string `json:"code" binding:"required"`
}

func (h *hospitalHandlers) createInsurancePayer(c *gin.Context) {
	if !requireBillingDesk(c) {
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
	var body createPayerBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	p, err := h.platform.CreateInsurancePayer(c.Request.Context(), t.ID, hid, body.Name, body.Code)
	if err != nil {
		log.Printf("WARN %s: %v", c.Request.URL.Path, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
		return
	}
	c.JSON(http.StatusCreated, p)
}

func (h *hospitalHandlers) listInsurancePayers(c *gin.Context) {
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
	list, err := h.platform.ListInsurancePayers(c.Request.Context(), t.ID, hid)
	if err != nil {
		log.Printf("ERROR %s: %v", c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}
	if list == nil {
		list = []store.InsurancePayer{}
	}
	c.JSON(http.StatusOK, list)
}

type createClaimBody struct {
	PatientID       string  `json:"patient_id" binding:"required"`
	PayerID         string  `json:"payer_id" binding:"required"`
	BillID          *string `json:"bill_id"`
	ClaimAmountCents int    `json:"claim_amount_cents" binding:"required"`
	ExternalRef     *string `json:"external_ref"`
	Notes           *string `json:"notes"`
}

func (h *hospitalHandlers) createInsuranceClaim(c *gin.Context) {
	if !requireBillingDesk(c) {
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
	var body createClaimBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	pid, err := uuid.Parse(body.PatientID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_patient_id"})
		return
	}
	payerID, err := uuid.Parse(body.PayerID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_payer_id"})
		return
	}
	var billID *uuid.UUID
	if body.BillID != nil && strings.TrimSpace(*body.BillID) != "" {
		b, err := uuid.Parse(strings.TrimSpace(*body.BillID))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_bill_id"})
			return
		}
		billID = &b
	}
	cl, err := h.platform.CreateInsuranceClaim(c.Request.Context(), t.ID, hid, pid, payerID, billID, body.ClaimAmountCents, body.ExternalRef, body.Notes)
	if err != nil {
		writePatientGetErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, cl)
}

func (h *hospitalHandlers) listInsuranceClaims(c *gin.Context) {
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
	status := strings.TrimSpace(c.Query("status"))
	limit, _ := strconv.Atoi(c.Query("limit"))
	list, err := h.platform.ListInsuranceClaims(c.Request.Context(), t.ID, hid, status, limit)
	if err != nil {
		log.Printf("ERROR %s: %v", c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}
	if list == nil {
		list = []store.InsuranceClaim{}
	}
	c.JSON(http.StatusOK, list)
}

type patchClaimBody struct {
	Status string `json:"status" binding:"required"`
}

func (h *hospitalHandlers) patchInsuranceClaim(c *gin.Context) {
	if !requireBillingDesk(c) {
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
	cid, err := uuid.Parse(c.Param("claim_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_claim_id"})
		return
	}
	var body patchClaimBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	cl, err := h.platform.PatchInsuranceClaimStatus(c.Request.Context(), t.ID, hid, cid, body.Status)
	if err != nil {
		if errors.Is(err, store.ErrInsuranceClaimNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "claim_not_found"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
		return
	}
	c.JSON(http.StatusOK, cl)
}

// --- OPD ---

type createOPDBody struct {
	PatientID       *string `json:"patient_id"`
	ScheduledAt     string  `json:"scheduled_at" binding:"required"`
	DurationMinutes int     `json:"duration_minutes"`
	ChiefComplaint  *string `json:"chief_complaint"`
	Department      *string `json:"department"`
	ProviderName    *string `json:"provider_name"`
}

func (h *hospitalHandlers) createOPDAppointment(c *gin.Context) {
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
	var body createOPDBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	when, err := time.Parse(time.RFC3339, strings.TrimSpace(body.ScheduledAt))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_scheduled_at"})
		return
	}
	var pid *uuid.UUID
	if body.PatientID != nil && strings.TrimSpace(*body.PatientID) != "" {
		u, err := uuid.Parse(strings.TrimSpace(*body.PatientID))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_patient_id"})
			return
		}
		pid = &u
	}
	a, err := h.platform.CreateOPDAppointment(c.Request.Context(), t.ID, hid, pid, when, body.DurationMinutes, body.ChiefComplaint, body.Department, body.ProviderName)
	if err != nil {
		writePatientGetErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, a)
}

func (h *hospitalHandlers) listOPDAppointments(c *gin.Context) {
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
	limit, _ := strconv.Atoi(c.Query("limit"))
	var from, to *time.Time
	if fs, ts := c.Query("from"), c.Query("to"); fs != "" && ts != "" {
		f, err := time.Parse(time.RFC3339, fs)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_from"})
			return
		}
		tm, err := time.Parse(time.RFC3339, ts)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_to"})
			return
		}
		from, to = &f, &tm
	}
	list, err := h.platform.ListOPDAppointments(c.Request.Context(), t.ID, hid, from, to, limit)
	if err != nil {
		log.Printf("ERROR %s: %v", c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}
	if list == nil {
		list = []store.OPDAppointment{}
	}
	c.JSON(http.StatusOK, list)
}

type patchOPDBody struct {
	Status string `json:"status" binding:"required"`
}

func (h *hospitalHandlers) patchOPDAppointment(c *gin.Context) {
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
	aid, err := uuid.Parse(c.Param("appt_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_appt_id"})
		return
	}
	var body patchOPDBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	a, err := h.platform.PatchOPDAppointmentStatus(c.Request.Context(), t.ID, hid, aid, body.Status)
	if err != nil {
		if errors.Is(err, store.ErrOPDAppointmentNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "appointment_not_found"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
		return
	}
	c.JSON(http.StatusOK, a)
}

// --- Nursing ---

type nursingNoteBody struct {
	NoteText           string  `json:"note_text" binding:"required"`
	NoteType           string  `json:"note_type"`
	RecordedByDisplay  *string `json:"recorded_by_display"`
}

func (h *hospitalHandlers) createNursingNote(c *gin.Context) {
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
	eid, err := uuid.Parse(c.Param("encounter_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_encounter_id"})
		return
	}
	var body nursingNoteBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	n, err := h.platform.CreateNursingNote(c.Request.Context(), t.ID, hid, eid, body.NoteText, body.NoteType, body.RecordedByDisplay)
	if err != nil {
		writeEncounterErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, n)
}

func (h *hospitalHandlers) listNursingNotes(c *gin.Context) {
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
	eid, err := uuid.Parse(c.Param("encounter_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_encounter_id"})
		return
	}
	e, err := h.platform.GetEncounter(c.Request.Context(), t.ID, hid, eid)
	if err != nil {
		writeEncounterErr(c, err)
		return
	}
	p, err := h.platform.GetPatient(c.Request.Context(), t.ID, hid, e.PatientID)
	if err != nil {
		writePatientGetErr(c, err)
		return
	}
	if !hospitalStaffOrLinkedPatient(c, p.AuthUserID) {
		return
	}
	limit, _ := strconv.Atoi(c.Query("limit"))
	list, err := h.platform.ListNursingNotes(c.Request.Context(), t.ID, hid, eid, limit)
	if err != nil {
		log.Printf("ERROR %s: %v", c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}
	if list == nil {
		list = []store.NursingNote{}
	}
	c.JSON(http.StatusOK, list)
}

func (h *hospitalHandlers) getMISSummary(c *gin.Context) {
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
	m, err := h.platform.GetHospitalMISSummary(c.Request.Context(), t.ID, hid)
	if err != nil {
		log.Printf("ERROR %s: %v", c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}
	c.JSON(http.StatusOK, m)
}
