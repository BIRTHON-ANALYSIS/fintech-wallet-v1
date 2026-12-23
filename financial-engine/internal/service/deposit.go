package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"financial-engine/internal/domain"
	"financial-engine/internal/ports"
)

const paystackProvider = "paystack"

var (
	ErrInvalidDepositRequest = errors.New("invalid deposit request")
	ErrPaymentNotSuccessful  = errors.New("payment has not been confirmed")
	ErrPaymentMismatch       = errors.New("provider payment details do not match deposit")
)

type PaystackClient interface {
	InitializeTransaction(
		ctx context.Context,
		request PaystackInitializeRequest,
	) (PaystackInitializeResult, error)

	VerifyTransaction(
		ctx context.Context,
		reference string,
	) (PaystackVerificationResult, error)
}

type PaystackInitializeRequest struct {
	Email     string
	Amount    int64
	Currency  string
	Reference string
}

type PaystackInitializeResult struct {
	AuthorizationURL string
	AccessCode       string
	Reference        string
}

type PaystackVerificationResult struct {
	Status    string
	Reference string
	Amount    int64
	Currency  string
	EventID   string
}

type DepositService struct {
	repository ports.DepositRepository
	paystack   PaystackClient
}

func NewDepositService(
	repository ports.DepositRepository,
	paystack PaystackClient,
) *DepositService {
	return &DepositService{
		repository: repository,
		paystack:   paystack,
	}
}

type InitializeDepositRequest struct {
	WalletID       string
	Email          string
	Amount         domain.Money
	IdempotencyKey string
}

type InitializeDepositResult struct {
	TransactionID    string `json:"transaction_id"`
	Reference        string `json:"reference"`
	AuthorizationURL string `json:"authorization_url"`
	AccessCode       string `json:"access_code"`
	Status           string `json:"status"`
}

func (s *DepositService) Initialize(
	ctx context.Context,
	request InitializeDepositRequest,
) (InitializeDepositResult, error) {
	var result InitializeDepositResult

	if s == nil || s.repository == nil || s.paystack == nil {
		return result, errors.New("deposit service is not configured")
	}

	if err := ctx.Err(); err != nil {
		return result, err
	}

	walletID := strings.TrimSpace(request.WalletID)
	email := strings.TrimSpace(request.Email)
	key := strings.TrimSpace(request.IdempotencyKey)

	if walletID == "" || email == "" || key == "" {
		return result, ErrInvalidDepositRequest
	}

	if err := request.Amount.Validate(); err != nil {
		return result, err
	}

	currency := strings.ToUpper(strings.TrimSpace(request.Amount.Currency))
	if currency != "NGN" {
		return result, errors.New("Paystack deposit currently supports NGN only")
	}

	now := time.Now().UTC()

	transactionID, err := generateID("txn")
	if err != nil {
		return result, err
	}

	reference, err := generateID("dep")
	if err != nil {
		return result, err
	}

	canonicalRequest := struct {
		WalletID    string `json:"wallet_id"`
		AmountMinor int64  `json:"amount_minor"`
		Currency    string `json:"currency"`
		Provider    string `json:"provider"`
	}{
		WalletID:    walletID,
		AmountMinor: request.Amount.AmountMinor,
		Currency:    currency,
		Provider:    paystackProvider,
	}

	requestBytes, err := json.Marshal(canonicalRequest)
	if err != nil {
		return result, fmt.Errorf("encode deposit request: %w", err)
	}

	hash := sha256.Sum256(requestBytes)

	idempotency := domain.IdempotencyRecord{
		Key:         key,
		RequestHash: hex.EncodeToString(hash[:]),
		Status:      domain.IdempotencyProcessing,
		CreatedAt:   now,
		ExpiresAt:   now.Add(24 * time.Hour),
	}

	if err := idempotency.Validate(); err != nil {
		return result, err
	}

	command := ports.CreateDepositCommand{
		TransactionID: transactionID,
		Reference:     reference,
		WalletID:      walletID,
		Provider:      paystackProvider,
		Description:   "Wallet funding via Paystack",
		Amount: domain.Money{
			AmountMinor: request.Amount.AmountMinor,
			Currency:    currency,
		},
		Idempotency: idempotency,
	}

	transaction, err := s.repository.CreateDeposit(ctx, command)
	if err != nil {
		return result, fmt.Errorf("create pending deposit: %w", err)
	}

	if transaction.ID != transactionID {
		return result, errors.New(
			"deposit already exists; retrieve its existing payment session",
		)
	}

	initialized, err := s.paystack.InitializeTransaction(
		ctx,
		PaystackInitializeRequest{
			Email:     email,
			Amount:    request.Amount.AmountMinor,
			Currency:  currency,
			Reference: transaction.Reference,
		},
	)
	if err != nil {
		return result, fmt.Errorf("initialize Paystack payment: %w", err)
	}

	if initialized.Reference != transaction.Reference ||
		strings.TrimSpace(initialized.AuthorizationURL) == "" {
		return result, errors.New(
			"Paystack returned an invalid initialization response",
		)
	}

	return InitializeDepositResult{
		TransactionID:    transaction.ID,
		Reference:        transaction.Reference,
		AuthorizationURL: initialized.AuthorizationURL,
		AccessCode:       initialized.AccessCode,
		Status:           string(transaction.Status),
	}, nil
}

