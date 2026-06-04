package payment

import "time"

type QueueKind string

const (
	QueueKindDispatch  QueueKind = "dispatch"
	QueueKindRetry     QueueKind = "retry"
	QueueKindDLQRecord QueueKind = "dlq_record"
)

// QueueEvent is the Kafka payload for payment processing.
type QueueEvent struct {
	Kind            QueueKind `json:"kind"`
	IntentID        string    `json:"intent_id"`
	TenantSlug      string    `json:"tenant_slug"`
	HospitalID      string    `json:"hospital_id"`
	Attempt         int       `json:"attempt"`
	NotBefore       time.Time `json:"not_before"`
	EnqueuedAt      time.Time `json:"enqueued_at"`
	ExpiresAt       time.Time `json:"expires_at"`
	Reason          string    `json:"reason,omitempty"`
	OriginTopic     string    `json:"origin_topic,omitempty"`
	OriginOffset    int64     `json:"origin_offset,omitempty"`
	OriginPartition int       `json:"origin_partition,omitempty"`
}

func (e QueueEvent) PartitionKey() string {
	if e.HospitalID != "" {
		return e.TenantSlug + ":" + e.HospitalID
	}
	return e.TenantSlug + ":" + e.IntentID
}

func NewDispatchEvent(intent Intent, ttl time.Duration) QueueEvent {
	now := time.Now()
	return QueueEvent{
		Kind:       QueueKindDispatch,
		IntentID:   intent.ID,
		TenantSlug: intent.TenantSlug,
		HospitalID: intent.HospitalID,
		Attempt:    0,
		NotBefore:  now,
		EnqueuedAt: now,
		ExpiresAt:  now.Add(ttl),
	}
}
