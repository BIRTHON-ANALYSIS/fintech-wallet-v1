package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"financial-engine/internal/domain"
	"financial-engine/internal/ports"

	"github.com/jackc/pgx/v5"
)

func (r *PostgresRepository) FindDepositByReference(
	ctx context.Context,
	walletID string,
	reference string,
) (domain.Transaction, error) {
	var transactionID string

	walletID = strings.TrimSpace(walletID)
	reference = strings.TrimSpace(reference)

	if walletID == "" || reference == "" {
		return domain.Transaction{}, errors.New(
			"wallet ID and deposit reference are required",
		)
	}

	err := r.db.QueryRow(ctx, `
		SELECT id
		FROM financial_transactions
		WHERE reference = $1
		  AND destination_wallet_id = $2
		  AND type = 'deposit'
		  AND provider = 'paystack'
	`, reference, walletID).Scan(&transactionID)

	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Transaction{}, ports.ErrNotFound
	}

	if err != nil {
		return domain.Transaction{}, fmt.Errorf(
			"find deposit by wallet and reference: %w",
			err,
		)
	}

	return r.loadTransaction(ctx, r.db, transactionID)
}

func (r *PostgresRepository) FindDepositByProviderReference(
	ctx context.Context,
	reference string,
) (domain.Transaction, error) {
	var transactionID string

	reference = strings.TrimSpace(reference)

	if reference == "" {
		return domain.Transaction{}, errors.New(
			"deposit reference is required",
		)
	}

	err := r.db.QueryRow(ctx, `
		SELECT id
		FROM financial_transactions
		WHERE reference = $1
		  AND type = 'deposit'
		  AND provider = 'paystack'
	`, reference).Scan(&transactionID)

	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Transaction{}, ports.ErrNotFound
	}

	if err != nil {
		return domain.Transaction{}, fmt.Errorf(
			"find deposit by provider reference: %w",
			err,
		)
	}

	return r.loadTransaction(ctx, r.db, transactionID)
}
