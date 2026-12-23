package repository

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"financial-engine/internal/domain"
	"financial-engine/internal/ports"

	"github.com/jackc/pgx/v5"
)

// DepositRepository is deliberately separate from the complete
// PaymentRepository interface until withdrawal persistence is implemented.
type DepositRepository interface {
	CreateDeposit(context.Context, ports.CreateDepositCommand) (domain.Transaction, error)
	ConfirmDeposit(context.Context, ports.ConfirmDepositCommand) (domain.Transaction, error)
	FailDeposit(context.Context, ports.FailDepositCommand) (domain.Transaction, error)
}

func (r *PostgresRepository) FindDepositByReference(
	ctx context.Context,
	walletID string,
	reference string,
) (domain.Transaction, error) {
	var zero domain.Transaction

	walletID = strings.TrimSpace(walletID)
	reference = strings.TrimSpace(reference)

	if walletID == "" || reference == "" {
		return zero, errors.New("wallet ID and deposit reference are required")
	}

	if r == nil || r.db == nil {
		return zero, errors.New("PostgreSQL repository is not initialized")
	}

	var transactionID string

	err := r.db.QueryRow(ctx, `
		SELECT id
		FROM financial_transactions
		WHERE reference = $1
		  AND destination_wallet_id = $2
		  AND type = 'deposit'
		  AND provider = 'paystack'
	`, reference, walletID).Scan(&transactionID)

	if errors.Is(err, pgx.ErrNoRows) {
		return zero, ports.ErrNotFound
	}
	if err != nil {
		return zero, fmt.Errorf("find wallet deposit: %w", err)
	}

	return r.loadTransaction(ctx, r.db, transactionID)
}

func (r *PostgresRepository) FindDepositByProviderReference(
	ctx context.Context,
	reference string,
) (domain.Transaction, error) {
	var zero domain.Transaction

	reference = strings.TrimSpace(reference)
	if reference == "" {
		return zero, errors.New("deposit reference is required")
	}

	if r == nil || r.db == nil {
		return zero, errors.New("PostgreSQL repository is not initialized")
	}

	var transactionID string

	err := r.db.QueryRow(ctx, `
		SELECT id
		FROM financial_transactions
		WHERE reference = $1
		  AND type = 'deposit'
		  AND provider = 'paystack'
	`, reference).Scan(&transactionID)

	if errors.Is(err, pgx.ErrNoRows) {
		return zero, ports.ErrNotFound
	}
	if err != nil {
		return zero, fmt.Errorf("find deposit by provider reference: %w", err)
	}

	return r.loadTransaction(ctx, r.db, transactionID)
}

