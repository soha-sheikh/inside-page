# Notification flow: discharge → Twilio → ack

End-to-end path for **SMS discharge** with Twilio and delivery acknowledgement.

## Sequence diagram

```mermaid
sequenceDiagram
  participant UI as Web / Clinical UI
  participant API as Platform API
  participant DB as Postgres
  participant K as Kafka dispatch topic
  participant N as Notifier consumer
  participant R as Provider registry
  participant T as Twilio
  participant KR as Kafka retry topic
  participant WH as Webhook POST

  UI->>API: POST …/encounters/{id}/discharge
  API->>DB: DischargeEncounter (clinical)
  Note over API: NOTIFY_ON_DISCHARGE=true
  API->>DB: INSERT notification_messages (pending, sms)
  API->>K: Publish dispatch (key=demo:+91…)
  API-->>UI: 204 No Content

  K->>N: consume (consumer group, commit after handle)
  N->>DB: TryMarkSending + send via twilio
  N->>R: ResolveWithFallback(sms → twilio)
  R->>T: POST /Messages.json
  T-->>R: 201 { sid: SM… }
  N->>DB: status=sent, ack_deadline_at
  N->>KR: Publish ack_check (not_before=deadline)
  N->>K: commit offset

  T->>WH: StatusCallback MessageStatus=delivered, MessageSid=SM…
  WH->>DB: UPDATE … SET delivered WHERE provider_message_id=SM…
  Note over DB: Or POST /v1/notifications/{id}/ack manually
```

## Email path (SendGrid)

Same enqueue step with `channel=email` when `patients.contact_email` is set. Worker uses `NOTIFY_EMAIL_PROVIDER=sendgrid` and `SendGridProvider` instead of Twilio.

## Enable discharge notifications (opt-in)

Default is **off** so board testing today is unchanged.

```bash
NOTIFY_ON_DISCHARGE=true
```

Requires `contact_email` and/or `phone_norm` on the patient. Idempotency keys: `discharge-{encounter_id}-email` / `-sms`.

## Twilio ack webhook

1. In Twilio console, set **Status Callback URL** on the number or Messaging Service:

   `https://ipd-api.example.com/v1/notifications/webhooks/twilio?token=YOUR_SECRET`

2. Set on the server:

   ```bash
   NOTIFY_WEBHOOK_TOKEN=YOUR_SECRET
   NOTIFY_SMS_PROVIDER=twilio
   ```

3. When Twilio reports `delivered` or `read`, the API marks matching rows `delivered` by `provider_message_id` (Twilio `MessageSid`).

## States (reminder)

| Status | Meaning |
|--------|---------|
| `pending` | Queued, not yet sent |
| `sent` | Vendor accepted; waiting for delivery ack |
| `delivered` | Ack received (webhook or sync) |
| `retry_scheduled` | Send failed; will retry |
| `dlq` | Max attempts or exhausted ack retries |
