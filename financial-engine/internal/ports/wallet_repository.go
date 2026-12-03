package ports

import (
	"context"

	"financial-engine/internal/domain"
)

// WalletRepository defines the persistence operations
// required by the wallet service.
type WalletRepository interface {
	CreateWallet(
		ctx context.Context,
		wallet domain.Wallet,
	) (domain.Wallet, error)

	FindWalletByID(
		ctx context.Context,
		walletID string,
	) (domain.Wallet, error)

	FindWalletByUserAndCurrency(
		ctx context.Context,
		userID string,
		currency string,
	) (domain.Wallet, error)
}
