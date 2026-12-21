package ports

import (
	"context"
	"time"

	"financial-engine/internal/domain"
)

type TransactionHistoryFilter struct {
	WalletID        string
	Type            domain.TransactionType
	Status          domain.TransactionStatus
	From            *time.Time
	To              *time.Time
	BeforeCreatedAt *time.Time
	BeforeID        string
	Limit           int
}

type TransactionRepository interface {
	ListWalletTransactions(
		ctx context.Context,
		filter TransactionHistoryFilter,
	) ([]domain.Transaction, error)

	FindWalletTransaction(
		ctx context.Context,
		walletID string,
		transactionID string,
	) (domain.Transaction, []domain.LedgerEntry, error)
}
