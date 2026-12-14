package exchangerate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"financial-engine/internal/domain"
)

var (
	ErrProviderUnavailable = errors.New("exchange rate provider unavailable")
	ErrInvalidRateResponse = errors.New("invalid exchange rate response")
)

type APIProvider struct {
	baseURL    string
	httpClient *http.Client
}

func NewAPIProvider() *APIProvider {
	return &APIProvider{
		baseURL: "https://open.er-api.com/v6/latest/",
		httpClient: &http.Client{
			Timeout: 8 * time.Second,
		},
	}
}

type apiResponse struct {
	Result             string                 `json:"result"`
	BaseCode           string                 `json:"base_code"`
	TimeLastUpdateUnix int64                  `json:"time_last_update_unix"`
	TimeNextUpdateUnix int64                  `json:"time_next_update_unix"`
	Rates              map[string]json.Number `json:"conversion_rates"`
}

func (p *APIProvider) GetRate(
	ctx context.Context,
	baseCurrency string,
	quoteCurrency string,
) (domain.ExchangeRate, error) {
	baseCurrency = strings.ToUpper(strings.TrimSpace(baseCurrency))
	quoteCurrency = strings.ToUpper(strings.TrimSpace(quoteCurrency))

	if baseCurrency == "" || quoteCurrency == "" {
		return domain.ExchangeRate{}, errors.New("currencies are required")
	}

	if baseCurrency == quoteCurrency {
		return domain.ExchangeRate{
			BaseCurrency:  baseCurrency,
			QuoteCurrency: quoteCurrency,
			Rate:          "1",
			Provider:      "identity",
			RetrievedAt:   time.Now().UTC(),
			ExpiresAt:     time.Now().UTC().Add(time.Hour),
		}, nil
	}

	endpoint := p.baseURL + url.PathEscape(baseCurrency)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		endpoint,
		nil,
	)
	if err != nil {
		return domain.ExchangeRate{}, fmt.Errorf(
			"create exchange-rate request: %w", err,
		)
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return domain.ExchangeRate{}, fmt.Errorf(
			"%w: %v", ErrProviderUnavailable, err,
		)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return domain.ExchangeRate{}, fmt.Errorf(
			"%w: HTTP status %d",
			ErrProviderUnavailable,
			resp.StatusCode,
		)
	}

	var data apiResponse

	decoder := json.NewDecoder(resp.Body)
	decoder.UseNumber()

	if err := decoder.Decode(&data); err != nil {
		return domain.ExchangeRate{}, fmt.Errorf(
			"%w: %v", ErrInvalidRateResponse, err,
		)
	}

	if data.Result != "success" || data.BaseCode != baseCurrency {
		return domain.ExchangeRate{}, ErrInvalidRateResponse
	}

	rate, ok := data.Rates[quoteCurrency]
	if !ok || rate.String() == "" {
		return domain.ExchangeRate{}, fmt.Errorf(
			"%w: rate not available for %s",
			ErrInvalidRateResponse,
			quoteCurrency,
		)
	}

	retrievedAt := time.Unix(
		data.TimeLastUpdateUnix, 0,
	).UTC()

	expiresAt := time.Unix(
		data.TimeNextUpdateUnix, 0,
	).UTC()

	if data.TimeLastUpdateUnix <= 0 ||
		data.TimeNextUpdateUnix <= data.TimeLastUpdateUnix {
		return domain.ExchangeRate{}, ErrInvalidRateResponse
	}

	return domain.ExchangeRate{
			BaseCurrency:  baseCurrency,
			QuoteCurrency: quoteCurrency,
			Rate:          rate.String(),
			Provider:      "ExchangeRate-API",
			RetrievedAt:   retrievedAt,
			ExpiresAt:     expiresAt,
		},

		nil

}
