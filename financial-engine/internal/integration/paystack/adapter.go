package paystack

import (
	"context"
	"strconv"

	"financial-engine/internal/service"
)

type DepositAdapter struct {
	client *Client
}

func NewDepositAdapter(client *Client) *DepositAdapter {
	return &DepositAdapter{
		client: client,
	}
}

func (a *DepositAdapter) InitializeTransaction(
	ctx context.Context,
	input service.PaystackInitializeRequest,
) (service.PaystackInitializeResult, error) {
	result, err := a.client.Initialize(ctx, InitializeRequest{
		Email:     input.Email,
		Amount:    input.Amount,
		Currency:  input.Currency,
		Reference: input.Reference,
	})

	if err != nil {
		return service.PaystackInitializeResult{}, err
	}

	return service.PaystackInitializeResult{
		AuthorizationURL: result.AuthorizationURL,
		AccessCode:       result.AccessCode,
		Reference:        result.Reference,
	}, nil
}

func (a *DepositAdapter) VerifyTransaction(
	ctx context.Context,
	reference string,
) (service.PaystackVerificationResult, error) {
	result, err := a.client.Verify(ctx, reference)

	if err != nil {
		return service.PaystackVerificationResult{}, err
	}

	eventID := "verify:" + reference

	if result.TransactionID > 0 {
		eventID = "verify:" + strconv.FormatInt(
			result.TransactionID,
			10,
		)
	}

	return service.PaystackVerificationResult{
		Status:    result.Status,
		Reference: result.Reference,
		Amount:    result.Amount,
		Currency:  result.Currency,
		EventID:   eventID,
	}, nil
}

var _ service.PaystackClient = (*DepositAdapter)(nil)
