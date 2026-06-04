package notify

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"time"

	"github.com/segmentio/kafka-go"
)

// MessageHandler processes a decoded queue event. Return nil to commit offset.
type MessageHandler func(ctx context.Context, ev QueueEvent, meta kafka.Message) error

// KafkaConsumer reads dispatch + retry topics with a consumer group.
type KafkaConsumer struct {
	reader  *kafka.Reader
	handler MessageHandler
	cfg     KafkaConfig
}

func NewKafkaConsumer(cfg KafkaConfig, handler MessageHandler) (*KafkaConsumer, error) {
	if !cfg.Enabled() {
		return nil, fmt.Errorf("kafka brokers required")
	}
	if handler == nil {
		return nil, fmt.Errorf("handler required")
	}
	startOffset := int64(kafka.LastOffset)
	if cfg.StartOffset == "earliest" {
		startOffset = kafka.FirstOffset
	}
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        cfg.Brokers,
		GroupID:        cfg.ConsumerGroup,
		GroupTopics:    []string{cfg.TopicDispatch, cfg.TopicRetry},
		MinBytes:       1,
		MaxBytes:       10e6,
		MaxWait:        500 * time.Millisecond,
		CommitInterval: time.Second,
		StartOffset:    startOffset,
	})
	return &KafkaConsumer{reader: reader, handler: handler, cfg: cfg}, nil
}

func (c *KafkaConsumer) Close() error {
	if c == nil || c.reader == nil {
		return nil
	}
	return c.reader.Close()
}

// Run blocks until ctx is cancelled.
func (c *KafkaConsumer) Run(ctx context.Context) error {
	log.Printf("[notify:kafka] consumer group=%s topics=[%s,%s] start_offset=%s ttl=%s",
		c.cfg.ConsumerGroup, c.cfg.TopicDispatch, c.cfg.TopicRetry, c.cfg.StartOffset, c.cfg.MessageTTL)
	for {
		if err := c.readOne(ctx); err != nil {
			if ctx.Err() != nil {
				return nil
			}
			if err == io.EOF {
				continue
			}
			log.Printf("[notify:kafka] read: %v", err)
			time.Sleep(time.Second)
		}
	}
}

func (c *KafkaConsumer) readOne(ctx context.Context) error {
	m, err := c.reader.FetchMessage(ctx)
	if err != nil {
		return err
	}
	var ev QueueEvent
	if err := json.Unmarshal(m.Value, &ev); err != nil {
		log.Printf("[notify:kafka] bad json offset=%d: %v", m.Offset, err)
		_ = c.reader.CommitMessages(ctx, m)
		return nil
	}
	ev.OriginTopic = m.Topic
	ev.OriginPartition = m.Partition
	ev.OriginOffset = m.Offset

	if err := c.handler(ctx, ev, m); err != nil {
		return err
	}
	return c.reader.CommitMessages(ctx, m)
}
