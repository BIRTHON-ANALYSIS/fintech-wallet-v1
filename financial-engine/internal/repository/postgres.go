package repository

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"financial-engine/internal/domain"
	"financial-engine/internal/ports"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	db *pgxpool.Pool
}

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) TransferTx(
	ctx context.Context,
	cmd ports.TransferCommand,
) (result domain.Transaction, retErr error) {

	defer func() {
		var pgErr *pgconn.PgError

		if errors.As(retErr, &pgErr) {
			switch pgErr.Code {
			case "40001", "40P01":
				retErr = fmt.Errorf(
					"%w: %s",
					ports.ErrConcurrentTransaction,
					pgErr.Code,
				)
			}
		}
	}()
	var zero domain.Transaction

	if r == nil || r.db == nil {
		return zero, errors.New("PostgreSQL repository is not initialized")
	}
	if err := ctx.Err(); err != nil {
		return zero, err
	}
	if strings.TrimSpace(cmd.TransactionID) == "" ||
		strings.TrimSpace(cmd.Reference) == "" ||
		strings.TrimSpace(cmd.SourceWalletID) == "" ||
		strings.TrimSpace(cmd.DestWalletID) == "" {
		return zero, errors.New("transfer identifiers are required")
	}
	if cmd.SourceWalletID == cmd.DestWalletID {
		return zero, errors.New("source and destination wallets must differ")
	}
	if err := cmd.Amount.Validate(); err != nil {
		return zero, fmt.Errorf("invalid transfer amount: %w", err)
	}
	if err := cmd.Idempotency.Validate(); err != nil {
		return zero, fmt.Errorf("invalid idempotency record: %w", err)
	}
	if len(cmd.Entries) != 2 {
		return zero, errors.New("a transfer must contain exactly two ledger entries")
	}
	if err := domain.ValidateBalancedEntries(cmd.Entries); err != nil {
		return zero, fmt.Errorf("invalid ledger entries: %w", err)
	}

	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{
		IsoLevel: pgx.Serializable,
	})
	if err != nil {
		return zero, fmt.Errorf("begin transfer transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	// Reserve the idempotency key. Concurrent requests using the same key
	// cannot both execute the transfer.

	tag, err := tx.Exec(ctx, `
		INSERT INTO idempotency_records
			(idempotency_key, request_hash, transaction_id, status, created_at, expires_at)
		VALUES ($1, $2, $3, 'processing', NOW(), $4)
		ON CONFLICT (idempotency_key)
		DO UPDATE SET
			request_hash = EXCLUDED.request_hash,
			transaction_id = EXCLUDED.transaction_id,
			status = 'processing',
			created_at = NOW(),
			expires_at = EXCLUDED.expires_at
		WHERE idempotency_records.expires_at IS NOT NULL
		  AND idempotency_records.expires_at <= NOW()
	`,
		cmd.Idempotency.Key,
		cmd.Idempotency.RequestHash,
		cmd.TransactionID,
		cmd.Idempotency.ExpiresAt,
	)

	if err != nil {
		return zero, fmt.Errorf("reserve idempotency key: %w", err)
	}

	if tag.RowsAffected() == 0 {
		var existingHash string
		var existingTransactionID *string
		var existingStatus string

		err = tx.QueryRow(ctx, `
			SELECT request_hash, transaction_id, status
			FROM idempotency_records
			WHERE idempotency_key = $1
			FOR UPDATE
		`, cmd.Idempotency.Key).Scan(
			&existingHash,
			&existingTransactionID,
			&existingStatus,
		)
		if err != nil {
			return zero, fmt.Errorf("read existing idempotency record: %w", err)
		}

		if existingHash != cmd.Idempotency.RequestHash {
			return zero, ports.ErrIdempotencyConflict
		}

		if existingStatus == "completed" &&
			existingTransactionID != nil {
			return r.loadTransaction(ctx, tx, *existingTransactionID)
		}

		return zero, domain.ErrDuplicateRequest
	}

	// Lock wallets in deterministic order to reduce deadlock risk.
	firstID, secondID := cmd.SourceWalletID, cmd.DestWalletID
	if firstID > secondID {
		firstID, secondID = secondID, firstID
	}

	rows, err := tx.Query(ctx, `
		SELECT id, user_id, currency, balance_minor, status,
		       created_at, updated_at
		FROM wallets
		WHERE id = ANY($1::text[])
		ORDER BY id
		FOR UPDATE
	`, []string{firstID, secondID})
	if err != nil {
		return zero, fmt.Errorf("lock transfer wallets: %w", err)
	}

	type walletRow struct {
		id        string
		userID    string
		currency  string
		balance   int64
		status    string
		createdAt time.Time
		updatedAt time.Time
	}

	locked := make(map[string]walletRow, 2)

	for rows.Next() {
		var w walletRow
		if err := rows.Scan(
			&w.id,
			&w.userID,
			&w.currency,
			&w.balance,
			&w.status,
			&w.createdAt,
			&w.updatedAt,
		); err != nil {
			rows.Close()
			return zero, fmt.Errorf("scan locked wallet: %w", err)
		}
		locked[w.id] = w
	}

	err = rows.Err()
	rows.Close()
	if err != nil {
		return zero, fmt.Errorf("read locked wallets: %w", err)
	}

	source, sourceOK := locked[cmd.SourceWalletID]
	destination, destinationOK := locked[cmd.DestWalletID]

	if !sourceOK || !destinationOK {
		return zero, ports.ErrNotFound
	}
	if source.status != "active" || destination.status != "active" {
		return zero, ports.ErrWalletNotActive
	}
	if source.currency != cmd.Amount.Currency ||
		destination.currency != cmd.Amount.Currency {
		return zero, ports.ErrCurrencyMismatch
	}
	if source.balance < cmd.Amount.AmountMinor {
		return zero, ports.ErrInsufficientFunds
	}
	if destination.balance > math.MaxInt64-cmd.Amount.AmountMinor {
		return zero, errors.New("destination wallet balance overflow")
	}

	// Persist the transaction before the ledger entries. All changes remain
	// uncommitted until the final COMMIT.
	_, err = tx.Exec(ctx, `
		INSERT INTO financial_transactions
			(id, reference, idempotency_key, type, status, amount_minor,
			 currency, source_wallet_id, destination_wallet_id, description,
			 created_at, updated_at)
		VALUES ($1, $2, $3, 'transfer', 'processing', $4, $5, $6, $7, $8, NOW(), NOW())
	`,
		cmd.TransactionID,
		cmd.Reference,
		cmd.Idempotency.Key,
		cmd.Amount.AmountMinor,
		cmd.Amount.Currency,
		cmd.SourceWalletID,
		cmd.DestWalletID,
		cmd.Description,
	)
	if err != nil {
		return zero, fmt.Errorf("create financial transaction: %w", err)
	}

	_, err = tx.Exec(ctx, `
		UPDATE wallets
		SET balance_minor = balance_minor - $1, updated_at = NOW()
		WHERE id = $2
	`, cmd.Amount.AmountMinor, cmd.SourceWalletID)
	if err != nil {
		return zero, fmt.Errorf("debit source wallet: %w", err)
	}

	_, err = tx.Exec(ctx, `
		UPDATE wallets
		SET balance_minor = balance_minor + $1, updated_at = NOW()
		WHERE id = $2
	`, cmd.Amount.AmountMinor, cmd.DestWalletID)
	if err != nil {
		return zero, fmt.Errorf("credit destination wallet: %w", err)
	}

	// Validate the exact ledger direction before inserting anything.
	seenDebit := false
	seenCredit := false

	for _, entry := range cmd.Entries {
		if entry.TransactionID != cmd.TransactionID ||
			entry.AmountMinor != cmd.Amount.AmountMinor ||
			entry.Currency != cmd.Amount.Currency {
			return zero, errors.New("ledger entry does not match transfer")
		}

		switch {
		case entry.Side == domain.Debit &&
			entry.AccountID == cmd.SourceWalletID:
			if seenDebit {
				return zero, errors.New("duplicate source debit entry")
			}
			seenDebit = true

		case entry.Side == domain.Credit &&
			entry.AccountID == cmd.DestWalletID:
			if seenCredit {
				return zero, errors.New("duplicate destination credit entry")
			}
			seenCredit = true

		default:
			return zero, errors.New("invalid transfer ledger entry mapping")
		}
	}

	if !seenDebit || !seenCredit {
		return zero, errors.New(
			"transfer requires one source debit and one destination credit",
		)
	}

	// Insert the validated ledger entries.
	for _, entry := range cmd.Entries {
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
			return zero, fmt.Errorf("insert ledger entry: %w", err)
		}
	}

	for _, entry := range cmd.Entries {
		if entry.TransactionID != cmd.TransactionID ||
			entry.AmountMinor != cmd.Amount.AmountMinor ||
			entry.Currency != cmd.Amount.Currency {
			return zero, errors.New("ledger entry does not match transfer")
		}

		if entry.AccountID != cmd.SourceWalletID &&
			entry.AccountID != cmd.DestWalletID {
			return zero, errors.New("ledger entry references an unrelated wallet")
		}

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
			return zero, fmt.Errorf("insert ledger entry: %w", err)
		}
	}

	_, err = tx.Exec(ctx, `
		UPDATE financial_transactions
		SET status = 'succeeded', updated_at = NOW()
		WHERE id = $1
	`, cmd.TransactionID)
	if err != nil {
		return zero, fmt.Errorf("complete financial transaction: %w", err)
	}

	_, err = tx.Exec(ctx, `
		UPDATE idempotency_records
		SET status = 'completed', transaction_id = $2
		WHERE idempotency_key = $1
	`, cmd.Idempotency.Key, cmd.TransactionID)
	if err != nil {
		return zero, fmt.Errorf("complete idempotency record: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return zero, fmt.Errorf("commit transfer: %w", err)
	}

	// Return the persisted transaction using the same domain mapping as
	// idempotent retries.
	return r.loadTransaction(ctx, r.db, cmd.TransactionID)
}

