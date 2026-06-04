DROP INDEX IF EXISTS bill_payments_intent_uq;
ALTER TABLE bill_payments DROP COLUMN IF EXISTS payment_intent_id;
ALTER TABLE bill_payments DROP CONSTRAINT IF EXISTS bill_payments_method_check;
ALTER TABLE bill_payments ADD CONSTRAINT bill_payments_method_check CHECK (method IN ('cash'));
DROP TABLE IF EXISTS payment_attempts;
DROP TABLE IF EXISTS payment_intents;