type VerifyDepositRequest struct {
	WalletID  string
	Reference string
}

func (s *DepositService) Verify(
	ctx context.Context,
	request VerifyDepositRequest,
) (domain.Transaction, error) {
	if s == nil || s.repository == nil || s.paystack == nil {
		return domain.Transaction{}, errors.New(
			"deposit service is not configured",
		)
	}

	walletID := strings.TrimSpace(request.WalletID)
	reference := strings.TrimSpace(request.Reference)

	if walletID == "" || reference == "" {
		return domain.Transaction{}, ErrInvalidDepositRequest
	}

	transaction, err := s.repository.FindDepositByReference(
		ctx,
		walletID,
		reference,
	)
	if err != nil {
		return domain.Transaction{}, err
	}

	return s.verifyAndConfirm(ctx, transaction)
}

func (s *DepositService) VerifyWebhook(
	ctx context.Context,
	reference string,
) (domain.Transaction, error) {
	if s == nil || s.repository == nil || s.paystack == nil {
		return domain.Transaction{}, errors.New(
			"deposit service is not configured",
		)
	}

	reference = strings.TrimSpace(reference)

	if reference == "" {
		return domain.Transaction{}, ErrInvalidDepositRequest
	}

	transaction, err := s.repository.FindDepositByProviderReference(
		ctx,
		reference,
	)
	if err != nil {
		return domain.Transaction{}, err
	}

	return s.verifyAndConfirm(ctx, transaction)
}

func (s *DepositService) verifyAndConfirm(
	ctx context.Context,
	transaction domain.Transaction,
) (domain.Transaction, error) {
	verified, err := s.paystack.VerifyTransaction(
		ctx,
		transaction.Reference,
	)
	if err != nil {
		return domain.Transaction{}, fmt.Errorf(
			"verify Paystack payment: %w",
			err,
		)
	}

	if !strings.EqualFold(verified.Status, "success") {
		return domain.Transaction{}, ErrPaymentNotSuccessful
	}

	if verified.Reference != transaction.Reference ||
		verified.Amount != transaction.Amount.AmountMinor ||
		!strings.EqualFold(
			verified.Currency,
			transaction.Amount.Currency,
		) {
		return domain.Transaction{}, ErrPaymentMismatch
	}

	eventID := strings.TrimSpace(verified.EventID)
	if eventID == "" {
		eventID = "verify:" + transaction.Reference
	}

	return s.repository.ConfirmDeposit(
		ctx,
		ports.ConfirmDepositCommand{
			TransactionID:     transaction.ID,
			WalletID:          transaction.DestWalletID,
			Provider:          paystackProvider,
			ProviderReference: transaction.Reference,
			ProviderEventID:   eventID,
			Amount:            transaction.Amount,
		},
	)
}
