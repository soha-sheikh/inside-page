package httplog

import (
	"os"
	"strings"
)

// AccessLogEnabled reports whether Gin should attach per-request access logging (stdout).
// At high RPS, millions of lines overwhelm Docker Desktop log UIs and json-file drivers.
// Set HTTP_ACCESS_LOG=0 (or false|off|no) to disable during load tests; default is on.
func AccessLogEnabled() bool {
	v := strings.TrimSpace(strings.ToLower(os.Getenv("HTTP_ACCESS_LOG")))
	switch v {
	case "0", "false", "off", "no", "n":
		return false
	default:
		return true
	}
}
