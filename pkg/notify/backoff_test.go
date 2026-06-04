package notify

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRetryDelay(t *testing.T) {
	require.Equal(t, 30*time.Second, RetryDelay(1, 30*time.Second, 30*time.Minute))
	require.Equal(t, 60*time.Second, RetryDelay(2, 30*time.Second, 30*time.Minute))
	require.Equal(t, 30*time.Minute, RetryDelay(20, 30*time.Second, 30*time.Minute))
}
