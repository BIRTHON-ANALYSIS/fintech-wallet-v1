package service

import (
	"context"
	"errors"
	"financial-engine/internal/domain"
	"financial-engine/internal/ports"
	"fmt"
	"strings"
	"time"
)

var ErrInvalidWalletRequest = errors.New(
	"invalid wallet request",
)

type WalletService struct {
	repository ports.WalletRepository
}

func NewWalletService(
	repository ports.WalletRepository,
) *WalletService {
	return &WalletService{
		repository: repository,
	}
}

type CreateWalletRequest struct {
	UserID   string
	Currency string
}

func (s *WalletService) CreateWallet(
	ctx context.Context,
	request CreateWalletRequest,
) (domain.Wallet, error) {
	if s == nil || s.repository == nil {
		return domain.Wallet{}, errors.New(
			"wallet repository is not configured",
		)
	}

	if err := ctx.Err(); err != nil {
		return domain.Wallet{}, err
	}

	userID := strings.TrimSpace(request.UserID)
	currency := strings.ToUpper(
		strings.TrimSpace(request.Currency),
	)

	if userID == "" {
		return domain.Wallet{}, ErrInvalidWalletRequest
	}

	switch currency {
	case "NGN", "USD", "EUR":
	default:
		return domain.Wallet{}, domain.ErrInvalidCurrency
	}

	// Generate a unique wallet identifier.
	walletID, err := generateID("wal")
	if err != nil {
		return domain.Wallet{}, err
	}

	now := time.Now().UTC()

	wallet := domain.Wallet{
		ID:       walletID,
		UserID:   userID,
		Currency: currency,
		Balance: domain.Money{
			AmountMinor: 0,
			Currency:    currency,
		},
		Status:    domain.WalletActive,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := wallet.Validate(); err != nil {
		return domain.Wallet{}, fmt.Errorf(
			"validate new wallet: %w",
			err,
		)
	}

	return s.repository.CreateWallet(ctx, wallet)
}

func (s *WalletService) GetWallet(
	ctx context.Context,
	walletID string,
) (domain.Wallet, error) {
	if s == nil || s.repository == nil {
		return domain.Wallet{}, errors.New(
			"wallet repository is not configured",
		)
	}

	walletID = strings.TrimSpace(walletID)
	if walletID == "" {
		return domain.Wallet{}, ErrInvalidWalletRequest
	}

	return s.repository.FindWalletByID(ctx, walletID)
}

func (s *WalletService) GetWalletByUserAndCurrency(
	ctx context.Context,
	userID string,
	currency string,
) (domain.Wallet, error) {
	if s == nil || s.repository == nil {
		return domain.Wallet{}, errors.New(
			"wallet repository is not configured",
		)
	}

	userID = strings.TrimSpace(userID)
	currency = strings.ToUpper(strings.TrimSpace(currency))

	if userID == "" {
		return domain.Wallet{}, ErrInvalidWalletRequest
	}

	switch currency {
	case "NGN", "USD", "EUR":
	default:
		return domain.Wallet{}, domain.ErrInvalidCurrency
	}

	return s.repository.FindWalletByUserAndCurrency(
		ctx,
		userID,
		currency,
	)
}

type ChangeWalletStatusRequest struct {
	WalletID  string
	NewStatus domain.WalletStatus
	ChangedBy string
	Reason    string
}

func (s *WalletService) ChangeWalletStatus(
	ctx context.Context,
	request ChangeWalletStatusRequest,
) (domain.Wallet, error) {
	if s == nil || s.repository == nil {
		return domain.Wallet{}, errors.New(
			"wallet repository is not configured",
		)
	}

	if err := ctx.Err(); err != nil {
		return domain.Wallet{}, err
	}

	request.WalletID = strings.TrimSpace(request.WalletID)
	request.ChangedBy = strings.TrimSpace(request.ChangedBy)
	request.Reason = strings.TrimSpace(request.Reason)

	if request.WalletID == "" ||
		request.ChangedBy == "" ||
		request.Reason == "" {
		return domain.Wallet{}, ErrInvalidWalletRequest
	}

	return s.repository.ChangeWalletStatus(
		ctx,
		ports.WalletStatusChange{
			WalletID:  request.WalletID,
			NewStatus: request.NewStatus,
			ChangedBy: request.ChangedBy,
			Reason:    request.Reason,
		},
	)
}
