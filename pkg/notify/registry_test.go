package notify

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type stubProvider struct {
	name    string
	channel Channel
}

func (s stubProvider) Name() string           { return s.name }
func (s stubProvider) Channel() Channel       { return s.channel }
func (s stubProvider) Send(context.Context, OutboundMessage) (SendResult, error) {
	return SendResult{ProviderMessageID: "stub-1", Acknowledged: true}, nil
}

func TestRegistryResolve(t *testing.T) {
	reg := NewRegistry()
	reg.Register(stubProvider{name: "log", channel: ChannelEmail})
	reg.SetActive(ChannelEmail, "log")
	p, err := reg.Resolve(ChannelEmail, "")
	require.NoError(t, err)
	require.Equal(t, "log", p.Name())
}
