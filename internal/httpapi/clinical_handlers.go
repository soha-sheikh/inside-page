package httpapi

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"ipd/internal/notify"
	"ipd/internal/store"
	"ipd/internal/tenant"
)

func registerClinicalRoutes(v1 *gin.RouterGroup, h *hospitalHandlers) {
	v1.POST("/hospitals/:hospital_id/service-catalog", h.createServiceCatalogItem)
	v1.GET("/hospitals/:hospital_id/service-catalog", h.listServiceCatalog)

	v1.GET("/hospitals/:hospital_id/care-units", h.listCareUnits)
	v1.POST("/hospitals/:hospital_id/care-units", h.createCareUnit)
	v1.POST("/hospitals/:hospital_id/encounters/:encounter_id/transfer", h.transferEncounter)
	v1.GET("/hospitals/:hospital_id/encounters/:encounter_id/location-events", h.listEncounterLocationEvents)

	v1.POST("/hospitals/:hospital_id/patients/:patient_id/encounters", h.createEncounter)
	v1.GET("/hospitals/:hospital_id/patients/:patient_id/encounters", h.listEncounters)
	v1.POST("/hospitals/:hospital_id/encounters/:encounter_id/discharge", h.dischargeEncounter)

	v1.POST("/hospitals/:hospital_id/patients/:patient_id/lab-orders", h.createLabOrder)
	v1.GET("/hospitals/:hospital_id/patients/:patient_id/lab-orders", h.listLabOrders)
	v1.PATCH("/hospitals/:hospital_id/lab-orders/:lab_order_id/result", h.completeLabOrder)

	v1.POST("/hospitals/:hospital_id/patients/:patient_id/pharmacy-orders", h.createPharmacyOrder)
	v1.GET("/hospitals/:hospital_id/patients/:patient_id/pharmacy-orders", h.listPatientPharmacyOrders)
	v1.GET("/hospitals/:hospital_id/pharmacy-orders", h.listHospitalPharmacyOrders)
	v1.PATCH("/hospitals/:hospital_id/pharmacy-orders/:pharmacy_order_id", h.patchPharmacyOrder)

	v1.POST("/hospitals/:hospital_id/patients/:patient_id/bills", h.createBill)
	v1.GET("/hospitals/:hospital_id/patients/:patient_id/bills", h.listPatientBills)
	v1.GET("/hospitals/:hospital_id/bills/:bill_id", h.getBillDocument)
	v1.POST("/hospitals/:hospital_id/bills/:bill_id/issue", h.issueBill)
	v1.POST("/hospitals/:hospital_id/bills/:bill_id/payments", h.recordCashPayment)
	registerPaymentRoutes(v1, h)

	v1.POST("/hospitals/:hospital_id/care-units/:care_unit_id/beds", h.createBed)
	v1.GET("/hospitals/:hospital_id/beds", h.listBeds)
	v1.GET("/hospitals/:hospital_id/bed-occupancy", h.getBedOccupancy)
	v1.PATCH("/hospitals/:hospital_id/beds/:bed_id/status", h.patchBedStatus)
	v1.POST("/hospitals/:hospital_id/encounters/:encounter_id/bed-assignment", h.assignEncounterToBed)
	v1.DELETE("/hospitals/:hospital_id/encounters/:encounter_id/bed-assignment", h.releaseEncounterFromBed)
	v1.GET("/hospitals/:hospital_id/ot-utilization", h.listOTUtilization)

	v1.POST("/hospitals/:hospital_id/patients/:patient_id/vitals", h.recordVitals)
	v1.GET("/hospitals/:hospital_id/patients/:patient_id/vitals", h.listVitals)

	v1.GET("/hospitals/:hospital_id/encounters/:encounter_id/discharge-summary", h.getDischargeSummary)
}

type createEncounterBody struct {
	ClinicalNotes         *string `json:"clinical_notes"`
	CareUnitID            *string `json:"care_unit_id"`
	AdmissionType         *string `json:"admission_type"`
	SourceOpdAppointmentID *string `json:"source_opd_appointment_id"`
}

