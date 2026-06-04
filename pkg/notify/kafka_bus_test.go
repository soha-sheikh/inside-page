package notify

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestNewDispatchEventPartitionKey(t *testing.T) {
	ev := NewDispatchEvent(Message{
		ID:         "id-1",
		TenantSlug: "demo",
		Recipient:  "+919999999999",
	}, 24*time.Hour)
	require.Equal(t, "demo:+919999999999", ev.PartitionKey())
	require.Equal(t, QueueKindDispatch, ev.Kind)
}

func TestKafkaConfigEnabled(t *testing.T) {
	require.False(t, (KafkaConfig{}).Enabled())
	require.True(t, (KafkaConfig{Brokers: []string{"localhost:9092"}}).Enabled())
}
