package ports

import (
	"context"
	"errors"
	"time"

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
	ChangeWalletStatus(
		ctx context.Context,
		change WalletStatusChange,
	) (domain.Wallet, error)
}

type WalletStatusChange struct {
	WalletID  string
	NewStatus domain.WalletStatus
	ChangedAt time.Time
	ChangedBy string
	Reason    string
}

var ErrWalletHasBalance = errors.New(
	"wallet must have a zero balance before closure",
)
