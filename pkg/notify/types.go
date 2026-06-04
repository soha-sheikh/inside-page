package notify

import (
	"encoding/json"
	"time"
)

// Channel is the delivery medium.
type Channel string

const (
	ChannelEmail Channel = "email"
	ChannelSMS   Channel = "sms"
	ChannelPush  Channel = "push"
)

func (c Channel) Valid() bool {
	switch c {
	case ChannelEmail, ChannelSMS, ChannelPush:
		return true
	default:
		return false
	}
}

// Status is the lifecycle state persisted in notification_messages.
type Status string

const (
	StatusPending        Status = "pending"
	StatusSending        Status = "sending"
	StatusSent           Status = "sent"
	StatusDelivered      Status = "delivered"
	StatusRetryScheduled Status = "retry_scheduled"
	StatusDLQ            Status = "dlq"
	StatusCancelled      Status = "cancelled"
)

// OutboundMessage is the provider-facing payload.
type OutboundMessage struct {
	ID           string
	TenantSlug   string
	Channel      Channel
	Recipient    string
	Subject      string
	Body         string
	Payload      map[string]any
	Attempt      int
}

// SendResult is returned by a Provider after dispatch.
type SendResult struct {
	// ProviderMessageID is the upstream vendor id (Twilio SID, SendGrid id, etc.).
	ProviderMessageID string
	// Acknowledged true when the provider confirms delivery synchronously.
	// When false, the worker sets status=sent and waits for Acknowledge() or webhook.
	Acknowledged bool
}

// EnqueueRequest creates a queued notification.
type EnqueueRequest struct {
	TenantSlug      string
	IdempotencyKey  string
	Channel         Channel
	Provider        string // optional override; empty = worker default for channel
	Recipient       string
	Subject         string
	Body            string
	Payload         map[string]any
	MaxAttempts     int
}

// Message is a stored notification row (API / worker).
type Message struct {
	ID                string          `json:"id"`
	TenantSlug        string          `json:"tenant_slug"`
	IdempotencyKey    string          `json:"idempotency_key,omitempty"`
	Channel           Channel         `json:"channel"`
	Provider          string          `json:"provider,omitempty"`
	Recipient         string          `json:"recipient"`
	Subject           string          `json:"subject,omitempty"`
	Body              string          `json:"body"`
	Payload           json.RawMessage `json:"payload,omitempty"`
	Status            Status          `json:"status"`
	ProviderMessageID string          `json:"provider_message_id,omitempty"`
	LastError         string          `json:"last_error,omitempty"`
	AttemptCount      int             `json:"attempt_count"`
	MaxAttempts       int             `json:"max_attempts"`
	NextRetryAt       *time.Time      `json:"next_retry_at,omitempty"`
	AckDeadlineAt     *time.Time      `json:"ack_deadline_at,omitempty"`
	AcknowledgedAt    *time.Time      `json:"acknowledged_at,omitempty"`
	DLQAt             *time.Time      `json:"dlq_at,omitempty"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
}
