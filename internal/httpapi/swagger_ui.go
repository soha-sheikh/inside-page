package httpapi

import (
	"embed"
	"encoding/json"
	"html/template"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

type swaggerServerOption struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

func swaggerServerOptions(c *gin.Context) []swaggerServerOption {
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}
	if xf := c.GetHeader("X-Forwarded-Proto"); xf != "" {
		scheme = strings.TrimSpace(strings.Split(xf, ",")[0])
	}
	def := scheme + "://" + c.Request.Host

	get := func(key string) string {
		v := strings.TrimSpace(os.Getenv(key))
		if v == "" {
			return ""
		}
		return strings.TrimRight(v, "/")
	}

	// Default: Try it out hits the same host you opened Swagger on (e.g. Kong :8000). Optional env adds named presets.
	out := []swaggerServerOption{{Name: "Current host (recommended)", URL: def}}
	if u := get("SWAGGER_BASE_CORE_APIS"); u != "" {
		out = append(out, swaggerServerOption{Name: "Core APIs", URL: u})
	}
	if u := get("SWAGGER_BASE_VENDOR_APIS"); u != "" {
		out = append(out, swaggerServerOption{Name: "Vendor APIs", URL: u})
	}
	if u := get("SWAGGER_BASE_CONSUMER_APP_APIS"); u != "" {
		out = append(out, swaggerServerOption{Name: "Consumer app APIs", URL: u})
	}
	return out
}

//go:embed swagger/index.html
var swaggerIndexFS embed.FS

type swaggerIndexData struct {
	Title        string
	ServersJSON  template.JS
	PageTitle    string
}

func serveSwaggerIndex(c *gin.Context) {
	opts := swaggerServerOptions(c)
	b, err := json.Marshal(opts)
	if err != nil {
		c.String(http.StatusInternalServerError, "swagger config: %v", err)
		return
	}

	raw, err := swaggerIndexFS.ReadFile("swagger/index.html")
	if err != nil {
		c.String(http.StatusInternalServerError, "swagger template: %v", err)
		return
	}
	tmpl := template.Must(template.New("swagger").Parse(string(raw)))
	c.Header("Content-Type", "text/html; charset=utf-8")
	_ = tmpl.Execute(c.Writer, swaggerIndexData{
		Title:       "IPD API (platform + auth)",
		PageTitle:   "IPD API — Swagger lab",
		ServersJSON: template.JS(b),
	})
}