type transactionQuerier interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func (r *PostgresRepository) loadTransaction(
	ctx context.Context,
	q transactionQuerier,
	id string,
) (domain.Transaction, error) {
	var result domain.Transaction
	var txType string
	var status string
	var amountMinor int64
	var currency string

	err := q.QueryRow(ctx, `
		SELECT id, reference, idempotency_key, type, status, amount_minor,
		       currency, source_wallet_id, destination_wallet_id, description,
		       created_at, updated_at
		FROM financial_transactions
		WHERE id = $1
	`, id).Scan(
		&result.ID,
		&result.Reference,
		&result.IdempotencyKey,
		&txType,
		&status,
		&amountMinor,
		&currency,
		&result.SourceWalletID,
		&result.DestWalletID,
		&result.Description,
		&result.CreatedAt,
		&result.UpdatedAt,
	)
	if err != nil {
		return result, fmt.Errorf("load financial transaction: %w", err)
	}

	// Convert database strings into the domain's named string types.
	// If your domain uses different type names, these two assignments
	// are the only mapping lines that need adjustment.
	result.Type = domain.TransactionType(txType)
	result.Status = domain.TransactionStatus(status)
	result.Amount = domain.Money{
		AmountMinor: amountMinor,
		Currency:    currency,
	}

	return result, nil

}

