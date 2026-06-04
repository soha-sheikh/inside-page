package events

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewKafkaPublisher_empty(t *testing.T) {
	require.Nil(t, NewKafkaPublisher(nil, "t"))
	require.Nil(t, NewKafkaPublisher([]string{"localhost:9092"}, ""))
}

func TestKafkaPublisher_Publish_nil(t *testing.T) {
	var p *KafkaPublisher
	require.NoError(t, p.Publish(context.Background(), []byte("k"), []byte("v")))
	require.NoError(t, p.Close())
}
