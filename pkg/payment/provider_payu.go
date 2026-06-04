package payment

import (
	"context"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"net/url"
)

// PayUProvider initiates PayU India payment links (hash-based redirect flow).
type PayUProvider struct {
	key     string
	salt    string
	merchant string
	baseURL string
}

func NewPayUProvider() *PayUProvider {
	base := env("PAYU_BASE_URL")
	if base == "" {
		base = "https://secure.payu.in"
	}
	return &PayUProvider{
		key:      env("PAYU_MERCHANT_KEY"),
		salt:     env("PAYU_MERCHANT_SALT"),
		merchant: env("PAYU_MERCHANT_ID"),
		baseURL:  base,
	}
}

func (p *PayUProvider) Name() string { return "payu" }

func (p *PayUProvider) Channels() []Channel {
	return []Channel{ChannelUPI, ChannelCard, ChannelNetBanking, ChannelWallet}
}

func (p *PayUProvider) Create(ctx context.Context, req ProviderRequest) (ProviderResult, error) {
	_ = ctx
	if p.key == "" || p.salt == "" {
		return ProviderResult{}, fmt.Errorf("payu: PAYU_MERCHANT_KEY and PAYU_MERCHANT_SALT required")
	}
	txnID := req.IntentID
	amount := fmt.Sprintf("%.2f", float64(req.AmountCents)/100)
	product := "ipd-bill"
	email := "billing@hospital.local"
	firstname := "Patient"
	if req.PayerReference != "" {
		firstname = req.PayerReference
	}
	hashStr := p.key + "|" + txnID + "|" + amount + "|" + product + "|" + firstname + "|" + email +
		"|||||||||||" + p.salt
	sum := sha512.Sum512([]byte(hashStr))
	hash := hex.EncodeToString(sum[:])
	q := url.Values{}
	q.Set("key", p.key)
	q.Set("txnid", txnID)
	q.Set("amount", amount)
	q.Set("productinfo", product)
	q.Set("firstname", firstname)
	q.Set("email", email)
	q.Set("phone", "9999999999")
	q.Set("surl", env("PAYU_SUCCESS_URL"))
	q.Set("furl", env("PAYU_FAILURE_URL"))
	q.Set("hash", hash)
	if p.merchant != "" {
		q.Set("udf1", p.merchant)
	}
	checkout := p.baseURL + "/_payment?" + q.Encode()
	return ProviderResult{
		ProviderPaymentID: txnID,
		CheckoutURL:       checkout,
	}, nil
}

func (p *PayUProvider) Confirm(ctx context.Context, providerPaymentID string, req ProviderRequest) (ProviderResult, error) {
	_ = ctx
	_ = req
	return ProviderResult{ProviderPaymentID: providerPaymentID, Completed: true}, nil
}