func (r *PostgresRepository) CreateWallet(
	ctx context.Context,
	wallet domain.Wallet,
) (domain.Wallet, error) {
	if r == nil || r.db == nil {
		return domain.Wallet{}, errors.New(
			"PostgreSQL repository is not initialized",
		)
	}

	if err := wallet.Validate(); err != nil {
		return domain.Wallet{}, err
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return domain.Wallet{}, fmt.Errorf(
			"begin wallet creation: %w", err,
		)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	// Serialize creation for this user and currency.
	lockKey := wallet.UserID + ":" + wallet.Currency

	_, err = tx.Exec(ctx,
		`SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`,
		lockKey,
	)
	if err != nil {
		return domain.Wallet{}, fmt.Errorf(
			"lock wallet creation: %w", err,
		)
	}

	existing, err := scanWallet(tx.QueryRow(ctx, `
		SELECT id, user_id, currency, balance_minor, status,
		       created_at, updated_at
		FROM wallets
		WHERE user_id = $1 AND currency = $2
	`, wallet.UserID, wallet.Currency))

	if err == nil {
		if err := tx.Commit(ctx); err != nil {
			return domain.Wallet{}, err
		}
		return existing, nil
	}

	if !errors.Is(err, pgx.ErrNoRows) {
		return domain.Wallet{}, fmt.Errorf(
			"check existing wallet: %w", err,
		)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO wallets (
			id, user_id, currency, balance_minor, status,
			created_at, updated_at
		)
		VALUES ($1, $2, $3, 0, 'active', $4, $4)
	`,
		wallet.ID,
		wallet.UserID,
		wallet.Currency,
		wallet.CreatedAt,
	)
	if err != nil {
		return domain.Wallet{}, fmt.Errorf(
			"insert wallet: %w", err,
		)
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Wallet{}, fmt.Errorf(
			"commit wallet creation: %w", err,
		)
	}

	return wallet, nil
}

func (r *PostgresRepository) FindWalletByID(
	ctx context.Context,
	walletID string,
) (domain.Wallet, error) {
	if r == nil || r.db == nil {
		return domain.Wallet{}, errors.New(
			"PostgreSQL repository is not initialized",
		)
	}

	wallet, err := scanWallet(r.db.QueryRow(ctx, `
		SELECT id, user_id, currency, balance_minor, status,
		       created_at, updated_at
		FROM wallets
		WHERE id = $1
	`, walletID))

	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Wallet{}, ports.ErrNotFound
	}
	if err != nil {
		return domain.Wallet{}, fmt.Errorf(
			"find wallet: %w", err,
		)
	}

	return wallet, nil
}

func (r *PostgresRepository) FindWalletByUserAndCurrency(
	ctx context.Context,
	userID string,
	currency string,
) (domain.Wallet, error) {
	if r == nil || r.db == nil {
		return domain.Wallet{}, errors.New(
			"PostgreSQL repository is not initialized",
		)
	}

	wallet, err := scanWallet(r.db.QueryRow(ctx, `
		SELECT id, user_id, currency, balance_minor, status,
		       created_at, updated_at
		FROM wallets
		WHERE user_id = $1 AND currency = $2
	`, userID, currency))

	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Wallet{}, ports.ErrNotFound
	}
	if err != nil {
		return domain.Wallet{}, fmt.Errorf(
			"find wallet by owner and currency: %w", err,
		)
	}

	return wallet, nil
}

type walletScanner interface {
	Scan(dest ...any) error
}

func scanWallet(row walletScanner) (domain.Wallet, error) {
	var wallet domain.Wallet
	var balanceMinor int64
	var status string

	err := row.Scan(
		&wallet.ID,
		&wallet.UserID,
		&wallet.Currency,
		&balanceMinor,
		&status,
		&wallet.CreatedAt,
		&wallet.UpdatedAt,
	)
	if err != nil {
		return domain.Wallet{}, err
	}

	wallet.Balance = domain.Money{
		AmountMinor: balanceMinor,
		Currency:    wallet.Currency,
	}
	wallet.Status = domain.WalletStatus(status)

	return wallet, nil
}

func (r *PostgresRepository) ChangeWalletStatus(
	ctx context.Context,
	change ports.WalletStatusChange,
) (domain.Wallet, error) {
	var zero domain.Wallet

	if r == nil || r.db == nil {
		return zero, errors.New(
			"PostgreSQL repository is not initialized",
		)
	}

	if err := ctx.Err(); err != nil {
		return zero, err
	}

	change.WalletID = strings.TrimSpace(change.WalletID)
	change.ChangedBy = strings.TrimSpace(change.ChangedBy)
	change.Reason = strings.TrimSpace(change.Reason)

	if change.WalletID == "" ||
		change.ChangedBy == "" ||
		change.Reason == "" {
		return zero, errors.New(
			"wallet ID, actor and reason are required",
		)
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return zero, fmt.Errorf(
			"begin wallet status change: %w", err,
		)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	// Lock the wallet so a concurrent transfer cannot change
	// its balance while we are deciding whether it can be closed.
	wallet, err := scanWallet(tx.QueryRow(ctx, `
		SELECT id, user_id, currency, balance_minor, status,
		       created_at, updated_at
		FROM wallets
		WHERE id = $1
		FOR UPDATE
	`, change.WalletID))

	if errors.Is(err, pgx.ErrNoRows) {
		return zero, ports.ErrNotFound
	}

	if err != nil {
		return zero, fmt.Errorf(
			"load wallet for status change: %w", err,
		)
	}

	if err := wallet.CanTransitionTo(change.NewStatus); err != nil {
		return zero, err
	}

	// A wallet cannot be closed while it holds money.
	if change.NewStatus == domain.WalletClosed &&
		wallet.Balance.AmountMinor != 0 {
		return zero, ports.ErrWalletHasBalance
	}

	now := time.Now().UTC()

	_, err = tx.Exec(ctx, `
		UPDATE wallets
		SET status = $1, updated_at = $2
		WHERE id = $3
	`,
		string(change.NewStatus),
		now,
		wallet.ID,
	)
	if err != nil {
		return zero, fmt.Errorf(
			"update wallet status: %w", err,
		)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO wallet_status_history (
			wallet_id,
			previous_status,
			new_status,
			changed_by,
			reason,
			created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6)
	`,
		wallet.ID,
		string(wallet.Status),
		string(change.NewStatus),
		change.ChangedBy,
		change.Reason,
		now,
	)
	if err != nil {
		return zero, fmt.Errorf(
			"record wallet status history: %w", err,
		)
	}

	if err := tx.Commit(ctx); err != nil {
		return zero, fmt.Errorf(
			"commit wallet status change: %w", err,
		)
	}

	wallet.Status = change.NewStatus
	wallet.UpdatedAt = now

	return wallet, nil
}
