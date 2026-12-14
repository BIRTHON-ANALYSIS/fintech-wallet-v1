package exchangerate

import (
	"sync"
	"time"

	"financial-engine/internal/domain"
)

type cachedRates struct {
	rates     map[string]domain.ExchangeRate
	expiresAt time.Time
}

type RateCache struct {
	mu      sync.RWMutex
	entries map[string]cachedRates
	now     func() time.Time
}

func NewRateCache() *RateCache {
	return &RateCache{
		entries: make(map[string]cachedRates),
		now:     time.Now,
	}
}

func (c *RateCache) Get(
	baseCurrency string,
	quoteCurrency string,
) (domain.ExchangeRate, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	entry, exists := c.entries[baseCurrency]
	if !exists || !entry.expiresAt.After(c.now()) {
		return domain.ExchangeRate{}, false
	}

	rate, exists := entry.rates[quoteCurrency]
	return rate, exists
}

func (c *RateCache) Set(
	baseCurrency string,
	rates map[string]domain.ExchangeRate,
	expiresAt time.Time,
) {
	c.mu.Lock()
	defer c.mu.Unlock()

	copied := make(map[string]domain.ExchangeRate, len(rates))

	for currency, rate := range rates {
		copied[currency] = rate
	}

	c.entries[baseCurrency] = cachedRates{
		rates:     copied,
		expiresAt: expiresAt,
	}
}
