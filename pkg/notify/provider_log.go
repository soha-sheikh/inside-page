package notify

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
)

// LogProvider logs outbound messages (local dev / smoke tests).
type LogProvider struct {
	channel Channel
	name    string
}

func NewLogProvider(channel Channel) *LogProvider {
	return &LogProvider{channel: channel, name: "log"}
}

func (p *LogProvider) Name() string { return p.name }

func (p *LogProvider) Channel() Channel { return p.channel }

func (p *LogProvider) Send(ctx context.Context, msg OutboundMessage) (SendResult, error) {
	_ = ctx
	id := uuid.NewString()
	log.Printf("[notify:log] channel=%s id=%s tenant=%s to=%s subject=%q body_len=%d attempt=%d",
		p.channel, id, msg.TenantSlug, msg.Recipient, msg.Subject, len(msg.Body), msg.Attempt)
	return SendResult{
		ProviderMessageID: fmt.Sprintf("log-%s", id),
		Acknowledged:      true,
	}, nil
}

// SlowLogProvider simulates async ack (for worker tests).
type SlowLogProvider struct {
	channel Channel
	delay   time.Duration
}

func NewSlowLogProvider(channel Channel, delay time.Duration) *SlowLogProvider {
	return &SlowLogProvider{channel: channel, delay: delay}
}

func (p *SlowLogProvider) Name() string { return "slowlog" }

func (p *SlowLogProvider) Channel() Channel { return p.channel }

func (p *SlowLogProvider) Send(ctx context.Context, msg OutboundMessage) (SendResult, error) {
	select {
	case <-ctx.Done():
		return SendResult{}, ctx.Err()
	case <-time.After(p.delay):
	}
	id := uuid.NewString()
	return SendResult{
		ProviderMessageID: fmt.Sprintf("slowlog-%s", id),
		Acknowledged:      false,
	}, nil
}