func (r *PostgresRepository) CreateDeposit(
	ctx context.Context,
	cmd ports.CreateDepositCommand,
) (domain.Transaction, error) {
	var zero domain.Transaction

	if r == nil || r.db == nil {
		return zero, errors.New("PostgreSQL repository is not initialized")
	}
	if err := ctx.Err(); err != nil {
		return zero, err
	}

	cmd.TransactionID = strings.TrimSpace(cmd.TransactionID)
	cmd.Reference = strings.TrimSpace(cmd.Reference)
	cmd.WalletID = strings.TrimSpace(cmd.WalletID)
	cmd.Provider = strings.ToLower(strings.TrimSpace(cmd.Provider))

	if cmd.TransactionID == "" || cmd.Reference == "" ||
		cmd.WalletID == "" || cmd.Provider == "" {
		return zero, errors.New("deposit identifiers are required")
	}
	if err := cmd.Amount.Validate(); err != nil {
		return zero, err
	}
	if err := cmd.Idempotency.Validate(); err != nil {
		return zero, err
	}

	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{
		IsoLevel: pgx.Serializable,
	})
	if err != nil {
		return zero, fmt.Errorf("begin deposit creation: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `
		INSERT INTO idempotency_records
			(idempotency_key, request_hash, transaction_id, status,
			 created_at, expires_at)
		VALUES ($1, $2, $3, 'processing', NOW(), $4)
		ON CONFLICT (idempotency_key) DO NOTHING
	`,
		cmd.Idempotency.Key,
		cmd.Idempotency.RequestHash,
		cmd.TransactionID,
		cmd.Idempotency.ExpiresAt,
	)
	if err != nil {
		return zero, fmt.Errorf("reserve deposit idempotency key: %w", err)
	}

	if tag.RowsAffected() == 0 {
		var existingHash string
		var existingID *string
		var existingStatus string

		err = tx.QueryRow(ctx, `
			SELECT request_hash, transaction_id, status
			FROM idempotency_records
			WHERE idempotency_key = $1
			FOR UPDATE
		`, cmd.Idempotency.Key).Scan(
			&existingHash, &existingID, &existingStatus,
		)
		if err != nil {
			return zero, fmt.Errorf("read existing idempotency record: %w", err)
		}
		if existingHash != cmd.Idempotency.RequestHash {
			return zero, ports.ErrIdempotencyConflict
		}
		if existingStatus == domain.IdempotencyCompleted && existingID != nil {
			return r.loadTransaction(ctx, tx, *existingID)
		}
		return zero, domain.ErrDuplicateRequest
	}

	var walletCurrency string
	var walletStatus string

	err = tx.QueryRow(ctx, `
		SELECT currency, status
		FROM wallets
		WHERE id = $1
		FOR UPDATE
	`, cmd.WalletID).Scan(&walletCurrency, &walletStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return zero, ports.ErrNotFound
	}
	if err != nil {
		return zero, fmt.Errorf("load deposit wallet: %w", err)
	}
	if walletStatus != string(domain.WalletActive) {
		return zero, ports.ErrWalletNotActive
	}
	if !strings.EqualFold(walletCurrency, cmd.Amount.Currency) {
		return zero, ports.ErrCurrencyMismatch
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO financial_transactions
			(id, reference, idempotency_key, type, status, amount_minor,
			 currency, destination_wallet_id, description, provider,
			 created_at, updated_at)
		VALUES ($1, $2, $3, 'deposit', 'pending', $4, $5, $6, $7, $8,
		        NOW(), NOW())
	`,
		cmd.TransactionID,
		cmd.Reference,
		cmd.Idempotency.Key,
		cmd.Amount.AmountMinor,
		strings.ToUpper(cmd.Amount.Currency),
		cmd.WalletID,
		cmd.Description,
		cmd.Provider,
	)
	if err != nil {
		return zero, fmt.Errorf("insert pending deposit: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return zero, fmt.Errorf("commit deposit creation: %w", err)
	}

	return r.loadTransaction(ctx, r.db, cmd.TransactionID)
}

func (r *PostgresRepository) ConfirmDeposit(
	ctx context.Context,
	cmd ports.ConfirmDepositCommand,
) (domain.Transaction, error) {
	var zero domain.Transaction

	if r == nil || r.db == nil {
		return zero, errors.New("PostgreSQL repository is not initialized")
	}
	if err := ctx.Err(); err != nil {
		return zero, err
	}

	cmd.TransactionID = strings.TrimSpace(cmd.TransactionID)
	cmd.WalletID = strings.TrimSpace(cmd.WalletID)
	cmd.Provider = strings.ToLower(strings.TrimSpace(cmd.Provider))
	cmd.ProviderReference = strings.TrimSpace(cmd.ProviderReference)
	cmd.ProviderEventID = strings.TrimSpace(cmd.ProviderEventID)

	if cmd.TransactionID == "" || cmd.WalletID == "" ||
		cmd.Provider == "" || cmd.ProviderReference == "" ||
		cmd.ProviderEventID == "" {
		return zero, errors.New("deposit confirmation identifiers are required")
	}
	if err := cmd.Amount.Validate(); err != nil {
		return zero, err
	}

	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{
		IsoLevel: pgx.Serializable,
	})
	if err != nil {
		return zero, fmt.Errorf("begin deposit settlement: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var status string
	var amountMinor int64
	var currency string
	var destinationWalletID *string
	var provider string
	var existingProviderReference *string

	err = tx.QueryRow(ctx, `
		SELECT status, amount_minor, currency, destination_wallet_id,
		       provider, provider_reference
		FROM financial_transactions
		WHERE id = $1
		FOR UPDATE
	`, cmd.TransactionID).Scan(
		&status,
		&amountMinor,
		&currency,
		&destinationWalletID,
		&provider,
		&existingProviderReference,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return zero, ports.ErrNotFound
	}
	if err != nil {
		return zero, fmt.Errorf("lock deposit transaction: %w", err)
	}

	if destinationWalletID == nil || *destinationWalletID != cmd.WalletID {
		return zero, ports.ErrNotFound
	}
	if provider != cmd.Provider {
		return zero, ports.ErrProviderReferenceConflict
	}
	if amountMinor != cmd.Amount.AmountMinor ||
		!strings.EqualFold(currency, cmd.Amount.Currency) {
		return zero, ports.ErrAmountMismatch
	}

	// A repeated confirmation after successful settlement is harmless,
	// but it must refer to the same provider reference.
	if status == string(domain.StatusSucceeded) {
		if existingProviderReference == nil ||
			*existingProviderReference != cmd.ProviderReference {
			return zero, ports.ErrProviderReferenceConflict
		}
		return r.loadTransaction(ctx, tx, cmd.TransactionID)
	}
	if status != string(domain.StatusPending) &&
		status != string(domain.StatusProcessing) {
		return zero, ports.ErrInvalidOperationState
	}

	// Reserve the provider event. The unique constraint prevents
	// one event from settling more than one transaction.
	tag, err := tx.Exec(ctx, `
		INSERT INTO financial_provider_events
			(provider, event_id, transaction_id, event_type)
		VALUES ($1, $2, $3, 'deposit_confirmed')
		ON CONFLICT (provider, event_id) DO NOTHING
	`,
		cmd.Provider, cmd.ProviderEventID, cmd.TransactionID,
	)
	if err != nil {
		return zero, fmt.Errorf("record provider event: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return zero, ports.ErrProviderEventConflict
	}

	// Lock and validate the destination wallet.
	var walletStatus string
	var walletCurrency string
	var walletBalance int64

	err = tx.QueryRow(ctx, `
		SELECT status, currency, balance_minor
		FROM wallets
		WHERE id = $1
		FOR UPDATE
	`, cmd.WalletID).Scan(
		&walletStatus, &walletCurrency, &walletBalance,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return zero, ports.ErrNotFound
	}
	if err != nil {
		return zero, fmt.Errorf("lock deposit wallet: %w", err)
	}
	if walletStatus != string(domain.WalletActive) {
		return zero, ports.ErrWalletNotActive
	}
	if !strings.EqualFold(walletCurrency, cmd.Amount.Currency) {
		return zero, ports.ErrCurrencyMismatch
	}
	if walletBalance > math.MaxInt64-cmd.Amount.AmountMinor {
		return zero, errors.New("wallet balance overflow")
	}

	// Prevent the same provider reference from being attached
	// to a different deposit.
	_, err = tx.Exec(ctx, `
		UPDATE financial_transactions
		SET provider_reference = $1
		WHERE id = $2
	`,
		cmd.ProviderReference, cmd.TransactionID,
	)
	if err != nil {
		return zero, fmt.Errorf("save provider reference: %w", err)
	}

	// Balanced ledger: debit provider clearing, credit wallet liability.
	entries := []domain.LedgerEntry{
		{
			ID:            "led_" + cmd.TransactionID + "_provider",
			TransactionID: cmd.TransactionID,
			AccountID:     "provider:" + cmd.Provider + ":" + strings.ToUpper(currency),
			Side:          domain.Debit,
			AmountMinor:   amountMinor,
			Currency:      currency,
		},
		{
			ID:            "led_" + cmd.TransactionID + "_wallet",
			TransactionID: cmd.TransactionID,
			AccountID:     cmd.WalletID,
			Side:          domain.Credit,
			AmountMinor:   amountMinor,
			Currency:      currency,
		},
	}

	if err := domain.ValidateBalancedEntries(entries); err != nil {
		return zero, fmt.Errorf("validate deposit ledger: %w", err)
	}

	for _, entry := range entries {
		_, err = tx.Exec(ctx, `
			INSERT INTO ledger_entries
				(id, transaction_id, account_id, side, amount_minor,
				 currency, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, NOW())
		`,
			entry.ID,
			entry.TransactionID,
			entry.AccountID,
			string(entry.Side),
			entry.AmountMinor,
			entry.Currency,
		)
		if err != nil {
			return zero, fmt.Errorf("insert deposit ledger entry: %w", err)
		}
	}

	_, err = tx.Exec(ctx, `
		UPDATE wallets
		SET balance_minor = balance_minor + $1, updated_at = NOW()
		WHERE id = $2
	`, amountMinor, cmd.WalletID)
	if err != nil {
		return zero, fmt.Errorf("credit deposit wallet: %w", err)
	}

	_, err = tx.Exec(ctx, `
		UPDATE financial_transactions
		SET status = 'succeeded', updated_at = NOW()
		WHERE id = $1
	`, cmd.TransactionID)
	if err != nil {
		return zero, fmt.Errorf("complete deposit transaction: %w", err)
	}

	_, err = tx.Exec(ctx, `
		UPDATE idempotency_records
		SET status = 'completed'
		WHERE transaction_id = $1
	`, cmd.TransactionID)
	if err != nil {
		return zero, fmt.Errorf("complete deposit idempotency record: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return zero, fmt.Errorf("commit deposit settlement: %w", err)
	}

	return r.loadTransaction(ctx, r.db, cmd.TransactionID)
}

func (r *PostgresRepository) FailDeposit(
	ctx context.Context,
	cmd ports.FailDepositCommand,
) (domain.Transaction, error) {
	var zero domain.Transaction

	if r == nil || r.db == nil {
		return zero, errors.New("PostgreSQL repository is not initialized")
	}
	if err := ctx.Err(); err != nil {
		return zero, err
	}

	cmd.TransactionID = strings.TrimSpace(cmd.TransactionID)
	cmd.WalletID = strings.TrimSpace(cmd.WalletID)
	cmd.Provider = strings.ToLower(strings.TrimSpace(cmd.Provider))
	cmd.ProviderEventID = strings.TrimSpace(cmd.ProviderEventID)
	cmd.Reason = strings.TrimSpace(cmd.Reason)

	if cmd.TransactionID == "" || cmd.WalletID == "" ||
		cmd.Provider == "" || cmd.ProviderEventID == "" ||
		cmd.Reason == "" {
		return zero, errors.New("deposit failure details are required")
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return zero, fmt.Errorf("begin deposit failure: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var status string
	var walletID *string
	var provider string

	err = tx.QueryRow(ctx, `
		SELECT status, destination_wallet_id, provider
		FROM financial_transactions
		WHERE id = $1
		FOR UPDATE
	`, cmd.TransactionID).Scan(&status, &walletID, &provider)
	if errors.Is(err, pgx.ErrNoRows) {
		return zero, ports.ErrNotFound
	}
	if err != nil {
		return zero, fmt.Errorf("lock failed deposit: %w", err)
	}
	if walletID == nil || *walletID != cmd.WalletID {
		return zero, ports.ErrNotFound
	}
	if provider != cmd.Provider {
		return zero, ports.ErrProviderReferenceConflict
	}
	if status == string(domain.StatusFailed) {
		return r.loadTransaction(ctx, tx, cmd.TransactionID)
	}
	if status != string(domain.StatusPending) &&
		status != string(domain.StatusProcessing) {
		return zero, ports.ErrInvalidOperationState
	}

	tag, err := tx.Exec(ctx, `
		INSERT INTO financial_provider_events
			(provider, event_id, transaction_id, event_type)
		VALUES ($1, $2, $3, 'deposit_failed')
		ON CONFLICT (provider, event_id) DO NOTHING
	`,
		cmd.Provider, cmd.ProviderEventID, cmd.TransactionID,
	)
	if err != nil {
		return zero, fmt.Errorf("record failed provider event: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return zero, ports.ErrProviderEventConflict
	}

	_, err = tx.Exec(ctx, `
		UPDATE financial_transactions
		SET status = 'failed', failure_reason = $1, updated_at = NOW()
		WHERE id = $2
	`, cmd.Reason, cmd.TransactionID)
	if err != nil {
		return zero, fmt.Errorf("mark deposit failed: %w", err)
	}

	_, err = tx.Exec(ctx, `
		UPDATE idempotency_records
		SET status = 'failed'
		WHERE transaction_id = $1
	`, cmd.TransactionID)
	if err != nil {
		return zero, fmt.Errorf("mark deposit idempotency failed: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return zero, fmt.Errorf("commit deposit failure: %w", err)
	}

	return r.loadTransaction(ctx, r.db, cmd.TransactionID)
}
