package payment

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
)

// RazorpayProvider creates Razorpay orders (UPI, card, netbanking, wallet).
type RazorpayProvider struct {
	keyID     string
	keySecret string
}

func NewRazorpayProvider() *RazorpayProvider {
	return &RazorpayProvider{
		keyID:     env("RAZORPAY_KEY_ID"),
		keySecret: env("RAZORPAY_KEY_SECRET"),
	}
}

func (p *RazorpayProvider) Name() string { return "razorpay" }

func (p *RazorpayProvider) Channels() []Channel {
	return []Channel{ChannelUPI, ChannelCard, ChannelNetBanking, ChannelWallet}
}

func (p *RazorpayProvider) configured() bool {
	return p.keyID != "" && p.keySecret != ""
}

func (p *RazorpayProvider) Create(ctx context.Context, req ProviderRequest) (ProviderResult, error) {
	if !p.configured() {
		return ProviderResult{}, fmt.Errorf("razorpay: RAZORPAY_KEY_ID and RAZORPAY_KEY_SECRET required")
	}
	body := map[string]any{
		"amount":   req.AmountCents,
		"currency": req.Currency,
		"receipt":  req.IntentID,
		"notes": map[string]string{
			"tenant":   req.TenantSlug,
			"hospital": req.HospitalID,
			"bill":     req.BillID,
		},
	}
	auth := base64.StdEncoding.EncodeToString([]byte(p.keyID + ":" + p.keySecret))
	raw, _, err := postJSON(ctx, "https://api.razorpay.com/v1/orders", map[string]string{
		"Authorization": "Basic " + auth,
	}, body)
	if err != nil {
		return ProviderResult{}, err
	}
	var out struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return ProviderResult{}, err
	}
	return ProviderResult{
		ProviderPaymentID: out.ID,
		CheckoutURL:       fmt.Sprintf("https://checkout.razorpay.com/v1/checkout.js?order_id=%s", out.ID),
	}, nil
}

func (p *RazorpayProvider) Confirm(ctx context.Context, providerPaymentID string, req ProviderRequest) (ProviderResult, error) {
	_ = ctx
	_ = req
	return ProviderResult{ProviderPaymentID: providerPaymentID, Completed: true}, nil
}
