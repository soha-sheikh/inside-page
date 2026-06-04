package db

import "strings"

// migrateDSN converts a normal postgres URL for golang-migrate's pgx/v5 driver.
func migrateDSN(postgresURL string) string {
	if strings.HasPrefix(postgresURL, "postgres://") {
		return "pgx5://" + strings.TrimPrefix(postgresURL, "postgres://")
	}
	return postgresURL
}
