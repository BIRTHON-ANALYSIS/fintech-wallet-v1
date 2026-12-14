package exchangerate

import (
	"math/big"
	"strings"
)

func validPositiveDecimal(value string) bool {
	value = strings.TrimSpace(value)

	rate, ok := new(big.Rat).SetString(value)
	if !ok {
		return false
	}

	return rate.Sign() > 0
}
