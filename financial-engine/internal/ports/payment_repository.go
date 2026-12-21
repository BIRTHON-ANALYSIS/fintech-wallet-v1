package ports

import (
	"context"

	"financial-engine/internal/domain"
)

type CreateDepositCommand struct {
	TransactionID string
	Reference     string
	WalletID      string
	Provider      string
	Description   string
	Amount        domain.Money
	Idempotency   domain.IdempotencyRecord
}

type ConfirmDepositCommand struct {
	TransactionID     string
	WalletID          string
	Provider          string
	ProviderReference string
	ProviderEventID   string
	Amount            domain.Money
}

type FailDepositCommand struct {
	TransactionID   string
	WalletID        string
	Provider        string
	ProviderEventID string
	Reason          string
}

type CreateWithdrawalCommand struct {
	TransactionID string
	Reference     string
	WalletID      string
	Provider      string
	Description   string
	Amount        domain.Money
	Idempotency   domain.IdempotencyRecord
}

type CompleteWithdrawalCommand struct {
	TransactionID     string
	WalletID          string
	Provider          string
	ProviderReference string
	ProviderEventID   string
}

type FailWithdrawalCommand struct {
	TransactionID   string
	WalletID        string
	Provider        string
	ProviderEventID string
	Reason          string
}

type PaymentRepository interface {
	CreateDeposit(
		ctx context.Context,
		command CreateDepositCommand,
	) (domain.Transaction, error)

	ConfirmDeposit(
		ctx context.Context,
		command ConfirmDepositCommand,
	) (domain.Transaction, error)

	FailDeposit(
		ctx context.Context,
		command FailDepositCommand,
	) (domain.Transaction, error)

	CreateWithdrawal(
		ctx context.Context,
		command CreateWithdrawalCommand,
	) (domain.Transaction, error)

	CompleteWithdrawal(
		ctx context.Context,
		command CompleteWithdrawalCommand,
	) (domain.Transaction, error)

	FailWithdrawal(
		ctx context.Context,
		command FailWithdrawalCommand,
	) (domain.Transaction, error)
}
