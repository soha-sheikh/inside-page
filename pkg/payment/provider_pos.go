package payment

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

// POSTerminalProvider models an integrated PoS device (webhook or staff confirm).
type POSTerminalProvider struct {
	webhookURL string
}

func NewPOSTerminalProvider() *POSTerminalProvider {
	return &POSTerminalProvider{webhookURL: env("POS_WEBHOOK_URL")}
}

func (p *POSTerminalProvider) Name() string { return "pos" }

func (p *POSTerminalProvider) Channels() []Channel { return []Channel{ChannelPOS, ChannelCard} }

func (p *POSTerminalProvider) Create(ctx context.Context, req ProviderRequest) (ProviderResult, error) {
	_ = ctx
	ref := fmt.Sprintf("pos-%s", uuid.NewString())
	if p.webhookURL != "" {
		_, _, _ = postJSON(ctx, p.webhookURL, nil, map[string]any{
			"intent_id":    req.IntentID,
			"amount_cents": req.AmountCents,
			"currency":     req.Currency,
			"terminal_ref": ref,
		})
	}
	return ProviderResult{ProviderPaymentID: ref}, nil
}

func (p *POSTerminalProvider) Confirm(ctx context.Context, providerPaymentID string, req ProviderRequest) (ProviderResult, error) {
	_ = ctx
	if providerPaymentID == "" {
		return ProviderResult{}, fmt.Errorf("pos: terminal reference required")
	}
	return ProviderResult{ProviderPaymentID: providerPaymentID, Completed: true}, nil
}
