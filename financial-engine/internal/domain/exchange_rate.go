package domain

import "time"

type ExchangeRate struct {
	BaseCurrency  string
	QuoteCurrency string
	Rate          string
	Provider      string
	RetrievedAt   time.Time
	ExpiresAt     time.Time
}
