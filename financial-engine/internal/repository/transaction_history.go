package repository

import (
	"context"
	"errors"
	"fmt"

	"financial-engine/internal/domain"
	"financial-engine/internal/ports"

	"github.com/jackc/pgx/v5"
)

type transactionRowScanner interface {
	Scan(dest ...any) error
}

func scanHistoryTransaction(
	row transactionRowScanner,
) (domain.Transaction, error) {
	var transaction domain.Transaction

	var transactionType string
	var status string
	var amountMinor int64
	var currency string

	err := row.Scan(
		&transaction.ID,
		&transaction.Reference,
		&transaction.IdempotencyKey,
		&transactionType,
		&status,
		&amountMinor,
		&currency,
		&transaction.SourceWalletID,
		&transaction.DestWalletID,
		&transaction.Description,
		&transaction.CreatedAt,
		&transaction.UpdatedAt,
	)

	if err != nil {
		return domain.Transaction{}, err
	}

	transaction.Type = domain.TransactionType(transactionType)
	transaction.Status = domain.TransactionStatus(status)

	transaction.Amount = domain.Money{
		AmountMinor: amountMinor,
		Currency:    currency,
	}

	return transaction, nil
}

func (r *PostgresRepository) ListWalletTransactions(
	ctx context.Context,
	filter ports.TransactionHistoryFilter,
) ([]domain.Transaction, error) {
	if r == nil || r.db == nil {
		return nil, errors.New(
			"PostgreSQL repository is not initialized",
		)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	// Distinguish an existing wallet with no transactions
	// from a wallet that does not exist.
	var walletExists bool

	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM wallets
			WHERE id = $1
		)
	`, filter.WalletID).Scan(&walletExists)

	if err != nil {
		return nil, fmt.Errorf(
			"check wallet existence: %w",
			err,
		)
	}

	if !walletExists {
		return nil, ports.ErrNotFound
	}

	rows, err := r.db.Query(ctx, `
		SELECT
			id,
			reference,
			idempotency_key,
			type,
			status,
			amount_minor,
			currency,
			COALESCE(source_wallet_id, ''),
			COALESCE(destination_wallet_id, ''),
			description,
			created_at,
			updated_at
		FROM financial_transactions
		WHERE
			(
				source_wallet_id = $1
				OR destination_wallet_id = $1
			)
			AND ($2 = '' OR type = $2)
			AND ($3 = '' OR status = $3)
			AND (
				$4::timestamptz IS NULL
				OR created_at >= $4
			)
			AND (
				$5::timestamptz IS NULL
				OR created_at <= $5
			)
			AND (
				$6::timestamptz IS NULL
				OR (created_at, id) < ($6, $7)
			)
		ORDER BY created_at DESC, id DESC
		LIMIT $8
	`,
		filter.WalletID,
		string(filter.Type),
		string(filter.Status),
		filter.From,
		filter.To,
		filter.BeforeCreatedAt,
		filter.BeforeID,
		filter.Limit,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"query wallet transaction history: %w",
			err,
		)
	}
	defer rows.Close()

	transactions := make([]domain.Transaction, 0)

	for rows.Next() {
		transaction, err := scanHistoryTransaction(rows)
		if err != nil {
			return nil, fmt.Errorf(
				"scan transaction history: %w",
				err,
			)
		}

		transactions = append(transactions, transaction)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"iterate transaction history: %w",
			err,
		)
	}

	return transactions, nil
}

func (r *PostgresRepository) FindWalletTransaction(
	ctx context.Context,
	walletID string,
	transactionID string,
) (domain.Transaction, []domain.LedgerEntry, error) {
	if r == nil || r.db == nil {
		return domain.Transaction{}, nil, errors.New(
			"PostgreSQL repository is not initialized",
		)
	}

	if err := ctx.Err(); err != nil {
		return domain.Transaction{}, nil, err
	}

	// A transaction must belong to the requested wallet.
	// This prevents retrieving an unrelated customer's transaction.
	transaction, err := scanHistoryTransaction(
		r.db.QueryRow(ctx, `
			SELECT
				id,
				reference,
				idempotency_key,
				type,
				status,
				amount_minor,
				currency,
				COALESCE(source_wallet_id, ''),
				COALESCE(destination_wallet_id, ''),
				description,
				created_at,
				updated_at
			FROM financial_transactions
			WHERE
				id = $1
				AND (
					source_wallet_id = $2
					OR destination_wallet_id = $2
				)
		`, transactionID, walletID),
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Transaction{}, nil, ports.ErrNotFound
	}

	if err != nil {
		return domain.Transaction{}, nil, fmt.Errorf(
			"find wallet transaction: %w",
			err,
		)
	}

	// Return only the ledger entries belonging to this wallet.
	// Do not expose another customer's ledger account identifier.
	rows, err := r.db.Query(ctx, `
		SELECT
			id,
			transaction_id,
			account_id,
			side,
			amount_minor,
			currency,
			created_at
		FROM ledger_entries
		WHERE
			transaction_id = $1
			AND account_id = $2
		ORDER BY created_at ASC, id ASC
	`, transactionID, walletID)

	if err != nil {
		return domain.Transaction{}, nil, fmt.Errorf(
			"query wallet ledger entries: %w",
			err,
		)
	}
	defer rows.Close()

	entries := make([]domain.LedgerEntry, 0)

	for rows.Next() {
		var entry domain.LedgerEntry
		var side string

		err := rows.Scan(
			&entry.ID,
			&entry.TransactionID,
			&entry.AccountID,
			&side,
			&entry.AmountMinor,
			&entry.Currency,
			&entry.CreatedAt,
		)

		if err != nil {
			return domain.Transaction{}, nil, fmt.Errorf(
				"scan wallet ledger entry: %w",
				err,
			)
		}

		entry.Side = domain.EntrySide(side)
		entries = append(entries, entry)
	}

	if err := rows.Err(); err != nil {
		return domain.Transaction{}, nil, fmt.Errorf(
			"iterate wallet ledger entries: %w",
			err,
		)
	}

	return transaction, entries, nil
}
