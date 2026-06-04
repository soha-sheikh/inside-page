package httpapi

// HealthzResponse is returned by GET /healthz.
type HealthzResponse struct {
	Status string `json:"status" example:"ok"`
}

// TenantContextResponse is returned by GET /v1/tenant after successful tenant resolution.
type TenantContextResponse struct {
	TenantID   string `json:"tenant_id" example:"22222222-2222-2222-2222-222222222222"`
	TenantSlug string `json:"tenant_slug" example:"demo"`
	Name       string `json:"name" example:"UnifiedCare Hospitals — Demo Workspace"`
}

// ErrorResponse is returned for client and server errors.
type ErrorResponse struct {
	Error string `json:"error" example:"unknown tenant"`
}
