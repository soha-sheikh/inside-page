package payment

import (
	"context"
	"fmt"
	"log"
	"time"

	p "ipd/pkg/payment"
)

type Processor struct {
	store    *Store
	registry *p.Registry
	cfg      p.WorkerConfig
	bus      *p.KafkaBus
	kafkaCfg p.KafkaConfig
	settler  *Settler
}

func NewProcessor(store *Store, registry *p.Registry, cfg p.WorkerConfig, bus *p.KafkaBus, kafkaCfg p.KafkaConfig, settler *Settler) *Processor {
	return &Processor{store: store, registry: registry, cfg: cfg, bus: bus, kafkaCfg: kafkaCfg, settler: settler}
}

func (pr *Processor) HandleQueueEvent(ctx context.Context, ev p.QueueEvent) error {
	if ev.IntentID == "" {
		return nil
	}
	now := time.Now()
	if !ev.ExpiresAt.IsZero() && now.After(ev.ExpiresAt) {
		_ = pr.store.MarkCancelled(ctx, ev.IntentID, "intent expired")
		return nil
	}
	if ev.NotBefore.After(now) {
		return pr.requeueRetry(ctx, ev, ev.NotBefore, "not_before")
	}

	intent, err := pr.store.GetByID(ctx, ev.IntentID)
	if err != nil {
		return nil
	}
	if intent.Status == p.StatusSucceeded || intent.Status == p.StatusDLQ || intent.Status == p.StatusCancelled {
		return nil
	}
	return pr.processIntent(ctx, intent)
}

func (pr *Processor) processIntent(ctx context.Context, intent p.Intent) error {
	ok, err := pr.store.TryMarkProcessing(ctx, intent.ID)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	intent, err = pr.store.GetByID(ctx, intent.ID)
	if err != nil {
		return err
	}

	attempt, err := pr.store.IncrementAttempt(ctx, intent.ID)
	if err != nil {
		return err
	}

	provider, name, err := pr.registry.ResolveWithFallback(intent.Channel, intent.Provider)
	if err != nil {
		return pr.fail(ctx, intent, attempt, name, err)
	}
	_ = pr.store.SetProvider(ctx, intent.ID, name)

	req := providerRequestFromIntent(intent, attempt)
	res, createErr := provider.Create(ctx, req)
	if createErr != nil {
		_ = pr.store.LogAttempt(ctx, intent.ID, attempt, name, false, "", createErr.Error())
		return pr.fail(ctx, intent, attempt, name, createErr)
	}
	_ = pr.store.LogAttempt(ctx, intent.ID, attempt, name, true, res.ProviderPaymentID, "")

	if res.Completed {
		if err := pr.store.MarkSucceeded(ctx, intent.ID, res.ProviderPaymentID); err != nil {
			return err
		}
		intent, _ = pr.store.GetByID(ctx, intent.ID)
		if pr.settler != nil {
			_ = pr.settler.SettleFromIntent(ctx, intent)
		}
		return nil
	}

	if err := pr.store.MarkRequiresAction(ctx, intent.ID, name, res.ProviderPaymentID, res.CheckoutURL, res.ClientSecret); err != nil {
		return err
	}
	log.Printf("[payment] intent %s awaiting action provider=%s ref=%s", intent.ID, name, res.ProviderPaymentID)
	return nil
}

func (pr *Processor) fail(ctx context.Context, intent p.Intent, attempt int, providerName string, err error) error {
	errText := err.Error()
	if providerName != "" {
		errText = fmt.Sprintf("[%s] %s", providerName, errText)
	}
	if attempt >= intent.MaxAttempts {
		return pr.moveToDLQ(ctx, intent, errText)
	}
	next := time.Now().Add(p.RetryDelay(attempt, pr.cfg.RetryBase, pr.cfg.RetryMax))
	_ = pr.store.ScheduleRetry(ctx, intent.ID, attempt, errText, next)
	return pr.requeueRetry(ctx, p.QueueEvent{
		IntentID:   intent.ID,
		TenantSlug: intent.TenantSlug,
		HospitalID: intent.HospitalID,
		Attempt:    attempt,
		EnqueuedAt: intent.CreatedAt,
		ExpiresAt:  intent.CreatedAt.Add(pr.kafkaCfg.MessageTTL),
	}, next, errText)
}

func (pr *Processor) moveToDLQ(ctx context.Context, intent p.Intent, reason string) error {
	if err := pr.store.MoveToDLQ(ctx, intent.ID, reason); err != nil {
		return err
	}
	if pr.bus != nil {
		ev := p.QueueEvent{
			IntentID:   intent.ID,
			TenantSlug: intent.TenantSlug,
			HospitalID: intent.HospitalID,
			Reason:     reason,
			EnqueuedAt: intent.CreatedAt,
			ExpiresAt:  intent.CreatedAt.Add(pr.kafkaCfg.MessageTTL),
		}
		if err := pr.bus.PublishDLQ(ctx, ev); err != nil {
			log.Printf("[payment:kafka] dlq publish %s: %v", intent.ID, err)
		}
	}
	return nil
}

func (pr *Processor) requeueRetry(ctx context.Context, ev p.QueueEvent, notBefore time.Time, reason string) error {
	if pr.bus == nil {
		return nil
	}
	ev.NotBefore = notBefore
	ev.Reason = reason
	return pr.bus.PublishRetry(ctx, ev)
}
