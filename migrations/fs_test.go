package migrations

import (
	"io/fs"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFS_containsSQLMigrations(t *testing.T) {
	entries, err := fs.ReadDir(FS, ".")
	require.NoError(t, err)

	names := make(map[string]struct{}, len(entries))
	for _, e := range entries {
		names[e.Name()] = struct{}{}
	}

	require.Contains(t, names, "000001_init.up.sql")
	require.Contains(t, names, "000001_init.down.sql")
	require.Contains(t, names, "000002_seed_demo_tenant.up.sql")
	require.Contains(t, names, "000002_seed_demo_tenant.down.sql")
	require.Contains(t, names, "000003_hospital_patients.up.sql")
	require.Contains(t, names, "000003_hospital_patients.down.sql")
	require.Contains(t, names, "000004_seed_demo_chain.up.sql")
	require.Contains(t, names, "000004_seed_demo_chain.down.sql")
	require.Contains(t, names, "000005_platform_gaps.up.sql")
	require.Contains(t, names, "000005_platform_gaps.down.sql")
	require.Contains(t, names, "000006_atd_labs_billing.up.sql")
	require.Contains(t, names, "000006_atd_labs_billing.down.sql")
	require.Contains(t, names, "000007_seed_demo_clinical.up.sql")
	require.Contains(t, names, "000007_seed_demo_clinical.down.sql")
	require.Contains(t, names, "000008_seed_demo_narrative.up.sql")
	require.Contains(t, names, "000008_seed_demo_narrative.down.sql")
	require.Contains(t, names, "000009_idempotency_requests.up.sql")
	require.Contains(t, names, "000009_idempotency_requests.down.sql")

	authEntries, err := fs.ReadDir(AuthFS, "auth")
	require.NoError(t, err)
	authNames := make(map[string]struct{}, len(authEntries))
	for _, e := range authEntries {
		authNames[e.Name()] = struct{}{}
	}
	require.Contains(t, authNames, "000001_init_auth.up.sql")
	require.Contains(t, authNames, "000001_init_auth.down.sql")
	require.Contains(t, authNames, "000002_users_audit.up.sql")
	require.Contains(t, authNames, "000002_users_audit.down.sql")
	require.Contains(t, authNames, "000003_users_role.up.sql")
	require.Contains(t, authNames, "000003_users_role.down.sql")
	require.Contains(t, authNames, "000004_platform_roles.up.sql")
	require.Contains(t, authNames, "000004_platform_roles.down.sql")
	require.Contains(t, authNames, "000005_seed_demo_users.up.sql")
	require.Contains(t, authNames, "000005_seed_demo_users.down.sql")
	require.Contains(t, authNames, "000006_refresh_sessions.up.sql")
	require.Contains(t, authNames, "000006_refresh_sessions.down.sql")
	require.Contains(t, authNames, "000007_idempotency_requests.up.sql")
	require.Contains(t, authNames, "000007_idempotency_requests.down.sql")
}
