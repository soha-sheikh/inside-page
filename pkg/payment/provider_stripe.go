package payment

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

// StripeProvider creates PaymentIntents for card/UPI/wallet.
type StripeProvider struct {
	secretKey string
}

func NewStripeProvider() *StripeProvider {
	return &StripeProvider{secretKey: env("STRIPE_SECRET_KEY")}
}

func (p *StripeProvider) Name() string { return "stripe" }

func (p *StripeProvider) Channels() []Channel {
	return []Channel{ChannelCard, ChannelUPI, ChannelWallet}
}

func (p *StripeProvider) Create(ctx context.Context, req ProviderRequest) (ProviderResult, error) {
	if p.secretKey == "" {
		return ProviderResult{}, fmt.Errorf("stripe: STRIPE_SECRET_KEY required")
	}
	form := url.Values{}
	form.Set("amount", fmt.Sprintf("%d", req.AmountCents))
	form.Set("currency", strings.ToLower(req.Currency))
	form.Set("metadata[intent_id]", req.IntentID)
	form.Set("metadata[tenant]", req.TenantSlug)
	form.Set("automatic_payment_methods[enabled]", "true")
	raw, _, err := postForm(ctx, "https://api.stripe.com/v1/payment_intents", map[string]string{
		"Authorization": "Bearer " + p.secretKey,
	}, form)
	if err != nil {
		return ProviderResult{}, err
	}
	var out struct {
		ID           string `json:"id"`
		ClientSecret string `json:"client_secret"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return ProviderResult{}, err
	}
	return ProviderResult{
		ProviderPaymentID: out.ID,
		ClientSecret:      out.ClientSecret,
	}, nil
}

func (p *StripeProvider) Confirm(ctx context.Context, providerPaymentID string, req ProviderRequest) (ProviderResult, error) {
	_ = ctx
	_ = req
	return ProviderResult{ProviderPaymentID: providerPaymentID, Completed: true}, nil
}
