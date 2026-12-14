package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"financial-engine/internal/service"
)

type ExchangeHandler struct {
	exchangeService *service.ExchangeRateService
}

func NewExchangeHandler(
	exchangeService *service.ExchangeRateService,
) *ExchangeHandler {
	return &ExchangeHandler{
		exchangeService: exchangeService,
	}
}

type exchangePreviewRequest struct {
	FromCurrency string `json:"from_currency"`
	ToCurrency   string `json:"to_currency"`
	AmountMinor  int64  `json:"amount_minor"`
}

func (h *ExchangeHandler) Preview(
	w http.ResponseWriter,
	r *http.Request,
) {
	var request exchangePreviewRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		writeExchangeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid request body.",
		})
		return
	}

	result, err := h.exchangeService.Preview(
		r.Context(),
		request.FromCurrency,
		request.ToCurrency,
		request.AmountMinor,
	)

	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidAmount):
			writeExchangeJSON(w, http.StatusBadRequest, map[string]string{
				"error": err.Error(),
			})

		case errors.Is(err, service.ErrStaleRate):
			writeExchangeJSON(w, http.StatusServiceUnavailable, map[string]string{
				"error": err.Error(),
			})

		case errors.Is(err, service.ErrInvalidRate),
			errors.Is(err, service.ErrAmountTooBig):
			writeExchangeJSON(w, http.StatusUnprocessableEntity, map[string]string{
				"error": err.Error(),
			})

		default:
			writeExchangeJSON(w, http.StatusBadGateway, map[string]string{
				"error": "Unable to retrieve exchange rate.",
			})
		}
		return
	}

	writeExchangeJSON(w, http.StatusOK, result)
}

func writeExchangeJSON(
	w http.ResponseWriter,
	status int,
	data any,
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(data)
}
