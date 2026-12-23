package ports

import (
	"context"

	"financial-engine/internal/domain"
)

type DepositRepository interface {
	CreateDeposit(
		ctx context.Context,
		command CreateDepositCommand,
	) (domain.Transaction, error)

	FindDepositByReference(
		ctx context.Context,
		walletID string,
		reference string,
	) (domain.Transaction, error)

	FindDepositByProviderReference(
		ctx context.Context,
		reference string,
	) (domain.Transaction, error)

	ConfirmDeposit(
		ctx context.Context,
		command ConfirmDepositCommand,
	) (domain.Transaction, error)

	FailDeposit(
		ctx context.Context,
		command FailDepositCommand,
	) (domain.Transaction, error)
}
