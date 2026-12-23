package repository

import (
	"context"
	"errors"
	"math"
	"strings"
	"sync"
	"time"

	"financial-engine/internal/domain"
	"financial-engine/internal/ports"
)

var (
	ErrInvalidTransferCommand = errors.New(
		"invalid transfer command",
	)

	ErrDestinationBalanceOverflow = errors.New(
		"destination wallet balance overflow",
	)
)

// MemoryRepository is an in-memory implementation of the
// financial repository.
//
// It is useful for development and testing.
// It is NOT persistent storage.
type MemoryRepository struct {
	mu sync.RWMutex

	wallets               map[string]domain.Wallet
	walletByOwnerCurrency map[string]string
	transactions          map[string]domain.Transaction
	ledgerEntries         map[string][]domain.LedgerEntry
	idempotency           map[string]domain.IdempotencyRecord
}

// NewMemoryRepository creates and initializes the repository.
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		wallets:               make(map[string]domain.Wallet),
		walletByOwnerCurrency: make(map[string]string),
		transactions:          make(map[string]domain.Transaction),
		ledgerEntries:         make(map[string][]domain.LedgerEntry),
		idempotency:           make(map[string]domain.IdempotencyRecord),
	}
}

// walletOwnerCurrencyKey creates a consistent lookup key
// for a user's wallet in a particular currency.
func walletOwnerCurrencyKey(userID, currency string) string {
	return strings.TrimSpace(userID) + ":" +
		strings.ToUpper(strings.TrimSpace(currency))
}

