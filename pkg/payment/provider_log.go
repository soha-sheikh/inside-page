package payment

import (
	"context"
	"fmt"
	"log"

	"github.com/google/uuid"
)

// LogProvider simulates checkout (dev / smoke tests).
type LogProvider struct {
	channels []Channel
}

func NewLogProvider(channels ...Channel) *LogProvider {
	if len(channels) == 0 {
		channels = []Channel{ChannelUPI, ChannelCard, ChannelNetBanking, ChannelWallet, ChannelPOS}
	}
	return &LogProvider{channels: channels}
}

func (p *LogProvider) Name() string { return "log" }

func (p *LogProvider) Channels() []Channel { return p.channels }

func (p *LogProvider) Create(ctx context.Context, req ProviderRequest) (ProviderResult, error) {
	_ = ctx
	id := uuid.NewString()
	log.Printf("[payment:log] create intent=%s channel=%s amount=%d %s tenant=%s",
		req.IntentID, req.Channel, req.AmountCents, req.Currency, req.TenantSlug)
	return ProviderResult{
		ProviderPaymentID: fmt.Sprintf("log-%s", id),
		CheckoutURL:       fmt.Sprintf("https://pay.local/log/%s", id),
		Completed:         false,
	}, nil
}

func (p *LogProvider) Confirm(ctx context.Context, providerPaymentID string, req ProviderRequest) (ProviderResult, error) {
	_ = ctx
	log.Printf("[payment:log] confirm ref=%s intent=%s", providerPaymentID, req.IntentID)
	return ProviderResult{ProviderPaymentID: providerPaymentID, Completed: true}, nil
}
