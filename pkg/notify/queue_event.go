package notify

import "time"

// QueueKind distinguishes dispatch, delayed retry, and ack-deadline checks.
type QueueKind string

const (
	QueueKindDispatch  QueueKind = "dispatch"
	QueueKindRetry     QueueKind = "retry"
	QueueKindAckCheck  QueueKind = "ack_check"
	QueueKindDLQRecord QueueKind = "dlq_record"
)

// QueueEvent is the Kafka payload for notification delivery (partition key: tenant:recipient).
type QueueEvent struct {
	Kind          QueueKind `json:"kind"`
	MessageID     string    `json:"message_id"`
	TenantSlug    string    `json:"tenant_slug"`
	Recipient     string    `json:"recipient"`
	Attempt       int       `json:"attempt"`
	NotBefore     time.Time `json:"not_before"`
	EnqueuedAt    time.Time `json:"enqueued_at"`
	ExpiresAt     time.Time `json:"expires_at"`
	Reason        string    `json:"reason,omitempty"`
	OriginTopic   string    `json:"origin_topic,omitempty"`
	OriginOffset  int64     `json:"origin_offset,omitempty"`
	OriginPartition int     `json:"origin_partition,omitempty"`
}

// PartitionKey groups messages per tenant+recipient (ordering, avoids cross-user bombard).
func (e QueueEvent) PartitionKey() string {
	return e.TenantSlug + ":" + e.Recipient
}
