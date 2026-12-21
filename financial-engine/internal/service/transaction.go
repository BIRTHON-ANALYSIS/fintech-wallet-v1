package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"financial-engine/internal/domain"
	"financial-engine/internal/ports"
)

var ErrInvalidTransactionHistoryRequest = errors.New(
	"invalid transaction history request",
)

// TransactionService handles transaction history and retrieval.
type TransactionService struct {
	repository ports.TransactionRepository
}

func NewTransactionService(
	repository ports.TransactionRepository,
) *TransactionService {
	return &TransactionService{
		repository: repository,
	}
}

// TransactionHistoryRequest contains the filters supplied
// when requesting a wallet's transaction history.
type TransactionHistoryRequest struct {
	WalletID string
	Type     string
	Status   string
	From     *time.Time
	To       *time.Time
	Limit    int
	Cursor   string
}

// TransactionSummary exposes only the information that
// the owner of the requested wallet needs to see.
//
// It deliberately excludes the counterparty's wallet ID.
type TransactionSummary struct {
	ID          string                   `json:"id"`
	Reference   string                   `json:"reference"`
	Type        domain.TransactionType   `json:"type"`
	Status      domain.TransactionStatus `json:"status"`
	Amount      domain.Money             `json:"amount"`
	Direction   string                   `json:"direction"`
	Description string                   `json:"description,omitempty"`
	CreatedAt   time.Time                `json:"created_at"`
	UpdatedAt   time.Time                `json:"updated_at"`
}

type TransactionHistoryItem struct {
	Transaction TransactionSummary `json:"transaction"`
}

type TransactionHistoryResponse struct {
	Items      []TransactionHistoryItem `json:"items"`
	HasMore    bool                     `json:"has_more"`
	NextCursor string                   `json:"next_cursor,omitempty"`
}

type TransactionDetailResponse struct {
	Transaction   TransactionSummary   `json:"transaction"`
	LedgerEntries []domain.LedgerEntry `json:"ledger_entries"`
}

// historyCursor identifies the last transaction returned
// by the previous history request.
type historyCursor struct {
	CreatedAt time.Time `json:"created_at"`
	ID        string    `json:"id"`
}

// encodeHistoryCursor creates an opaque cursor for the client.
func encodeHistoryCursor(
	transaction domain.Transaction,
) (string, error) {
	payload, err := json.Marshal(historyCursor{
		CreatedAt: transaction.CreatedAt,
		ID:        transaction.ID,
	})
	if err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(payload), nil
}

// decodeHistoryCursor validates and decodes a pagination cursor.
func decodeHistoryCursor(
	value string,
) (historyCursor, error) {
	var cursor historyCursor

	if len(value) > 512 {
		return cursor, ErrInvalidTransactionHistoryRequest
	}

	decoded, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return cursor, ErrInvalidTransactionHistoryRequest
	}

	if err := json.Unmarshal(decoded, &cursor); err != nil {
		return cursor, ErrInvalidTransactionHistoryRequest
	}

	cursor.ID = strings.TrimSpace(cursor.ID)

	if cursor.ID == "" || cursor.CreatedAt.IsZero() {
		return cursor, ErrInvalidTransactionHistoryRequest
	}

	return cursor, nil
}

func validTransactionType(value string) bool {
	switch domain.TransactionType(value) {
	case domain.TransactionDeposit,
		domain.TransactionWithdrawal,
		domain.TransactionTransfer,
		domain.TransactionPayment,
		domain.TransactionRefund,
		domain.TransactionExchange,
		domain.TransactionBillPayment:
		return true
	default:
		return false
	}
}

func validTransactionStatus(value string) bool {
	switch domain.TransactionStatus(value) {
	case domain.StatusPending,
		domain.StatusProcessing,
		domain.StatusSucceeded,
		domain.StatusFailed,
		domain.StatusReversed:
		return true
	default:
		return false
	}
}

// transactionDirection determines whether money entered or
// left the wallet whose history is being requested.
func transactionDirection(
	transaction domain.Transaction,
	walletID string,
) string {
	switch {
	case transaction.SourceWalletID == walletID:
		return "debit"

	case transaction.DestWalletID == walletID:
		return "credit"

	default:
		return "unknown"
	}
}

// transactionSummary creates the safe response representation.
func transactionSummary(
	transaction domain.Transaction,
	walletID string,
) TransactionSummary {
	return TransactionSummary{
		ID:          transaction.ID,
		Reference:   transaction.Reference,
		Type:        transaction.Type,
		Status:      transaction.Status,
		Amount:      transaction.Amount,
		Direction:   transactionDirection(transaction, walletID),
		Description: transaction.Description,
		CreatedAt:   transaction.CreatedAt,
		UpdatedAt:   transaction.UpdatedAt,
	}
}

