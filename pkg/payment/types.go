package payment

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Channel is the payment rail.
type Channel string

const (
	ChannelCash        Channel = "cash"
	ChannelUPI         Channel = "upi"
	ChannelCard        Channel = "card"
	ChannelNetBanking  Channel = "netbanking"
	ChannelWallet      Channel = "wallet"
	ChannelPOS         Channel = "pos"
)

func (c Channel) Valid() bool {
	switch c {
	case ChannelCash, ChannelUPI, ChannelCard, ChannelNetBanking, ChannelWallet, ChannelPOS:
		return true
	default:
		return false
	}
}

// Status is persisted on payment_intents.
type Status string

const (
	StatusPending         Status = "pending"
	StatusProcessing      Status = "processing"
	StatusRequiresAction  Status = "requires_action"
	StatusSucceeded       Status = "succeeded"
	StatusFailed          Status = "failed"
	StatusCancelled       Status = "cancelled"
	StatusRetryScheduled  Status = "retry_scheduled"
	StatusDLQ             Status = "dlq"
)

// CreateIntentRequest starts a payment.
type CreateIntentRequest struct {
	TenantSlug     string
	HospitalID     uuid.UUID
	BillID         *uuid.UUID
	IdempotencyKey string
	Channel        Channel
	Provider       string
	AmountCents    int
	Currency       string
	PayerReference string
	Metadata       map[string]any
	MaxAttempts    int
}

// Intent is the API/worker view of a payment_intents row.
type Intent struct {
	ID                string          `json:"id"`
	TenantSlug        string          `json:"tenant_slug"`
	HospitalID        string          `json:"hospital_id"`
	BillID            string          `json:"bill_id,omitempty"`
	IdempotencyKey    string          `json:"idempotency_key,omitempty"`
	Channel           Channel         `json:"channel"`
	Provider          string          `json:"provider,omitempty"`
	AmountCents       int             `json:"amount_cents"`
	Currency          string          `json:"currency"`
	Status            Status          `json:"status"`
	ProviderPaymentID string          `json:"provider_payment_id,omitempty"`
	CheckoutURL       string          `json:"checkout_url,omitempty"`
	ClientSecret      string          `json:"client_secret,omitempty"`
	PayerReference    string          `json:"payer_reference,omitempty"`
	Metadata          json.RawMessage `json:"metadata,omitempty"`
	LastError         string          `json:"last_error,omitempty"`
	AttemptCount      int             `json:"attempt_count"`
	MaxAttempts       int             `json:"max_attempts"`
	NextRetryAt       *time.Time      `json:"next_retry_at,omitempty"`
	ExpiresAt         *time.Time      `json:"expires_at,omitempty"`
	SucceededAt       *time.Time      `json:"succeeded_at,omitempty"`
	DLQAt             *time.Time      `json:"dlq_at,omitempty"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
}

// ProviderRequest is passed to gateway adapters.
type ProviderRequest struct {
	IntentID       string
	TenantSlug     string
	HospitalID     string
	BillID         string
	Channel        Channel
	AmountCents    int
	Currency       string
	PayerReference string
	Metadata       map[string]any
	Attempt        int
}

// ProviderResult is returned after create/capture at the gateway.
type ProviderResult struct {
	ProviderPaymentID string
	CheckoutURL       string
	ClientSecret      string
	// Completed true when funds are captured synchronously (cash/manual confirm).
	Completed bool
}
