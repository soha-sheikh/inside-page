package payment

import (
	"context"
	"encoding/json"
	"log"

	p "ipd/pkg/payment"
)

type Service struct {
	store    *Store
	bus      *p.KafkaBus
	kafkaCfg p.KafkaConfig
	registry *p.Registry
	settler  *Settler
	workerCfg p.WorkerConfig
}

func NewService(store *Store, bus *p.KafkaBus, kafkaCfg p.KafkaConfig, registry *p.Registry, settler *Settler, workerCfg p.WorkerConfig) *Service {
	return &Service{
		store: store, bus: bus, kafkaCfg: kafkaCfg, registry: registry,
		settler: settler, workerCfg: workerCfg,
	}
}

func (s *Service) Create(ctx context.Context, req p.CreateIntentRequest) (p.Intent, error) {
	intent, err := s.store.Create(ctx, req)
	if err != nil {
		return intent, err
	}
	s.publishDispatch(ctx, intent)
	return intent, nil
}

func (s *Service) Get(ctx context.Context, id string) (p.Intent, error) {
	return s.store.GetByID(ctx, id)
}

func (s *Service) Confirm(ctx context.Context, intentID, providerPaymentID string) (p.Intent, error) {
	intent, err := s.store.GetByID(ctx, intentID)
	if err != nil {
		return intent, err
	}
	provider, name, err := s.registry.ResolveWithFallback(intent.Channel, intent.Provider)
	if err != nil {
		return intent, err
	}
	if intent.Provider == "" {
		_ = s.store.SetProvider(ctx, intentID, name)
	}
	ref := providerPaymentID
	if ref == "" {
		ref = intent.ProviderPaymentID
	}
	req := providerRequestFromIntent(intent, 1)
	res, err := provider.Confirm(ctx, ref, req)
	if err != nil {
		return intent, err
	}
	if err := s.store.MarkSucceeded(ctx, intentID, res.ProviderPaymentID); err != nil {
		return intent, err
	}
	intent, _ = s.store.GetByID(ctx, intentID)
	if s.settler != nil {
		_ = s.settler.SettleFromIntent(ctx, intent)
	}
	return intent, nil
}

// CompleteFromWebhook marks an intent paid after a verified gateway callback.
func (s *Service) CompleteFromWebhook(ctx context.Context, providerName, providerPaymentID string) (p.Intent, error) {
	intent, err := s.store.GetByProviderPaymentID(ctx, providerName, providerPaymentID)
	if err != nil {
		return p.Intent{}, err
	}
	if intent.Status == p.StatusSucceeded {
		return intent, nil
	}
	if err := s.store.MarkSucceeded(ctx, intent.ID, providerPaymentID); err != nil {
		return intent, err
	}
	intent, _ = s.store.GetByID(ctx, intent.ID)
	if s.settler != nil {
		_ = s.settler.SettleFromIntent(ctx, intent)
	}
	return intent, nil
}

func (s *Service) publishDispatch(ctx context.Context, intent p.Intent) {
	if s.bus == nil {
		return
	}
	ev := p.NewDispatchEvent(intent, s.kafkaCfg.MessageTTL)
	if err := s.bus.PublishDispatch(ctx, ev); err != nil {
		log.Printf("[payment] kafka publish dispatch %s: %v", intent.ID, err)
	}
}

func providerRequestFromIntent(in p.Intent, attempt int) p.ProviderRequest {
	meta := map[string]any{}
	if len(in.Metadata) > 0 {
		_ = jsonUnmarshal(in.Metadata, &meta)
	}
	return p.ProviderRequest{
		IntentID:       in.ID,
		TenantSlug:     in.TenantSlug,
		HospitalID:     in.HospitalID,
		BillID:         in.BillID,
		Channel:        in.Channel,
		AmountCents:    in.AmountCents,
		Currency:       in.Currency,
		PayerReference: in.PayerReference,
		Metadata:       meta,
		Attempt:        attempt,
	}
}

func jsonUnmarshal(b []byte, v any) error {
	if len(b) == 0 {
		return nil
	}
	return json.Unmarshal(b, v)
}