// AddWallet adds a wallet to the in-memory repository.
//
// This method is intended for development setup and tests.
func (r *MemoryRepository) AddWallet(
	wallet domain.Wallet,
) error {
	if r == nil {
		return errors.New("repository is nil")
	}

	if err := wallet.Validate(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.wallets[wallet.ID]; exists {
		return errors.New("wallet already exists")
	}

	ownerKey := walletOwnerCurrencyKey(
		wallet.UserID,
		wallet.Currency,
	)

	if _, exists := r.walletByOwnerCurrency[ownerKey]; exists {
		return errors.New(
			"user already has a wallet in this currency",
		)
	}

	r.wallets[wallet.ID] = wallet
	r.walletByOwnerCurrency[ownerKey] = wallet.ID

	return nil
}

// CreateWallet creates a wallet.
//
// If the user already has a wallet in the requested currency,
// the existing wallet is returned instead of creating another one.
func (r *MemoryRepository) CreateWallet(
	ctx context.Context,
	wallet domain.Wallet,
) (domain.Wallet, error) {
	if r == nil {
		return domain.Wallet{}, errors.New("repository is nil")
	}

	if err := ctx.Err(); err != nil {
		return domain.Wallet{}, err
	}

	if err := wallet.Validate(); err != nil {
		return domain.Wallet{}, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	ownerKey := walletOwnerCurrencyKey(
		wallet.UserID,
		wallet.Currency,
	)

	// Return the existing wallet if this user already
	// has one in the requested currency.
	if existingID, exists := r.walletByOwnerCurrency[ownerKey]; exists {
		existingWallet, walletExists := r.wallets[existingID]

		if !walletExists {
			return domain.Wallet{}, errors.New(
				"wallet ownership index is inconsistent",
			)
		}

		return existingWallet, nil
	}

	// Prevent duplicate wallet IDs.
	if _, exists := r.wallets[wallet.ID]; exists {
		return domain.Wallet{}, errors.New("wallet already exists")
	}

	r.wallets[wallet.ID] = wallet
	r.walletByOwnerCurrency[ownerKey] = wallet.ID

	return wallet, nil
}

// GetWallet returns a snapshot of a wallet.
//
// This method is retained for existing development code.
func (r *MemoryRepository) GetWallet(
	walletID string,
) (domain.Wallet, error) {
	if r == nil {
		return domain.Wallet{}, errors.New("repository is nil")
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	wallet, exists := r.wallets[walletID]
	if !exists {
		return domain.Wallet{}, ports.ErrNotFound
	}

	return wallet, nil
}

// FindWalletByID retrieves a wallet using its ID.
func (r *MemoryRepository) FindWalletByID(
	ctx context.Context,
	walletID string,
) (domain.Wallet, error) {
	if r == nil {
		return domain.Wallet{}, errors.New("repository is nil")
	}

	if err := ctx.Err(); err != nil {
		return domain.Wallet{}, err
	}

	return r.GetWallet(strings.TrimSpace(walletID))
}

// FindWalletByUserAndCurrency retrieves a user's wallet
// for a particular currency.
func (r *MemoryRepository) FindWalletByUserAndCurrency(
	ctx context.Context,
	userID string,
	currency string,
) (domain.Wallet, error) {
	if r == nil {
		return domain.Wallet{}, errors.New("repository is nil")
	}

	if err := ctx.Err(); err != nil {
		return domain.Wallet{}, err
	}

	userID = strings.TrimSpace(userID)
	currency = strings.ToUpper(strings.TrimSpace(currency))

	if userID == "" || currency == "" {
		return domain.Wallet{}, ports.ErrNotFound
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	ownerKey := walletOwnerCurrencyKey(userID, currency)

	walletID, exists := r.walletByOwnerCurrency[ownerKey]
	if !exists {
		return domain.Wallet{}, ports.ErrNotFound
	}

	wallet, exists := r.wallets[walletID]
	if !exists {
		return domain.Wallet{}, ports.ErrNotFound
	}

	return wallet, nil
}

// GetTransaction returns a stored transaction.
func (r *MemoryRepository) GetTransaction(
	transactionID string,
) (domain.Transaction, error) {
	if r == nil {
		return domain.Transaction{}, errors.New("repository is nil")
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	transaction, exists := r.transactions[transactionID]
	if !exists {
		return domain.Transaction{}, ports.ErrNotFound
	}

	return transaction, nil
}

// GetLedgerEntries returns a copy of the stored ledger entries.
func (r *MemoryRepository) GetLedgerEntries(
	transactionID string,
) ([]domain.LedgerEntry, error) {
	if r == nil {
		return nil, errors.New("repository is nil")
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	entries, exists := r.ledgerEntries[transactionID]
	if !exists {
		return nil, ports.ErrNotFound
	}

	return append([]domain.LedgerEntry(nil), entries...), nil
}

// TransferTx performs the complete transfer while holding a lock.
//
// In production, the equivalent work is performed inside a
// PostgreSQL transaction with appropriate wallet-row locking.
func (r *MemoryRepository) TransferTx(
	ctx context.Context,
	command ports.TransferCommand,
) (domain.Transaction, error) {
	if r == nil {
		return domain.Transaction{}, errors.New("repository is nil")
	}

	if err := ctx.Err(); err != nil {
		return domain.Transaction{}, err
	}

	if strings.TrimSpace(command.TransactionID) == "" ||
		strings.TrimSpace(command.Reference) == "" ||
		strings.TrimSpace(command.SourceWalletID) == "" ||
		strings.TrimSpace(command.DestWalletID) == "" ||
		command.SourceWalletID == command.DestWalletID {
		return domain.Transaction{}, ErrInvalidTransferCommand
	}

	if err := command.Amount.Validate(); err != nil {
		return domain.Transaction{}, err
	}

	if err := command.Idempotency.Validate(); err != nil {
		return domain.Transaction{}, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	// Check idempotency before processing a new transfer.

	if existing, found := r.idempotency[command.Idempotency.Key]; found {
		// An expired record no longer blocks a new request.
		if !existing.ExpiresAt.IsZero() &&
			!existing.ExpiresAt.After(time.Now().UTC()) {
			delete(r.idempotency, command.Idempotency.Key)
		} else {
			if existing.RequestHash != command.Idempotency.RequestHash {
				return domain.Transaction{}, ports.ErrIdempotencyConflict
			}

			if existing.Status == domain.IdempotencyCompleted &&
				existing.TransactionID != "" {
				transaction, exists := r.transactions[existing.TransactionID]
				if exists {
					return transaction, nil
				}
			}

			return domain.Transaction{}, domain.ErrDuplicateRequest
		}
	}

	source, sourceExists := r.wallets[command.SourceWalletID]
	if !sourceExists {
		return domain.Transaction{}, ports.ErrNotFound
	}

	destination, destinationExists := r.wallets[command.DestWalletID]
	if !destinationExists {
		return domain.Transaction{}, ports.ErrNotFound
	}

	// Validate the actual stored wallets.
	if err := domain.ValidateTransfer(
		source,
		destination,
		command.Amount,
	); err != nil {
		switch {
		case errors.Is(err, domain.ErrInsufficientFunds):
			return domain.Transaction{}, ports.ErrInsufficientFunds

		case errors.Is(err, domain.ErrWalletNotActive):
			return domain.Transaction{}, ports.ErrWalletNotActive

		case errors.Is(err, domain.ErrCurrencyMismatch):
			return domain.Transaction{}, ports.ErrCurrencyMismatch

		default:
			return domain.Transaction{}, err
		}
	}

	// Verify that the supplied entries form the expected
	// balanced transfer.
	entries := append(
		[]domain.LedgerEntry(nil),
		command.Entries...,
	)

	if len(entries) != 2 {
		return domain.Transaction{}, ErrInvalidTransferCommand
	}

	if err := domain.ValidateBalancedEntries(entries); err != nil {
		return domain.Transaction{}, err
	}

	seenDebit := false
	seenCredit := false

	for _, entry := range entries {
		if entry.TransactionID != command.TransactionID ||
			entry.AmountMinor != command.Amount.AmountMinor ||
			!strings.EqualFold(entry.Currency, command.Amount.Currency) {
			return domain.Transaction{}, ErrInvalidTransferCommand
		}

		switch {
		case entry.Side == domain.Debit &&
			entry.AccountID == source.ID:

			if seenDebit {
				return domain.Transaction{}, ErrInvalidTransferCommand
			}
			seenDebit = true

		case entry.Side == domain.Credit &&
			entry.AccountID == destination.ID:

			if seenCredit {
				return domain.Transaction{}, ErrInvalidTransferCommand
			}
			seenCredit = true

		default:
			return domain.Transaction{}, ErrInvalidTransferCommand
		}
	}

	if !seenDebit || !seenCredit {
		return domain.Transaction{}, ErrInvalidTransferCommand
	}

	// Guard against integer overflow when crediting the destination.
	if destination.Balance.AmountMinor >
		math.MaxInt64-command.Amount.AmountMinor {
		return domain.Transaction{}, ErrDestinationBalanceOverflow
	}

	// Prepare the new state before changing stored wallets.
	now := time.Now().UTC()

	source.Balance.AmountMinor -= command.Amount.AmountMinor
	source.UpdatedAt = now

	destination.Balance.AmountMinor += command.Amount.AmountMinor
	destination.UpdatedAt = now

	transaction := domain.Transaction{
		ID:             command.TransactionID,
		Reference:      command.Reference,
		IdempotencyKey: command.Idempotency.Key,
		Type:           domain.TransactionTransfer,
		Status:         domain.StatusSucceeded,
		Amount:         command.Amount,
		SourceWalletID: source.ID,
		DestWalletID:   destination.ID,
		Description:    strings.TrimSpace(command.Description),
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := transaction.Validate(); err != nil {
		return domain.Transaction{}, err
	}

	// Store all resulting state while holding the same lock.
	// Other operations cannot observe a partially completed transfer.
	r.wallets[source.ID] = source
	r.wallets[destination.ID] = destination
	r.transactions[transaction.ID] = transaction
	r.ledgerEntries[transaction.ID] = entries

	record := command.Idempotency
	record.Status = domain.IdempotencyCompleted
	record.TransactionID = transaction.ID
	r.idempotency[record.Key] = record

	return transaction, nil
}
