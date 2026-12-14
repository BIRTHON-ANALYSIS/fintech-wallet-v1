package service

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"time"

	"financial-engine/internal/domain"
	"financial-engine/internal/ports"
)

var (
	ErrInvalidAmount = errors.New("amount must be greater than zero")
	ErrInvalidRate   = errors.New("invalid exchange rate")
	ErrStaleRate     = errors.New("exchange rate has expired")
	ErrAmountTooBig  = errors.New("converted amount exceeds supported range")
)

type ExchangePreview struct {
	FromCurrency string `json:"from_currency"`
	ToCurrency   string `json:"to_currency"`
	FromAmount   int64  `json:"from_amount_minor"`
	ToAmount     int64  `json:"to_amount_minor"`
	Rate         string `json:"rate"`
	Provider     string `json:"provider"`
	RetrievedAt  string `json:"retrieved_at"`
	ExpiresAt    string `json:"expires_at"`
}

type ExchangeRateService struct {
	provider ports.ExchangeRateProvider
	now      func() time.Time
}

func NewExchangeRateService(
	provider ports.ExchangeRateProvider,
) *ExchangeRateService {
	return &ExchangeRateService{
		provider: provider,
		now:      time.Now,
	}
}

func (s *ExchangeRateService) Preview(
	ctx context.Context,
	fromCurrency string,
	toCurrency string,
	amountMinor int64,
) (ExchangePreview, error) {
	fromCurrency = strings.ToUpper(strings.TrimSpace(fromCurrency))
	toCurrency = strings.ToUpper(strings.TrimSpace(toCurrency))

	if amountMinor <= 0 {
		return ExchangePreview{}, ErrInvalidAmount
	}

	rate, err := s.provider.GetRate(ctx, fromCurrency, toCurrency)
	if err != nil {
		return ExchangePreview{}, err
	}

	now := s.now()

	if rate.RetrievedAt.IsZero() ||
		rate.ExpiresAt.IsZero() ||
		!rate.ExpiresAt.After(now) ||
		rate.RetrievedAt.After(now) {
		return ExchangePreview{}, ErrStaleRate
	}

	rateValue, ok := new(big.Rat).SetString(rate.Rate)
	if !ok || rateValue.Sign() <= 0 {
		return ExchangePreview{}, ErrInvalidRate
	}

	// All supported currencies currently use two decimal places.
	// Therefore, multiplying minor units by the exchange rate
	// gives the converted amount in the destination minor units.
	amount := new(big.Rat).Mul(
		new(big.Rat).SetInt64(amountMinor),
		rateValue,
	)

	converted, err := roundPositiveRat(amount)
	if err != nil {
		return ExchangePreview{}, err
	}

	return ExchangePreview{
		FromCurrency: fromCurrency,
		ToCurrency:   toCurrency,
		FromAmount:   amountMinor,
		ToAmount:     converted,
		Rate:         rate.Rate,
		Provider:     rate.Provider,
		RetrievedAt:  rate.RetrievedAt.UTC().Format(time.RFC3339),
		ExpiresAt:    rate.ExpiresAt.UTC().Format(time.RFC3339),
	}, nil
}

// Rounds a positive rational number to the nearest integer.
// Half values are rounded up.
func roundPositiveRat(value *big.Rat) (int64, error) {
	if value.Sign() < 0 {
		return 0, ErrInvalidRate
	}

	numerator := new(big.Int).Set(value.Num())
	denominator := new(big.Int).Set(value.Denom())

	quotient := new(big.Int)
	remainder := new(big.Int)

	quotient.QuoRem(numerator, denominator, remainder)

	twiceRemainder := new(big.Int).Mul(
		remainder,
		big.NewInt(2),
	)

	if twiceRemainder.Cmp(denominator) >= 0 {
		quotient.Add(quotient, big.NewInt(1))
	}

	if !quotient.IsInt64() {
		return 0, ErrAmountTooBig
	}

	return quotient.Int64(), nil
}

// Keep the domain type referenced here as the provider's result contract.
var _ domain.ExchangeRate
