package notify

import (
	"testing"

	"github.com/stretchr/testify/require"

	n "ipd/pkg/notify"
)

func TestBuildRegistryFromConfig(t *testing.T) {
	reg, err := BuildRegistryFromConfig(n.WorkerConfig{
		EmailProvider: "log",
		SMSProvider:   "log",
		PushProvider:  "log",
	})
	require.NoError(t, err)
	_, err = reg.Resolve(n.ChannelSMS, "")
	require.NoError(t, err)
}
