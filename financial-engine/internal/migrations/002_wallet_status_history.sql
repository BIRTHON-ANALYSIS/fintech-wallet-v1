CREATE TABLE wallet_status_history (
    id BIGSERIAL PRIMARY KEY,

    wallet_id TEXT NOT NULL
        REFERENCES wallets(id),

    previous_status TEXT NOT NULL
        CHECK (previous_status IN ('active', 'frozen', 'closed')),

    new_status TEXT NOT NULL
        CHECK (new_status IN ('active', 'frozen', 'closed')),

    changed_by TEXT NOT NULL,

    reason TEXT NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_wallet_status_history_wallet
    ON wallet_status_history(wallet_id, created_at DESC);