// GetWalletHistory retrieves a wallet's transaction history.
func (s *TransactionService) GetWalletHistory(
	ctx context.Context,
	request TransactionHistoryRequest,
) (TransactionHistoryResponse, error) {
	if s == nil || s.repository == nil {
		return TransactionHistoryResponse{}, errors.New(
			"transaction repository is not configured",
		)
	}

	if err := ctx.Err(); err != nil {
		return TransactionHistoryResponse{}, err
	}

	// Normalize request values.
	request.WalletID = strings.TrimSpace(request.WalletID)
	request.Type = strings.ToLower(strings.TrimSpace(request.Type))
	request.Status = strings.ToLower(strings.TrimSpace(request.Status))
	request.Cursor = strings.TrimSpace(request.Cursor)

	if request.WalletID == "" {
		return TransactionHistoryResponse{},
			ErrInvalidTransactionHistoryRequest
	}

	// Validate transaction type.
	if request.Type != "" &&
		!validTransactionType(request.Type) {
		return TransactionHistoryResponse{},
			ErrInvalidTransactionHistoryRequest
	}

	// Validate transaction status.
	if request.Status != "" &&
		!validTransactionStatus(request.Status) {
		return TransactionHistoryResponse{},
			ErrInvalidTransactionHistoryRequest
	}

	// Validate pagination limit.
	if request.Limit < 0 || request.Limit > 100 {
		return TransactionHistoryResponse{},
			ErrInvalidTransactionHistoryRequest
	}

	if request.Limit == 0 {
		request.Limit = 25
	}

	// Validate date range.
	if request.From != nil && request.To != nil {
		if request.From.After(*request.To) {
			return TransactionHistoryResponse{},
				ErrInvalidTransactionHistoryRequest
		}
	}

	// Build repository filters.
	filter := ports.TransactionHistoryFilter{
		WalletID: request.WalletID,
		Type:     domain.TransactionType(request.Type),
		Status:   domain.TransactionStatus(request.Status),
		From:     request.From,
		To:       request.To,

		// Fetch one extra record to determine whether
		// another page exists.
		Limit: request.Limit + 1,
	}

	// Decode the cursor when requesting subsequent pages.
	if request.Cursor != "" {
		cursor, err := decodeHistoryCursor(request.Cursor)
		if err != nil {
			return TransactionHistoryResponse{},
				ErrInvalidTransactionHistoryRequest
		}

		filter.BeforeCreatedAt = &cursor.CreatedAt
		filter.BeforeID = cursor.ID
	}

	// Retrieve transactions from PostgreSQL.
	transactions, err := s.repository.ListWalletTransactions(
		ctx,
		filter,
	)
	if err != nil {
		return TransactionHistoryResponse{}, err
	}

	// Determine whether more records are available.
	hasMore := len(transactions) > request.Limit

	if hasMore {
		transactions = transactions[:request.Limit]
	}

	response := TransactionHistoryResponse{
		Items:   make([]TransactionHistoryItem, 0, len(transactions)),
		HasMore: hasMore,
	}

	// Convert domain transactions into safe API summaries.
	for _, transaction := range transactions {
		response.Items = append(
			response.Items,
			TransactionHistoryItem{
				Transaction: transactionSummary(
					transaction,
					request.WalletID,
				),
			},
		)
	}

	// Generate the cursor from the last returned transaction.
	if hasMore && len(transactions) > 0 {
		nextCursor, err := encodeHistoryCursor(
			transactions[len(transactions)-1],
		)
		if err != nil {
			return TransactionHistoryResponse{}, err
		}

		response.NextCursor = nextCursor
	}

	return response, nil
}

// GetWalletTransaction retrieves one transaction and its
// ledger entries belonging to the requested wallet.
func (s *TransactionService) GetWalletTransaction(
	ctx context.Context,
	walletID string,
	transactionID string,
) (TransactionDetailResponse, error) {
	if s == nil || s.repository == nil {
		return TransactionDetailResponse{}, errors.New(
			"transaction repository is not configured",
		)
	}

	if err := ctx.Err(); err != nil {
		return TransactionDetailResponse{}, err
	}

	walletID = strings.TrimSpace(walletID)
	transactionID = strings.TrimSpace(transactionID)

	if walletID == "" || transactionID == "" {
		return TransactionDetailResponse{},
			ErrInvalidTransactionHistoryRequest
	}

	// The repository verifies that this transaction belongs
	// to the requested wallet.
	transaction, entries, err := s.repository.FindWalletTransaction(
		ctx,
		walletID,
		transactionID,
	)
	if err != nil {
		return TransactionDetailResponse{}, err
	}

	if entries == nil {
		entries = make([]domain.LedgerEntry, 0)
	}

	return TransactionDetailResponse{
		Transaction: transactionSummary(
			transaction,
			walletID,
		),
		LedgerEntries: entries,
	}, nil
}
