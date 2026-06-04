package notify

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	n "ipd/pkg/notify"
)

// Processor sends notifications via registered providers and coordinates PG + Kafka retry/DLQ.
type Processor struct {
	store    *Store
	registry *n.Registry
	cfg      n.WorkerConfig
	bus      *n.KafkaBus
	kafkaCfg n.KafkaConfig
}

func NewProcessor(store *Store, registry *n.Registry, cfg n.WorkerConfig, bus *n.KafkaBus, kafkaCfg n.KafkaConfig) *Processor {
	return &Processor{store: store, registry: registry, cfg: cfg, bus: bus, kafkaCfg: kafkaCfg}
}

// HandleQueueEvent is the Kafka consumer entrypoint.
func (p *Processor) HandleQueueEvent(ctx context.Context, ev n.QueueEvent) error {
	if ev.MessageID == "" {
		return nil
	}
	now := time.Now()
	if !ev.ExpiresAt.IsZero() && now.After(ev.ExpiresAt) {
		_ = p.store.MarkCancelled(ctx, ev.MessageID, "message expired (stale)")
		log.Printf("[notify:kafka] skip expired message %s", ev.MessageID)
		return nil
	}
	if ev.NotBefore.After(now) {
		return p.requeueRetry(ctx, ev, ev.NotBefore, "not_before")
	}

	m, err := p.store.GetByID(ctx, ev.MessageID)
	if err != nil {
		return nil
	}
	if m.Status == n.StatusDelivered || m.Status == n.StatusDLQ || m.Status == n.StatusCancelled {
		return nil
	}

	switch ev.Kind {
	case n.QueueKindAckCheck:
		return p.handleAckCheck(ctx, m, ev)
	case n.QueueKindDispatch, n.QueueKindRetry, "":
		return p.dispatchMessage(ctx, m, ev.Kind == n.QueueKindRetry)
	default:
		return nil
	}
}

func (p *Processor) handleAckCheck(ctx context.Context, m n.Message, ev n.QueueEvent) error {
	if m.AcknowledgedAt != nil || m.Status == n.StatusDelivered {
		return nil
	}
	if m.AckDeadlineAt != nil && time.Now().Before(*m.AckDeadlineAt) {
		return p.requeueRetry(ctx, ev, *m.AckDeadlineAt, "ack_wait")
	}
	if m.AttemptCount >= m.MaxAttempts {
		return p.moveToDLQ(ctx, m, "acknowledgement timeout: max attempts exceeded")
	}
	return p.dispatchMessage(ctx, m, true)
}

func (p *Processor) dispatchMessage(ctx context.Context, m n.Message, ackRetry bool) error {
	ok, err := p.store.TryMarkSending(ctx, m.ID)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	m, err = p.store.GetByID(ctx, m.ID)
	if err != nil {
		return err
	}

	attempt, err := p.store.IncrementAttempt(ctx, m.ID)
	if err != nil {
		return err
	}

	provider, providerName, err := p.registry.ResolveWithFallback(m.Channel, m.Provider)
	if err != nil {
		return p.fail(ctx, m, attempt, providerName, err)
	}

	out := n.OutboundMessage{
		ID:         m.ID,
		TenantSlug: m.TenantSlug,
		Channel:    m.Channel,
		Recipient:  m.Recipient,
		Subject:    m.Subject,
		Body:       m.Body,
		Attempt:    attempt,
	}
	if len(m.Payload) > 0 {
		var payload map[string]any
		if err := json.Unmarshal(m.Payload, &payload); err == nil {
			out.Payload = payload
		}
	}

	result, sendErr := provider.Send(ctx, out)
	if sendErr != nil {
		_ = p.store.LogAttempt(ctx, m.ID, attempt, providerName, false, "", sendErr.Error())
		return p.fail(ctx, m, attempt, providerName, sendErr)
	}

	_ = p.store.LogAttempt(ctx, m.ID, attempt, providerName, true, result.ProviderMessageID, "")

	if result.Acknowledged {
		return p.store.MarkDelivered(ctx, m.ID, result.ProviderMessageID)
	}

	deadline := time.Now().Add(p.cfg.AckTimeout)
	if err := p.store.MarkSentAwaitingAck(ctx, m.ID, result.ProviderMessageID, deadline); err != nil {
		return err
	}
	if p.bus != nil {
		ev := n.QueueEvent{
			MessageID:  m.ID,
			TenantSlug: m.TenantSlug,
			Recipient:  m.Recipient,
			Attempt:    attempt,
			NotBefore:  deadline,
			EnqueuedAt: m.CreatedAt,
			ExpiresAt:  m.CreatedAt.Add(p.kafkaCfg.MessageTTL),
		}
		if err := p.bus.PublishAckCheck(ctx, ev); err != nil {
			log.Printf("[notify:kafka] ack-check publish %s: %v", m.ID, err)
		}
	}
	if ackRetry {
		log.Printf("[notify:kafka] message %s awaiting ack until %s", m.ID, deadline.Format(time.RFC3339))
	}
	return nil
}

func (p *Processor) fail(ctx context.Context, m n.Message, attempt int, providerName string, err error) error {
	errText := err.Error()
	if providerName != "" {
		errText = fmt.Sprintf("[%s] %s", providerName, errText)
	}
	if attempt >= m.MaxAttempts {
		return p.moveToDLQ(ctx, m, errText)
	}
	next := time.Now().Add(n.RetryDelay(attempt, p.cfg.RetryBase, p.cfg.RetryMax))
	_ = p.store.ScheduleRetry(ctx, m.ID, attempt, errText, next)
	return p.requeueRetry(ctx, n.QueueEvent{
		MessageID:  m.ID,
		TenantSlug: m.TenantSlug,
		Recipient:  m.Recipient,
		Attempt:    attempt,
		EnqueuedAt: m.CreatedAt,
		ExpiresAt:  m.CreatedAt.Add(p.kafkaCfg.MessageTTL),
	}, next, errText)
}

func (p *Processor) moveToDLQ(ctx context.Context, m n.Message, reason string) error {
	if err := p.store.MoveToDLQ(ctx, m.ID, reason); err != nil {
		return err
	}
	if p.bus != nil {
		ev := n.QueueEvent{
			MessageID:  m.ID,
			TenantSlug: m.TenantSlug,
			Recipient:  m.Recipient,
			Reason:     reason,
			EnqueuedAt: m.CreatedAt,
			ExpiresAt:  m.CreatedAt.Add(p.kafkaCfg.MessageTTL),
		}
		if err := p.bus.PublishDLQ(ctx, ev); err != nil {
			log.Printf("[notify:kafka] dlq publish %s: %v", m.ID, err)
		}
	}
	return nil
}

func (p *Processor) requeueRetry(ctx context.Context, ev n.QueueEvent, notBefore time.Time, reason string) error {
	if p.bus == nil {
		return nil
	}
	ev.NotBefore = notBefore
	ev.Reason = reason
	return p.bus.PublishRetry(ctx, ev)
}
