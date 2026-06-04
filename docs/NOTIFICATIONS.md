# Notification service

Plug-and-play outbound notifications (email, SMS, push) with **provider switching**, **retries**, and **DLQ** when delivery fails or acknowledgement is missing.

## Architecture

| Component | Role |
|-----------|------|
| **Platform API** | `POST /v1/notifications` enqueues a durable row in Postgres |
| **Notifier** (`cmd/notifier`) | **Kafka consumer** on dispatch + retry topics (Postgres poll fallback if `KAFKA_BROKERS` unset) |
| **Postgres** | Durable state, idempotency, status API, delivery attempt audit |
| **`pkg/notify`** | Provider interface + registry (swap vendors without changing callers) |
| **`pkg/notify`** (`provider_*.go`) | `log`, `noop`, `webhook-*`, plus vendor adapters below (registered when env is set) |

### Kafka queue (production path)

1. API inserts Postgres row (`pending`), then publishes to **`ipd.notifications.dispatch`**.
2. Notifier runs as a **consumer group** (`KAFKA_NOTIFY_CONSUMER_GROUP`) on **dispatch + retry** topics.
3. Partition key **`tenant:recipient`** keeps ordering per user and spreads load.
4. On failure → **`ipd.notifications.retry`** with `not_before` (backoff). On exhaustion → **`ipd.notifications.dlq`** + Postgres `status=dlq`.
5. **Offsets committed** only after handle (skip stale / already-delivered without sending).
6. **`NOTIFY_KAFKA_START_OFFSET=latest`** — new deploys do not replay old Kafka backlog to users.
7. **`NOTIFY_MESSAGE_TTL`** — events past `expires_at` are cancelled (stale protection).

If `KAFKA_BROKERS` is unset, notifier falls back to **Postgres poll** (local dev only).

### Lifecycle

```
pending → sending → delivered          (provider acks synchronously)
                 → sent → delivered    (async ack via webhook or POST …/ack)
                 → retry_scheduled → … (exponential backoff)
                 → dlq                (max attempts or ack timeout)
```

- **Retry**: send failures and missing ack after `NOTIFY_ACK_TIMEOUT` increment `attempt_count` and schedule `next_retry_at`.
- **DLQ**: `status = dlq` when `attempt_count >= max_attempts` or ack retries are exhausted.

## Configuration

Set per channel (restart worker to switch provider):

| Env | Default | Description |
|-----|---------|-------------|
| `NOTIFY_EMAIL_PROVIDER` | `log` | Active email provider name |
| `NOTIFY_SMS_PROVIDER` | `log` | Active SMS provider |
| `NOTIFY_PUSH_PROVIDER` | `log` | Active push provider |
| `NOTIFY_*_FALLBACK_PROVIDER` | — | Used if primary send fails |
| `NOTIFY_WEBHOOK_URL` | — | Registers `webhook-email`, `webhook-sms`, `webhook-push` |
| `NOTIFY_MAX_ATTEMPTS` | `5` | Before DLQ |
| `NOTIFY_ACK_TIMEOUT` | `24h` | Wait for delivery ack |
| `NOTIFY_RETRY_BASE` | `30s` | Exponential backoff base |
| `NOTIFY_POLL_INTERVAL` | `5s` | Postgres poll interval (fallback when Kafka disabled) |
| `KAFKA_BROKERS` | — | Required for queue mode (comma-separated) |
| `KAFKA_TOPIC_NOTIFY_DISPATCH` | `ipd.notifications.dispatch` | Primary queue |
| `KAFKA_TOPIC_NOTIFY_RETRY` | `ipd.notifications.retry` | Delayed retry + ack checks |
| `KAFKA_TOPIC_NOTIFY_DLQ` | `ipd.notifications.dlq` | Dead letters (monitoring) |
| `KAFKA_NOTIFY_CONSUMER_GROUP` | `ipd-notifier` | Consumer group (offsets) |
| `NOTIFY_KAFKA_START_OFFSET` | `latest` | `latest` avoids stale backlog on new deploy |
| `NOTIFY_MESSAGE_TTL` | `168h` | Skip / cancel events past TTL |

