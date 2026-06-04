package notify

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/segmentio/kafka-go"
)

// KafkaBus publishes notification queue events to dispatch / retry / DLQ topics.
type KafkaBus struct {
	dispatch *kafka.Writer
	retry    *kafka.Writer
	dlq      *kafka.Writer
	cfg      KafkaConfig
}

func NewKafkaBus(cfg KafkaConfig) (*KafkaBus, error) {
	if !cfg.Enabled() {
		return nil, nil
	}
	addr := kafka.TCP(cfg.Brokers...)
	makeWriter := func(topic string) *kafka.Writer {
		return &kafka.Writer{
			Addr:                   addr,
			Topic:                  topic,
			Balancer:               &kafka.Hash{}, // key -> partition
			AllowAutoTopicCreation: true,
			BatchTimeout:           10 * time.Millisecond,
			RequiredAcks:           kafka.RequireOne,
		}
	}
	return &KafkaBus{
		dispatch: makeWriter(cfg.TopicDispatch),
		retry:    makeWriter(cfg.TopicRetry),
		dlq:      makeWriter(cfg.TopicDLQ),
		cfg:      cfg,
	}, nil
}

func (b *KafkaBus) Close() error {
	if b == nil {
		return nil
	}
	var first error
	for _, w := range []*kafka.Writer{b.dispatch, b.retry, b.dlq} {
		if w != nil {
			if err := w.Close(); err != nil && first == nil {
				first = err
			}
		}
	}
	return first
}

func (b *KafkaBus) PublishDispatch(ctx context.Context, ev QueueEvent) error {
	ev.Kind = QueueKindDispatch
	return b.publish(ctx, b.dispatch, ev)
}

func (b *KafkaBus) PublishRetry(ctx context.Context, ev QueueEvent) error {
	ev.Kind = QueueKindRetry
	return b.publish(ctx, b.retry, ev)
}

func (b *KafkaBus) PublishAckCheck(ctx context.Context, ev QueueEvent) error {
	ev.Kind = QueueKindAckCheck
	return b.publish(ctx, b.retry, ev)
}

func (b *KafkaBus) PublishDLQ(ctx context.Context, ev QueueEvent) error {
	ev.Kind = QueueKindDLQRecord
	return b.publish(ctx, b.dlq, ev)
}

func (b *KafkaBus) publish(ctx context.Context, w *kafka.Writer, ev QueueEvent) error {
	if b == nil || w == nil {
		return nil
	}
	now := time.Now()
	if ev.EnqueuedAt.IsZero() {
		ev.EnqueuedAt = now
	}
	if ev.ExpiresAt.IsZero() {
		ev.ExpiresAt = ev.EnqueuedAt.Add(b.cfg.MessageTTL)
	}
	if ev.NotBefore.IsZero() {
		ev.NotBefore = now
	}
	raw, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	msg := kafka.Message{
		Key:   []byte(ev.PartitionKey()),
		Value: raw,
		Time:  now,
	}
	if err := w.WriteMessages(ctx, msg); err != nil {
		return fmt.Errorf("kafka publish %s: %w", w.Topic, err)
	}
	return nil
}

// NewDispatchEvent builds an event for a newly enqueued notification row.
func NewDispatchEvent(msg Message, ttl time.Duration) QueueEvent {
	now := time.Now()
	return QueueEvent{
		Kind:       QueueKindDispatch,
		MessageID:  msg.ID,
		TenantSlug: msg.TenantSlug,
		Recipient:  msg.Recipient,
		Attempt:    0,
		NotBefore:  now,
		EnqueuedAt: now,
		ExpiresAt:  now.Add(ttl),
	}
}
