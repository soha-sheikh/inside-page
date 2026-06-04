package httpapi

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"ipd/internal/store"
	"ipd/internal/tenant"
)

// registerFHIRRoutes exposes a minimal FHIR R4 read stub (Patient read + CapabilityStatement).
// Tenant is resolved via X-Tenant-Slug; Patient reads require ?hospital_id=<uuid>.
func registerFHIRRoutes(r *gin.Engine, lookup TenantLookup, platform *store.PlatformStore, jwtSigningKey []byte) {
	g := r.Group("/fhir")
	g.Use(tenantMiddleware(lookup))
	g.Use(jwtGateMiddleware(jwtSigningKey))
	g.Use(tenantAccessMiddleware(platform))
	g.GET("/metadata", fhirMetadata)
	g.GET("/Patient/:id", func(c *gin.Context) { fhirReadPatient(c, platform) })
}

func fhirMetadata(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"resourceType": "CapabilityStatement",
		"id":           "ipd-fhir-stub",
		"status":       "active",
		"date":         time.Now().UTC().Format(time.RFC3339),
		"publisher":    "IPD Platform",
		"kind":         "instance",
		"fhirVersion":  "4.0.1",
		"software": gin.H{
			"name":    "IPD Platform API",
			"version": "1.0",
		},
		"rest": []gin.H{
			{
				"mode": "server",
				"resource": []gin.H{
					{
						"type":        "Patient",
						"interaction": []gin.H{{"code": "read"}},
					},
				},
			},
		},
	})
}

func fhirReadPatient(c *gin.Context, platform *store.PlatformStore) {
	t, err := tenant.FromContext(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"resourceType": "OperationOutcome", "issue": []gin.H{{"severity": "error", "code": "processing"}}})
		return
	}
	hospitalStr := c.Query("hospital_id")
	if hospitalStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"resourceType": "OperationOutcome", "issue": []gin.H{{"severity": "error", "diagnostics": "hospital_id query required"}}})
		return
	}
	hospitalID, err := uuid.Parse(hospitalStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"resourceType": "OperationOutcome", "issue": []gin.H{{"severity": "error", "diagnostics": "invalid hospital_id"}}})
		return
	}
	patientID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"resourceType": "OperationOutcome", "issue": []gin.H{{"severity": "error", "diagnostics": "invalid Patient id"}}})
		return
	}
	p, err := platform.GetPatient(c.Request.Context(), t.ID, hospitalID, patientID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"resourceType": "OperationOutcome", "issue": []gin.H{{"severity": "error", "code": "not-found"}}})
		return
	}
	if !hospitalStaffOrLinkedPatient(c, p.AuthUserID) {
		return
	}
	gender := "unknown"
	if p.Gender != nil {
		g := strings.TrimSpace(strings.ToLower(*p.Gender))
		switch g {
		case "m", "male":
			gender = "male"
		case "f", "female":
			gender = "female"
		default:
			if g != "" {
				gender = "other"
			}
		}
	}
	res := gin.H{
		"resourceType": "Patient",
		"id":           p.ID.String(),
		"meta": gin.H{
			"lastUpdated": p.CreatedAt.UTC().Format(time.RFC3339),
		},
		"name": []gin.H{
			{"text": p.DisplayName, "use": "official"},
		},
		"gender": gender,
	}
	if p.ExternalRegistrationNo != nil && strings.TrimSpace(*p.ExternalRegistrationNo) != "" {
		res["identifier"] = []gin.H{
			{"use": "usual", "system": "urn:ipd:mrn", "value": strings.TrimSpace(*p.ExternalRegistrationNo)},
		}
	}
	c.JSON(http.StatusOK, res)
}
