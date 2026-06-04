# Payment layer

Gateway-agnostic payment orchestration for hospital billing. Staff and patients use one API; vendors (Razorpay, Stripe, PayU, manual cash desk, PoS) plug in behind a registry.

## Design

- **Postgres** — `payment_intents`, `payment_attempts`; successful intents link to `bill_payments.payment_intent_id`.
- **Kafka** — dispatch / retry / DLQ topics (same pattern as notifications).
- **Postgres poll** — fallback when `KAFKA_BROKERS` is unset.
- **Multi-vendor** — per-channel active provider + optional fallback (e.g. primary Stripe, fallback Razorpay for cards).
- **Existing cash flow** — `POST .../bills/:bill_id/payments` (cash only) is unchanged.

## API (additive)

| Method | Path | Description |
|--------|------|-------------|
| POST | `/v1/hospitals/:hospital_id/payment-intents` | Start checkout |
| GET | `/v1/hospitals/:hospital_id/payment-intents/:intent_id` | Poll status |
| POST | `/v1/hospitals/:hospital_id/payment-intents/:intent_id/confirm` | Manual/POS confirm |
| POST | `/v1/hospitals/:hospital_id/bills/:bill_id/payment-intents` | Bill-linked checkout |

Webhooks (no JWT; set `PAYMENT_WEBHOOK_SECRET` + `X-Payment-Webhook-Token`):

- `POST /v1/payments/webhooks/razorpay`
- `POST /v1/payments/webhooks/stripe`
- `POST /v1/payments/webhooks/payu`

## Channels and providers

| Channel | Typical providers |
|---------|-------------------|
| cash | manual |
| upi | razorpay, payu, log |
| card | stripe, razorpay, log |
| netbanking | razorpay, payu |
| wallet | razorpay, stripe |
| pos | manual, pos |

Configure via env (`PAYMENT_*_PROVIDER`). See `.env.example`.

## Worker

```bash
go run ./cmd/paymentd
```

Docker Compose service: `paymentd`.

## Bill settlement

When an intent reaches `succeeded` and has `bill_id`, the worker/API records `bill_payments` via `RecordPaymentFromIntent` (idempotent on `payment_intent_id`).
