package notify

import (
	"context"
	"log"

	n "ipd/pkg/notify"
)

// Service is the application API for enqueueing and acknowledging notifications.
type Service struct {
	store    *Store
	bus      *n.KafkaBus
	kafkaCfg n.KafkaConfig
}

func NewService(store *Store, bus *n.KafkaBus, kafkaCfg n.KafkaConfig) *Service {
	return &Service{store: store, bus: bus, kafkaCfg: kafkaCfg}
}

func (s *Service) Enqueue(ctx context.Context, req n.EnqueueRequest) (n.Message, error) {
	msg, err := s.store.Enqueue(ctx, req)
	if err != nil {
		return msg, err
	}
	if s.bus != nil {
		ev := n.NewDispatchEvent(msg, s.kafkaCfg.MessageTTL)
		if pubErr := s.bus.PublishDispatch(ctx, ev); pubErr != nil {
			log.Printf("[notify] kafka publish dispatch %s: %v", msg.ID, pubErr)
		}
	}
	return msg, nil
}

func (s *Service) Get(ctx context.Context, id string) (n.Message, error) {
	return s.store.GetByID(ctx, id)
}

func (s *Service) Acknowledge(ctx context.Context, id, providerMessageID string) error {
	return s.store.Acknowledge(ctx, id, providerMessageID)
}

func (s *Service) AcknowledgeByProviderMessageID(ctx context.Context, providerMessageID string) (int64, error) {
	return s.store.AcknowledgeByProviderMessageID(ctx, providerMessageID)
}