Local Compose: `docker compose up notifier` (or full stack).

### Vendor adapters (prod switch)

Adapters register **only when credentials are present**. Defaults remain `log` until you set `NOTIFY_*_PROVIDER` and vendor env.

| Provider name | Channel | Switch env | Required credentials |
|---------------|---------|------------|----------------------|
| `sendgrid` | email | `NOTIFY_EMAIL_PROVIDER=sendgrid` | `SENDGRID_API_KEY`, `SENDGRID_FROM_EMAIL` |
| `twilio` | sms | `NOTIFY_SMS_PROVIDER=twilio` | `TWILIO_ACCOUNT_SID`, `TWILIO_AUTH_TOKEN`, `TWILIO_FROM_NUMBER` or `TWILIO_MESSAGING_SERVICE_SID` |
| `message91` | sms | `NOTIFY_SMS_PROVIDER=message91` | `MESSAGE91_AUTH_KEY` (+ optional `MESSAGE91_SENDER_ID`, `MESSAGE91_TEMPLATE_ID`) |
| `gupshup` | sms | `NOTIFY_SMS_PROVIDER=gupshup` | `GUPSHUP_USERID`, `GUPSHUP_PASSWORD`, `GUPSHUP_SOURCE` |
| `fcm` | push | `NOTIFY_PUSH_PROVIDER=fcm` | `FCM_SERVER_KEY` **or** `FCM_PROJECT_ID` + `FCM_SERVICE_ACCOUNT_JSON` |
| `apns` | push | `NOTIFY_PUSH_PROVIDER=apns` | `APNS_KEY_ID`, `APNS_TEAM_ID`, `APNS_TOPIC`, `APNS_KEY_P8` |
| `webhook-email` / `webhook-sms` / `webhook-push` | * | `NOTIFY_*_PROVIDER=webhook-…` | `NOTIFY_WEBHOOK_URL` |

**Example (prod SMS via Twilio):**

```bash
NOTIFY_SMS_PROVIDER=twilio
TWILIO_ACCOUNT_SID=AC…
TWILIO_AUTH_TOKEN=…
TWILIO_FROM_NUMBER=+1…
```

Restart `notifier` after changing env. Existing hospital APIs are unchanged; only explicit `POST /v1/notifications` uses this stack.

See **[NOTIFICATIONS_SEQUENCE.md](./NOTIFICATIONS_SEQUENCE.md)** for a discharge → Twilio → webhook ack sequence diagram.

### Discharge trigger (opt-in)

When `NOTIFY_ON_DISCHARGE=true`, a successful `POST …/encounters/{id}/discharge` enqueues email (if `contact_email`) and SMS (if `phone_norm`). Failures are logged only; discharge still returns `204`.

## API

All routes require `X-Tenant-Slug` and JWT (same as other `/v1` routes).

**Enqueue**

```http
POST /v1/notifications
Content-Type: application/json

{
  "channel": "email",
  "recipient": "patient@example.com",
  "subject": "Discharge summary",
  "body": "Your visit is complete.",
  "idempotency_key": "discharge-enc-123",
  "provider": "",
  "payload": { "encounter_id": "…" }
}
```

**Acknowledge** (provider webhook or manual)

```http
POST /v1/notifications/{id}/ack
{ "provider_message_id": "twilio-SM…" }
```

**Status**

```http
GET /v1/notifications/{id}
```

## Adding another vendor

1. Add `pkg/notify/provider_<vendor>.go` implementing `Provider`.
2. Register in `RegisterVendorProviders` when `*FromEnv()` returns ok.
3. Document env vars here and in `.env.example`.
4. Wire delivery webhooks → `POST /v1/notifications/{id}/ack` where the vendor is async.

## Operations

- **DLQ inspection**: `SELECT * FROM notification_messages WHERE status = 'dlq' ORDER BY dlq_at DESC;`
- **Attempts**: `notification_delivery_attempts` per message
- Re-drive DLQ manually by setting `status = 'pending'`, clearing `dlq_at`, and resetting `attempt_count` (operational script TBD)
