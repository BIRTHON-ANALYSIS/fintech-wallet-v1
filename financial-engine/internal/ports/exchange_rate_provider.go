package ports

import (
	"context"
	"math/big"
	"strings"

	"financial-engine/internal/domain"
)

type ExchangeRateProvider interface {
	GetRate(
		ctx context.Context,
		baseCurrency string,
		quoteCurrency string,
	) (domain.ExchangeRate, error)
}

func validPositiveDecimal(value string) bool {
	value = strings.TrimSpace(value)

	rate, ok := new(big.Rat).SetString(value)
	if !ok {
		return false
	}

	return rate.Sign() > 0
}
