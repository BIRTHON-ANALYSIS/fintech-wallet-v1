CREATE INDEX IF NOT EXISTS idx_transactions_source_history
    ON financial_transactions (
        source_wallet_id,
        created_at DESC,
        id DESC
    );

CREATE INDEX IF NOT EXISTS idx_transactions_destination_history
    ON financial_transactions (
        destination_wallet_id,
        created_at DESC,
        id DESC
    );

CREATE INDEX IF NOT EXISTS idx_ledger_wallet_transaction
    ON ledger_entries (
        account_id,
        transaction_id,
        created_at DESC
    );