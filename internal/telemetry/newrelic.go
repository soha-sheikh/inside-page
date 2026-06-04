package telemetry

import (
	"strings"
	"time"

	"github.com/newrelic/go-agent/v3/newrelic"
)

// NewRelicApplication builds a New Relic agent when license is non-empty.
// With an empty license it returns (nil, nil) so callers can skip middleware.
func NewRelicApplication(appName, license string) (*newrelic.Application, error) {
	license = strings.TrimSpace(license)
	if license == "" {
		return nil, nil
	}
	appName = strings.TrimSpace(appName)
	if appName == "" {
		appName = "IPD"
	}
	return newrelic.NewApplication(
		newrelic.ConfigAppName(appName),
		newrelic.ConfigLicense(license),
		newrelic.ConfigAppLogForwardingEnabled(true),
	)
}

// ShutdownNR flushes telemetry on process shutdown.
func ShutdownNR(app *newrelic.Application, timeout time.Duration) {
	if app == nil {
		return
	}
	app.Shutdown(timeout)
}
