package notify

import (
	"context"

	n "ipd/pkg/notify"
)

// Worker is a Postgres poll fallback when Kafka is disabled (local dev).
type Worker struct {
	store     *Store
	processor *Processor
	cfg       n.WorkerConfig
}

func NewWorker(store *Store, registry *n.Registry, cfg n.WorkerConfig, bus *n.KafkaBus, kafkaCfg n.KafkaConfig) *Worker {
	return &Worker{
		store:     store,
		processor: NewProcessor(store, registry, cfg, bus, kafkaCfg),
		cfg:       cfg,
	}
}

// RunOnce processes one batch via DB claim (fallback only).
func (w *Worker) RunOnce(ctx context.Context) error {
	if err := w.processSendable(ctx); err != nil {
		return err
	}
	return w.processAckExpired(ctx)
}

func (w *Worker) processSendable(ctx context.Context) error {
	msgs, err := w.store.ClaimSendable(ctx, w.cfg.BatchSize)
	if err != nil {
		return err
	}
	for _, m := range msgs {
		_ = w.processor.dispatchMessage(ctx, m, false)
	}
	return nil
}

func (w *Worker) processAckExpired(ctx context.Context) error {
	msgs, err := w.store.ClaimAckExpired(ctx, w.cfg.BatchSize)
	if err != nil {
		return err
	}
	for _, m := range msgs {
		if m.AttemptCount >= m.MaxAttempts {
			_ = w.processor.moveToDLQ(ctx, m, "acknowledgement timeout: max attempts exceeded")
			continue
		}
		_ = w.processor.dispatchMessage(ctx, m, true)
	}
	return nil
}
