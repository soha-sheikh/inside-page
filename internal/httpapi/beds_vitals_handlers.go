package httpapi

import (
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"ipd/internal/store"
	"ipd/internal/tenant"
)

type createBedBody struct {
	BedNumber string `json:"bed_number" binding:"required"`
}

func (h *hospitalHandlers) createBed(c *gin.Context) {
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
	careUnitID, err := uuid.Parse(c.Param("care_unit_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_care_unit_id"})
		return
	}
	var body createBedBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	bed, err := h.platform.CreateBed(c.Request.Context(), t.ID, hospitalID, careUnitID, body.BedNumber)
	if err != nil {
		if store.IsNotFound(err) {
			c.JSON(http.StatusNotFound, gin.H{"error": "care_unit_not_found"})
			return
		}
		log.Printf("WARN %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
		return
	}
	c.JSON(http.StatusCreated, bed)
}

func (h *hospitalHandlers) listBeds(c *gin.Context) {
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
	var cuID *uuid.UUID
	if v := strings.TrimSpace(c.Query("care_unit_id")); v != "" {
		u, err := uuid.Parse(v)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_care_unit_id"})
			return
		}
		cuID = &u
	}
	status := strings.TrimSpace(c.Query("status"))
	list, err := h.platform.ListBeds(c.Request.Context(), t.ID, hospitalID, cuID, status)
	if err != nil {
		log.Printf("ERROR %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}
	if list == nil {
		list = []store.Bed{}
	}
	c.JSON(http.StatusOK, list)
}

func (h *hospitalHandlers) getBedOccupancy(c *gin.Context) {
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
	summary, err := h.platform.GetBedOccupancy(c.Request.Context(), t.ID, hospitalID)
	if err != nil {
		log.Printf("ERROR %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}
	if summary == nil {
		summary = []store.BedOccupancySummary{}
	}
	c.JSON(http.StatusOK, summary)
}

type patchBedStatusBody struct {
	Status string `json:"status" binding:"required"`
}

func (h *hospitalHandlers) patchBedStatus(c *gin.Context) {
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
	bedID, err := uuid.Parse(c.Param("bed_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_bed_id"})
		return
	}
	var body patchBedStatusBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	bed, err := h.platform.UpdateBedStatus(c.Request.Context(), t.ID, hospitalID, bedID, body.Status)
	if err != nil {
		if err == store.ErrBedNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "bed_not_found"})
			return
		}
		log.Printf("WARN %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
		return
	}
	c.JSON(http.StatusOK, bed)
}

// --- Vitals ---

type recordVitalsBody struct {
	EncounterID     *string  `json:"encounter_id"`
	TemperatureC    *float64 `json:"temperature_c"`
	PulseBPM        *int     `json:"pulse_bpm"`
	BPSystolic      *int     `json:"bp_systolic"`
	BPDiastolic     *int     `json:"bp_diastolic"`
	RespiratoryRate *int     `json:"respiratory_rate"`
	SpO2Percent     *float64 `json:"spo2_percent"`
	WeightKg        *float64 `json:"weight_kg"`
	HeightCm        *float64 `json:"height_cm"`
	BloodSugarMgDl  *float64 `json:"blood_sugar_mg_dl"`
	Notes           *string  `json:"notes"`
	RecordedBy      *string  `json:"recorded_by"`
}

func (h *hospitalHandlers) recordVitals(c *gin.Context) {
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
	patientID, err := uuid.Parse(c.Param("patient_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_patient_id"})
		return
	}
	var body recordVitalsBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	in := store.VitalSignInput{
		TemperatureC:    body.TemperatureC,
		PulseBPM:        body.PulseBPM,
		BPSystolic:      body.BPSystolic,
		BPDiastolic:     body.BPDiastolic,
		RespiratoryRate: body.RespiratoryRate,
		SpO2Percent:     body.SpO2Percent,
		WeightKg:        body.WeightKg,
		HeightCm:        body.HeightCm,
		BloodSugarMgDl:  body.BloodSugarMgDl,
		Notes:           body.Notes,
		RecordedBy:      body.RecordedBy,
	}
	if body.EncounterID != nil && strings.TrimSpace(*body.EncounterID) != "" {
		u, err := uuid.Parse(strings.TrimSpace(*body.EncounterID))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_encounter_id"})
			return
		}
		in.EncounterID = &u
	}
	v, err := h.platform.RecordVitals(c.Request.Context(), t.ID, hospitalID, patientID, in)
	if err != nil {
		writePatientGetErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, v)
}

func (h *hospitalHandlers) listVitals(c *gin.Context) {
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
		writePatientGetErr(c, err)
		return
	}
	if !hospitalStaffOrLinkedPatient(c, p.AuthUserID) {
		return
	}
	var encID *uuid.UUID
	if v := strings.TrimSpace(c.Query("encounter_id")); v != "" {
		u, err := uuid.Parse(v)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_encounter_id"})
			return
		}
		encID = &u
	}
	limit, _ := strconv.Atoi(c.Query("limit"))
	list, err := h.platform.ListVitals(c.Request.Context(), t.ID, hospitalID, patientID, encID, limit)
	if err != nil {
		log.Printf("ERROR %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}
	if list == nil {
		list = []store.VitalSign{}
	}
	c.JSON(http.StatusOK, list)
}

// --- Discharge Summary ---

func (h *hospitalHandlers) getDischargeSummary(c *gin.Context) {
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
	encounterID, err := uuid.Parse(c.Param("encounter_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_encounter_id"})
		return
	}
	summary, err := h.platform.GetDischargeSummary(c.Request.Context(), t.ID, hospitalID, encounterID)
	if err != nil {
		writeEncounterErr(c, err)
		return
	}
	if !hospitalStaffOrLinkedPatient(c, summary.Patient.AuthUserID) {
		return
	}
	c.JSON(http.StatusOK, summary)
}
