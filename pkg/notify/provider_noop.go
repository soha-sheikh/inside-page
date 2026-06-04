package notify

import (
	"context"
	"errors"
)

// NoopProvider always fails — useful for forcing retry/DLQ paths in tests.
type NoopProvider struct {
	channel Channel
}

func NewNoopProvider(channel Channel) *NoopProvider {
	return &NoopProvider{channel: channel}
}

func (p *NoopProvider) Name() string { return "noop" }

func (p *NoopProvider) Channel() Channel { return p.channel }

func (p *NoopProvider) Send(ctx context.Context, _ OutboundMessage) (SendResult, error) {
	_ = ctx
	return SendResult{}, errors.New("noop provider: delivery disabled")
}
