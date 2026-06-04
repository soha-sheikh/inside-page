package events

import (
	"context"
	"time"

	"github.com/segmentio/kafka-go"
)

// KafkaPublisher is an optional atomic dependency: nil brokers yields a no-op publisher.
type KafkaPublisher struct {
	w *kafka.Writer
}

// NewKafkaPublisher returns nil if brokers is empty.
func NewKafkaPublisher(brokers []string, topic string) *KafkaPublisher {
	if len(brokers) == 0 || topic == "" {
		return nil
	}
	w := &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Topic:        topic,
		Balancer:     &kafka.LeastBytes{},
		BatchTimeout: 10 * time.Millisecond,
		RequiredAcks: kafka.RequireOne,
	}
	return &KafkaPublisher{w: w}
}

func (p *KafkaPublisher) Close() error {
	if p == nil || p.w == nil {
		return nil
	}
	return p.w.Close()
}

// Publish sends a single message; no-op when publisher is nil.
func (p *KafkaPublisher) Publish(ctx context.Context, key, value []byte) error {
	if p == nil || p.w == nil {
		return nil
	}
	msg := kafka.Message{Key: key, Value: value}
	return p.w.WriteMessages(ctx, msg)
}
