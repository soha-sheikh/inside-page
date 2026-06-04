package payment

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

// ManualProvider covers cash desk and in-hospital POS confirmation without an external API.
type ManualProvider struct{}

func NewManualProvider() *ManualProvider { return &ManualProvider{} }

func (p *ManualProvider) Name() string { return "manual" }

func (p *ManualProvider) Channels() []Channel {
	return []Channel{ChannelCash, ChannelPOS, ChannelUPI, ChannelCard}
}

func (p *ManualProvider) Create(ctx context.Context, req ProviderRequest) (ProviderResult, error) {
	_ = ctx
	id := uuid.NewString()
	ref := fmt.Sprintf("manual-%s", id)
	// Cash is captured immediately at the desk; card/UPI/POS await Confirm.
	completed := req.Channel == ChannelCash
	return ProviderResult{
		ProviderPaymentID: ref,
		Completed:         completed,
	}, nil
}

func (p *ManualProvider) Confirm(ctx context.Context, providerPaymentID string, req ProviderRequest) (ProviderResult, error) {
	_ = ctx
	if providerPaymentID == "" {
		return ProviderResult{}, fmt.Errorf("manual: provider_payment_id required")
	}
	return ProviderResult{ProviderPaymentID: providerPaymentID, Completed: true}, nil
}
