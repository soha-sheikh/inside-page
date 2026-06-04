package payment

import (
	"context"

	p "ipd/pkg/payment"
)

// Worker is Postgres poll fallback when Kafka is disabled.
type Worker struct {
	store     *Store
	processor *Processor
	cfg       p.WorkerConfig
}

func NewWorker(store *Store, registry *p.Registry, cfg p.WorkerConfig, bus *p.KafkaBus, kafkaCfg p.KafkaConfig, settler *Settler) *Worker {
	return &Worker{
		store:     store,
		processor: NewProcessor(store, registry, cfg, bus, kafkaCfg, settler),
		cfg:       cfg,
	}
}

func (w *Worker) RunOnce(ctx context.Context) error {
	intents, err := w.store.ClaimProcessable(ctx, w.cfg.BatchSize)
	if err != nil {
		return err
	}
	for _, in := range intents {
		ev := p.QueueEvent{
			IntentID:   in.ID,
			TenantSlug: in.TenantSlug,
			HospitalID: in.HospitalID,
			EnqueuedAt: in.CreatedAt,
		}
		_ = w.processor.HandleQueueEvent(ctx, ev)
	}
	return nil
}
