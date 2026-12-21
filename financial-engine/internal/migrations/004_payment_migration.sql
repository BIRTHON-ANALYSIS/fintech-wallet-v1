ALTER TABLE financial_transactions
ADD COLUMN IF NOT EXISTS provider TEXT;

ALTER TABLE financial_transactions
ADD COLUMN IF NOT EXISTS provider_reference TEXT;

ALTER TABLE financial_transactions
ADD COLUMN IF NOT EXISTS failure_reason TEXT;

-- A provider reference must not be assigned to two transactions
-- for the same provider.
CREATE UNIQUE INDEX IF NOT EXISTS
    idx_financial_transactions_provider_reference
ON financial_transactions(provider, provider_reference)
WHERE provider_reference IS NOT NULL;

-- Records provider events so the same webhook/event cannot
-- settle a transaction twice.
CREATE TABLE IF NOT EXISTS financial_provider_events (
    id BIGSERIAL PRIMARY KEY,

    provider TEXT NOT NULL,

    event_id TEXT NOT NULL,

    transaction_id TEXT NOT NULL
        REFERENCES financial_transactions(id),

    event_type TEXT NOT NULL CHECK (
        event_type IN (
            'deposit_confirmed',
            'deposit_failed',
            'withdrawal_completed',
            'withdrawal_failed'
        )
    ),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE (provider, event_id)
);

CREATE INDEX IF NOT EXISTS
    idx_financial_provider_events_transaction
ON financial_provider_events(transaction_id);