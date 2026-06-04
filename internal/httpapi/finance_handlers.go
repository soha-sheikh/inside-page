package httpapi

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"ipd/internal/store"
	"ipd/internal/tenant"
)

type hisBillingSearchRequest struct {
	Source      string
	Phone       string
	PatientName string
	MRN         string // HIS2: mr_no; HIS1: registration_no
	InvoiceNo   string // HIS1 invoice_no; HIS2 bill_no
	BillNo      string // HIS2 bill_no; HIS1 invoice_no
	FromDate    *time.Time
	ToDate      *time.Time
	Limit       int
	Offset      int
}

func parseHisBillingSearchQuery(c *gin.Context) (hisBillingSearchRequest, bool) {
	var out hisBillingSearchRequest
	out.Source = strings.TrimSpace(strings.ToLower(c.Query("source")))
	out.Phone = strings.TrimSpace(c.Query("phone"))
	out.PatientName = strings.TrimSpace(c.Query("patient_name"))
	out.MRN = strings.TrimSpace(c.Query("mrn"))
	if out.MRN == "" {
		// Alias for HIS2 mr_no / HIS1 registration_no depending on client export.
		out.MRN = strings.TrimSpace(c.Query("uhid"))
	}
	out.InvoiceNo = strings.TrimSpace(c.Query("invoice_no"))
	out.BillNo = strings.TrimSpace(c.Query("bill_no"))

	if v := strings.TrimSpace(c.Query("from_date")); v != "" {
		d, err := time.Parse("2006-01-02", v)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_from_date"})
			return hisBillingSearchRequest{}, false
		}
		out.FromDate = &d
	}
	if v := strings.TrimSpace(c.Query("to_date")); v != "" {
		d, err := time.Parse("2006-01-02", v)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_to_date"})
			return hisBillingSearchRequest{}, false
		}
		out.ToDate = &d
	}

	out.Limit = 50
	if v := strings.TrimSpace(c.Query("limit")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 || n > 200 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_limit"})
			return hisBillingSearchRequest{}, false
		}
		out.Limit = n
	}
	out.Offset = 0
	if v := strings.TrimSpace(c.Query("offset")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 || n > 100000 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_offset"})
			return hisBillingSearchRequest{}, false
		}
		out.Offset = n
	}

	return out, true
}

func registerFinanceRoutes(v1 *gin.RouterGroup, platform *store.PlatformStore) {
	if platform == nil {
		return
	}
	v1.GET("/hospitals/:hospital_id/finance/billing-search", billingSearch(platform))
}

type hisBillingSearchResponseItem struct {
	Source         string  `json:"source"`
	RowID          int64   `json:"row_id"`
	InvoiceNo     *string `json:"invoice_no,omitempty"`
	BillNo        *string `json:"bill_no,omitempty"`
	Date          *string `json:"date,omitempty"`
	PatientName   *string `json:"patient_name,omitempty"`
	PhoneNorm     *string `json:"phone_norm,omitempty"`
	MRN            *string `json:"mrn,omitempty"`
	GrossAmount   *string `json:"gross_amount,omitempty"`
	NetAmount     *string `json:"net_amount,omitempty"`
	PatientPayable *string `json:"patient_payable,omitempty"`
}

func billingSearch(platform *store.PlatformStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !requireBillingDesk(c) {
			return
		}
		t, err := tenant.FromContext(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "tenant_context"})
			return
		}
		hospitalID, err := uuid.Parse(c.Param("hospital_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_hospital_id"})
			return
		}

		req, ok := parseHisBillingSearchQuery(c)
		if !ok {
			return
		}

		res, err := platform.SearchHisBillingExports(c.Request.Context(), t.ID, hospitalID, store.HisBillingSearchRequest{
			Source:      req.Source,
			Phone:       req.Phone,
			PatientName: req.PatientName,
			MRN:         req.MRN,
			InvoiceNo:   req.InvoiceNo,
			BillNo:      req.BillNo,
			FromDate:    req.FromDate,
			ToDate:      req.ToDate,
			Limit:       req.Limit,
			Offset:      req.Offset,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
			return
		}

		// Convert internal result to response DTO (keeps API stable if store changes).
		items := make([]hisBillingSearchResponseItem, 0, len(res))
		for _, r := range res {
			var dateStr *string
			if r.Date != nil {
				s := r.Date.Format("2006-01-02")
				dateStr = &s
			}
			item := hisBillingSearchResponseItem{
				Source:          r.Source,
				RowID:           r.RowID,
				InvoiceNo:       r.InvoiceNo,
				BillNo:          r.BillNo,
				Date:            dateStr,
				PatientName:     r.PatientName,
				PhoneNorm:       r.PhoneNorm,
				MRN:              r.MRN,
				GrossAmount:     r.GrossAmount,
				NetAmount:       r.NetAmount,
				PatientPayable:  r.PatientPayable,
			}
			items = append(items, item)
		}

		c.JSON(http.StatusOK, gin.H{
			"items":  items,
			"limit":  req.Limit,
			"offset": req.Offset,
		})
	}
}