type transferEncounterBody struct {
	ToCareUnitID string  `json:"to_care_unit_id" binding:"required"`
	Note         *string `json:"note"`
}

type createCareUnitBody struct {
	UnitType    string `json:"unit_type" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Code        string `json:"code" binding:"required"`
	BedCapacity *int   `json:"bed_capacity"`
}

type createPharmacyOrderBody struct {
	EncounterID       *string  `json:"encounter_id"`
	ServiceCatalogID  *string  `json:"service_catalog_id"`
	DrugCode          *string  `json:"drug_code"`
	DrugName          string   `json:"drug_name"`
	Dose              *string  `json:"dose"`
	Route             *string  `json:"route"`
	Frequency         *string  `json:"frequency"`
	QuantityOrdered   *float64 `json:"quantity_ordered"`
	Unit              string   `json:"unit"`
}

type patchPharmacyOrderBody struct {
	Status         string  `json:"status" binding:"required"`
	PharmacistNote *string `json:"pharmacist_note"`
}

type dischargeEncounterBody struct {
	ClinicalNotes *string `json:"clinical_notes"`
}

type assignEncounterBedBody struct {
	BedID string `json:"bed_id" binding:"required"`
}

type createLabOrderBody struct {
	EncounterID      *string `json:"encounter_id"`
	ServiceCatalogID *string `json:"service_catalog_id"`
	TestCode         string  `json:"test_code"`
	TestName         string  `json:"test_name"`
}

type completeLabBody struct {
	ResultText string `json:"result_text" binding:"required"`
}

type createBillBody struct {
	EncounterID *string               `json:"encounter_id"`
	Lines       []store.BillLineInput `json:"lines" binding:"required"`
}

// CreateServiceCatalogRequestBody is the JSON body for POST .../service-catalog.
type CreateServiceCatalogRequestBody struct {
	Code           string `json:"code" binding:"required"`
	Name           string `json:"name" binding:"required"`
	UnitPriceCents int    `json:"unit_price_cents" binding:"required"`
}

type cashPaymentBody struct {
	AmountCents int     `json:"amount_cents" binding:"required"`
	Note        *string `json:"note"`
}

// @Summary Add billable service to catalog (billing or admin when JWT on)
// @Tags billing
// @Accept json
// @Produce json
// @Param X-Tenant-Slug header string true "Tenant slug"
// @Param hospital_id path string true "Hospital UUID"
// @Param body body CreateServiceCatalogRequestBody true "Item"
// @Success 201 {object} store.ServiceCatalogItem
// @Router /v1/hospitals/{hospital_id}/service-catalog [post]
func (h *hospitalHandlers) createServiceCatalogItem(c *gin.Context) {
	if !requireBillingDesk(c) {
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
	var body CreateServiceCatalogRequestBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	it, err := h.platform.CreateServiceCatalogItem(c.Request.Context(), t.ID, hospitalID, body.Code, body.Name, body.UnitPriceCents)
	if err != nil {
		if errors.Is(err, store.ErrHospitalNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "hospital_not_found"})
			return
		}
		log.Printf("WARN %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
		return
	}
	c.JSON(http.StatusCreated, it)
}

func (h *hospitalHandlers) listServiceCatalog(c *gin.Context) {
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
	if pidStr := strings.TrimSpace(c.Query("patient_id")); pidStr != "" {
		patientID, err := uuid.Parse(pidStr)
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
	} else if !requireHospitalStaff(c) {
		return
	}
	kind := strings.TrimSpace(c.Query("catalog_kind"))
	list, err := h.platform.ListServiceCatalog(c.Request.Context(), t.ID, hospitalID, kind)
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
		list = []store.ServiceCatalogItem{}
	}
	c.JSON(http.StatusOK, list)
}

func (h *hospitalHandlers) listCareUnits(c *gin.Context) {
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
	unitType := strings.TrimSpace(c.Query("unit_type"))
	list, err := h.platform.ListCareUnits(c.Request.Context(), t.ID, hospitalID, unitType)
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
		list = []store.CareUnit{}
	}
	c.JSON(http.StatusOK, list)
}

func (h *hospitalHandlers) createCareUnit(c *gin.Context) {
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
	var body createCareUnitBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	u, err := h.platform.CreateCareUnit(c.Request.Context(), t.ID, hospitalID, body.UnitType, body.Name, body.Code, body.BedCapacity)
	if err != nil {
		if errors.Is(err, store.ErrHospitalNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "hospital_not_found"})
			return
		}
		log.Printf("WARN %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
		return
	}
	c.JSON(http.StatusCreated, u)
}

func (h *hospitalHandlers) transferEncounter(c *gin.Context) {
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
	encounterID, err := uuid.Parse(c.Param("encounter_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_encounter_id"})
		return
	}
	var body transferEncounterBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	toID, err := uuid.Parse(body.ToCareUnitID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_to_care_unit_id"})
		return
	}
	if err := h.platform.TransferEncounter(c.Request.Context(), t.ID, hospitalID, encounterID, toID, body.Note); err != nil {
		if errors.Is(err, store.ErrHospitalNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "hospital_not_found"})
			return
		}
		if errors.Is(err, store.ErrEncounterNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "encounter_not_found"})
			return
		}
		if errors.Is(err, store.ErrEncounterClosed) {
			c.JSON(http.StatusConflict, gin.H{"error": "encounter_closed"})
			return
		}
		if errors.Is(err, store.ErrCareUnitNotFound) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "care_unit_not_found"})
			return
		}
		log.Printf("WARN %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *hospitalHandlers) assignEncounterToBed(c *gin.Context) {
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
	encounterID, err := uuid.Parse(c.Param("encounter_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_encounter_id"})
		return
	}
	var body assignEncounterBedBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	bedID, err := uuid.Parse(strings.TrimSpace(body.BedID))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_bed_id"})
		return
	}
	if err := h.platform.AssignEncounterToBed(c.Request.Context(), t.ID, hospitalID, encounterID, bedID); err != nil {
		writeEncounterErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *hospitalHandlers) releaseEncounterFromBed(c *gin.Context) {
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
	encounterID, err := uuid.Parse(c.Param("encounter_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_encounter_id"})
		return
	}
	if err := h.platform.ReleaseEncounterFromBed(c.Request.Context(), t.ID, hospitalID, encounterID); err != nil {
		writeEncounterErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *hospitalHandlers) listOTUtilization(c *gin.Context) {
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
	list, err := h.platform.ListOTUtilization(c.Request.Context(), t.ID, hospitalID)
	if err != nil {
		log.Printf("ERROR %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}
	if list == nil {
		list = []store.OTUtilization{}
	}
	c.JSON(http.StatusOK, list)
}

func (h *hospitalHandlers) listEncounterLocationEvents(c *gin.Context) {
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
	e, err := h.platform.GetEncounter(c.Request.Context(), t.ID, hospitalID, encounterID)
	if err != nil {
		writeEncounterErr(c, err)
		return
	}
	p, err := h.platform.GetPatient(c.Request.Context(), t.ID, hospitalID, e.PatientID)
	if err != nil {
		writePatientGetErr(c, err)
		return
	}
	if !hospitalStaffOrLinkedPatient(c, p.AuthUserID) {
		return
	}
	list, err := h.platform.ListEncounterLocationEvents(c.Request.Context(), t.ID, hospitalID, encounterID)
	if err != nil {
		writeClinicalErr(c, err)
		return
	}
	if list == nil {
		list = []store.EncounterLocationEvent{}
	}
	c.JSON(http.StatusOK, list)
}

func (h *hospitalHandlers) createEncounter(c *gin.Context) {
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
	var body createEncounterBody
	if err := c.ShouldBindJSON(&body); err != nil && c.Request.ContentLength > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	var initialCare *uuid.UUID
	if body.CareUnitID != nil && strings.TrimSpace(*body.CareUnitID) != "" {
		u, err := uuid.Parse(strings.TrimSpace(*body.CareUnitID))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_care_unit_id"})
			return
		}
		initialCare = &u
	}
	admType := "routine"
	if body.AdmissionType != nil && strings.TrimSpace(*body.AdmissionType) != "" {
		admType = strings.TrimSpace(strings.ToLower(*body.AdmissionType))
	}
	var sourceOpd *uuid.UUID
	if body.SourceOpdAppointmentID != nil && strings.TrimSpace(*body.SourceOpdAppointmentID) != "" {
		u, err := uuid.Parse(strings.TrimSpace(*body.SourceOpdAppointmentID))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_source_opd_appointment_id"})
			return
		}
		sourceOpd = &u
	}
	e, err := h.platform.CreateEncounter(c.Request.Context(), t.ID, hospitalID, patientID, body.ClinicalNotes, initialCare, admType, sourceOpd)
	if err != nil {
		if errors.Is(err, store.ErrCareUnitNotFound) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "care_unit_not_found"})
			return
		}
		writeClinicalErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, e)
}

func (h *hospitalHandlers) listEncounters(c *gin.Context) {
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
	list, err := h.platform.ListPatientEncounters(c.Request.Context(), t.ID, hospitalID, patientID)
	if err != nil {
		writeClinicalErr(c, err)
		return
	}
	if list == nil {
		list = []store.PatientEncounter{}
	}
	c.JSON(http.StatusOK, list)
}

func (h *hospitalHandlers) dischargeEncounter(c *gin.Context) {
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
	e, err := h.platform.GetEncounter(c.Request.Context(), t.ID, hospitalID, encounterID)
	if err != nil {
		writeEncounterErr(c, err)
		return
	}
	p, err := h.platform.GetPatient(c.Request.Context(), t.ID, hospitalID, e.PatientID)
	if err != nil {
		writePatientGetErr(c, err)
		return
	}
	if !hospitalStaffOrLinkedPatient(c, p.AuthUserID) {
		return
	}
	var body dischargeEncounterBody
	if err := c.ShouldBindJSON(&body); err != nil && c.Request.ContentLength > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	if err := h.platform.DischargeEncounter(c.Request.Context(), t.ID, hospitalID, encounterID, body.ClinicalNotes); err != nil {
		writeEncounterErr(c, err)
		return
	}
	notify.EnqueueDischargeNotices(c.Request.Context(), h.notifications, t.Slug, p, hospitalID, encounterID)
	c.Status(http.StatusNoContent)
}

func (h *hospitalHandlers) createLabOrder(c *gin.Context) {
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
	var body createLabOrderBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	var enc *uuid.UUID
	if body.EncounterID != nil && *body.EncounterID != "" {
		u, err := uuid.Parse(*body.EncounterID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_encounter_id"})
			return
		}
		enc = &u
	}
	var cat *uuid.UUID
	if body.ServiceCatalogID != nil && strings.TrimSpace(*body.ServiceCatalogID) != "" {
		u, err := uuid.Parse(strings.TrimSpace(*body.ServiceCatalogID))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_service_catalog_id"})
			return
		}
		cat = &u
	}
	o, err := h.platform.CreateLabOrder(c.Request.Context(), t.ID, hospitalID, patientID, enc, cat, body.TestCode, body.TestName)
	if err != nil {
		if errors.Is(err, store.ErrServiceCatalogNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "service_catalog_not_found"})
			return
		}
		log.Printf("WARN %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
		return
	}
	c.JSON(http.StatusCreated, o)
}

func (h *hospitalHandlers) listLabOrders(c *gin.Context) {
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
	list, err := h.platform.ListLabOrders(c.Request.Context(), t.ID, hospitalID, patientID)
	if err != nil {
		writeClinicalErr(c, err)
		return
	}
	if list == nil {
		list = []store.LabOrder{}
	}
	c.JSON(http.StatusOK, list)
}

func (h *hospitalHandlers) createPharmacyOrder(c *gin.Context) {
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
	var body createPharmacyOrderBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	if (body.ServiceCatalogID == nil || strings.TrimSpace(*body.ServiceCatalogID) == "") && strings.TrimSpace(body.DrugName) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "drug_name_or_service_catalog_id_required"})
		return
	}
	var enc *uuid.UUID
	if body.EncounterID != nil && strings.TrimSpace(*body.EncounterID) != "" {
		u, err := uuid.Parse(strings.TrimSpace(*body.EncounterID))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_encounter_id"})
			return
		}
		enc = &u
	}
	var cat *uuid.UUID
	if body.ServiceCatalogID != nil && strings.TrimSpace(*body.ServiceCatalogID) != "" {
		u, err := uuid.Parse(strings.TrimSpace(*body.ServiceCatalogID))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_service_catalog_id"})
			return
		}
		cat = &u
	}
	qty := 1.0
	if body.QuantityOrdered != nil && *body.QuantityOrdered > 0 {
		qty = *body.QuantityOrdered
	}
	o, err := h.platform.CreatePharmacyOrder(c.Request.Context(), t.ID, hospitalID, patientID, store.PharmacyOrderInput{
		EncounterID:      enc,
		ServiceCatalogID: cat,
		DrugCode:         body.DrugCode,
		DrugName:         body.DrugName,
		Dose:             body.Dose,
		Route:            body.Route,
		Frequency:        body.Frequency,
		QuantityOrdered:  qty,
		Unit:             body.Unit,
	})
	if err != nil {
		if errors.Is(err, store.ErrServiceCatalogNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "service_catalog_not_found"})
			return
		}
		log.Printf("WARN %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
		return
	}
	c.JSON(http.StatusCreated, o)
}

func (h *hospitalHandlers) listPatientPharmacyOrders(c *gin.Context) {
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
	list, err := h.platform.ListPatientPharmacyOrders(c.Request.Context(), t.ID, hospitalID, patientID)
	if err != nil {
		writeClinicalErr(c, err)
		return
	}
	if list == nil {
		list = []store.PharmacyOrder{}
	}
	c.JSON(http.StatusOK, list)
}

func (h *hospitalHandlers) listHospitalPharmacyOrders(c *gin.Context) {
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
	limit := 100
	if v := strings.TrimSpace(c.Query("limit")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}
	list, err := h.platform.ListHospitalPharmacyOrders(c.Request.Context(), t.ID, hospitalID, status, limit)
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
		list = []store.PharmacyOrder{}
	}
	c.JSON(http.StatusOK, list)
}

func (h *hospitalHandlers) patchPharmacyOrder(c *gin.Context) {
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
	orderID, err := uuid.Parse(c.Param("pharmacy_order_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_pharmacy_order_id"})
		return
	}
	var body patchPharmacyOrderBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	o, err := h.platform.PatchPharmacyOrderStatus(c.Request.Context(), t.ID, hospitalID, orderID, body.Status, body.PharmacistNote)
	if err != nil {
		if errors.Is(err, store.ErrPharmacyNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "pharmacy_order_not_found"})
			return
		}
		log.Printf("WARN %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
		return
	}
	c.JSON(http.StatusOK, o)
}

func (h *hospitalHandlers) completeLabOrder(c *gin.Context) {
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
	labID, err := uuid.Parse(c.Param("lab_order_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_lab_order_id"})
		return
	}
	o, err := h.platform.GetLabOrder(c.Request.Context(), t.ID, hospitalID, labID)
	if err != nil {
		if errors.Is(err, store.ErrLabOrderNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "lab_order_not_found"})
			return
		}
		writeClinicalErr(c, err)
		return
	}
	p, err := h.platform.GetPatient(c.Request.Context(), t.ID, hospitalID, o.PatientID)
	if err != nil {
		writePatientGetErr(c, err)
		return
	}
	if !hospitalStaffOrLinkedPatient(c, p.AuthUserID) {
		return
	}
	var body completeLabBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	if err := h.platform.CompleteLabOrder(c.Request.Context(), t.ID, hospitalID, labID, body.ResultText); err != nil {
		if errors.Is(err, store.ErrLabOrderNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "lab_order_not_found"})
			return
		}
		log.Printf("WARN %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *hospitalHandlers) createBill(c *gin.Context) {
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
	var body createBillBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	if len(body.Lines) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "lines_required"})
		return
	}
	var enc *uuid.UUID
	if body.EncounterID != nil && *body.EncounterID != "" {
		u, err := uuid.Parse(*body.EncounterID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_encounter_id"})
			return
		}
		enc = &u
	}
	b, err := h.platform.CreateDraftBill(c.Request.Context(), t.ID, hospitalID, patientID, enc, body.Lines)
	if err != nil {
		log.Printf("WARN %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
		return
	}
	c.JSON(http.StatusCreated, b)
}

func (h *hospitalHandlers) listPatientBills(c *gin.Context) {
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
	list, err := h.platform.ListPatientBills(c.Request.Context(), t.ID, hospitalID, patientID)
	if err != nil {
		writeClinicalErr(c, err)
		return
	}
	if list == nil {
		list = []store.PatientBill{}
	}
	c.JSON(http.StatusOK, list)
}

func (h *hospitalHandlers) getBillDocument(c *gin.Context) {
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
	billID, err := uuid.Parse(c.Param("bill_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_bill_id"})
		return
	}
	doc, err := h.platform.GetBillDocument(c.Request.Context(), t.ID, hospitalID, billID)
	if err != nil {
		if errors.Is(err, store.ErrBillNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "bill_not_found"})
			return
		}
		if errors.Is(err, store.ErrHospitalNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "hospital_not_found"})
			return
		}
		log.Printf("ERROR %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}
	p, err := h.platform.GetPatient(c.Request.Context(), t.ID, hospitalID, doc.Bill.PatientID)
	if err != nil {
		writePatientGetErr(c, err)
		return
	}
	if !hospitalStaffOrLinkedPatient(c, p.AuthUserID) {
		return
	}
	c.JSON(http.StatusOK, doc)
}

func (h *hospitalHandlers) issueBill(c *gin.Context) {
	if !requireBillingDesk(c) {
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
	billID, err := uuid.Parse(c.Param("bill_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_bill_id"})
		return
	}
	if err := h.platform.IssueBill(c.Request.Context(), t.ID, hospitalID, billID); err != nil {
		if errors.Is(err, store.ErrBillNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "bill_not_found"})
			return
		}
		if errors.Is(err, store.ErrInvalidBillState) {
			c.JSON(http.StatusConflict, gin.H{"error": "bill_not_draft"})
			return
		}
		log.Printf("WARN %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *hospitalHandlers) recordCashPayment(c *gin.Context) {
	if !requireBillingDesk(c) {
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
	billID, err := uuid.Parse(c.Param("bill_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_bill_id"})
		return
	}
	var body cashPaymentBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_json"})
		return
	}
	if err := h.platform.RecordCashPayment(c.Request.Context(), t.ID, hospitalID, billID, body.AmountCents, body.Note); err != nil {
		if errors.Is(err, store.ErrBillNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "bill_not_found"})
			return
		}
		if errors.Is(err, store.ErrInvalidBillState) {
			c.JSON(http.StatusConflict, gin.H{"error": "bill_not_payable"})
			return
		}
		log.Printf("WARN %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
		return
	}
	c.Status(http.StatusNoContent)
}

func writePatientGetErr(c *gin.Context, err error) {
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
}

func writeEncounterErr(c *gin.Context, err error) {
	if errors.Is(err, store.ErrHospitalNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "hospital_not_found"})
		return
	}
	if errors.Is(err, store.ErrEncounterNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "encounter_not_found"})
		return
	}
	if errors.Is(err, store.ErrEncounterClosed) {
		c.JSON(http.StatusConflict, gin.H{"error": "encounter_closed"})
		return
	}
	if errors.Is(err, store.ErrBedNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "bed_not_found"})
		return
	}
	if errors.Is(err, store.ErrBedNotAvailable) {
		c.JSON(http.StatusConflict, gin.H{"error": "bed_not_available"})
		return
	}
	if errors.Is(err, store.ErrBedInUse) {
		c.JSON(http.StatusConflict, gin.H{"error": "bed_in_use"})
		return
	}
	if errors.Is(err, store.ErrBedUnitType) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bed_unit_type"})
		return
	}
	if errors.Is(err, store.ErrEncounterNoBed) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no_bed_assigned"})
		return
	}
	log.Printf("WARN %s %s: %v", c.Request.Method, c.Request.URL.Path, err)
	c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
}

func writeClinicalErr(c *gin.Context, err error) {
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
}
