package httplog

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAccessLogEnabled(t *testing.T) {
	t.Setenv("HTTP_ACCESS_LOG", "")
	require.True(t, AccessLogEnabled())

	t.Setenv("HTTP_ACCESS_LOG", "0")
	require.False(t, AccessLogEnabled())

	t.Setenv("HTTP_ACCESS_LOG", "FALSE")
	require.False(t, AccessLogEnabled())

	t.Setenv("HTTP_ACCESS_LOG", "1")
	require.True(t, AccessLogEnabled())
}
