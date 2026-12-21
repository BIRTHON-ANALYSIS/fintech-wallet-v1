package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"financial-engine/internal/ports"
	"financial-engine/internal/service"
)

type TransactionHandler struct {
	transactions *service.TransactionService
}

func NewTransactionHandler(
	transactions *service.TransactionService,
) *TransactionHandler {
	return &TransactionHandler{
		transactions: transactions,
	}
}

func parseHistoryDate(value string) (*time.Time, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return nil, nil
	}

	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return nil, errors.New("invalid date format")
	}

	parsed = parsed.UTC()
	return &parsed, nil
}

// GET /internal/v1/wallets/{wallet_id}/transactions
func (h *TransactionHandler) ListWalletTransactions(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeJSON(w, http.StatusMethodNotAllowed, errorResponse{
			Error: "method not allowed",
		})
		return
	}

	walletID := strings.TrimSpace(r.PathValue("wallet_id"))

	if walletID == "" {
		writeJSON(w, http.StatusBadRequest, errorResponse{
			Error: "wallet_id is required",
		})
		return
	}

	query := r.URL.Query()

	from, err := parseHistoryDate(query.Get("from"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{
			Error: "from must be an RFC3339 date",
		})
		return
	}

	to, err := parseHistoryDate(query.Get("to"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{
			Error: "to must be an RFC3339 date",
		})
		return
	}

	limit := 0

	if value := query.Get("limit"); value != "" {
		limit, err = strconv.Atoi(value)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{
				Error: "limit must be a valid integer",
			})
			return
		}
	}

	result, err := h.transactions.GetWalletHistory(
		r.Context(),
		service.TransactionHistoryRequest{
			WalletID: walletID,
			Type:     query.Get("type"),
			Status:   query.Get("status"),
			From:     from,
			To:       to,
			Limit:    limit,
			Cursor:   query.Get("cursor"),
		},
	)

	if err != nil {
		switch {
		case errors.Is(
			err,
			service.ErrInvalidTransactionHistoryRequest,
		):
			writeJSON(w, http.StatusBadRequest, errorResponse{
				Error: "invalid transaction history filters",
			})

		case errors.Is(err, ports.ErrNotFound):
			writeJSON(w, http.StatusNotFound, errorResponse{
				Error: "wallet not found",
			})

		default:
			slog.Error(
				"wallet transaction history failed",
				"wallet_id", walletID,
				"error", err,
			)

			writeJSON(w, http.StatusInternalServerError, errorResponse{
				Error: "transaction history could not be retrieved",
			})
		}
		return
	}

	writeJSON(w, http.StatusOK, result)
}

// GET /internal/v1/wallets/{wallet_id}/transactions/{transaction_id}
func (h *TransactionHandler) GetWalletTransaction(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeJSON(w, http.StatusMethodNotAllowed, errorResponse{
			Error: "method not allowed",
		})
		return
	}

	walletID := strings.TrimSpace(r.PathValue("wallet_id"))
	transactionID := strings.TrimSpace(
		r.PathValue("transaction_id"),
	)

	if walletID == "" || transactionID == "" {
		writeJSON(w, http.StatusBadRequest, errorResponse{
			Error: "wallet_id and transaction_id are required",
		})
		return
	}

	result, err := h.transactions.GetWalletTransaction(
		r.Context(),
		walletID,
		transactionID,
	)

	if err != nil {
		switch {
		case errors.Is(
			err,
			service.ErrInvalidTransactionHistoryRequest,
		):
			writeJSON(w, http.StatusBadRequest, errorResponse{
				Error: "invalid transaction request",
			})

		case errors.Is(err, ports.ErrNotFound):
			writeJSON(w, http.StatusNotFound, errorResponse{
				Error: "transaction not found",
			})

		default:
			slog.Error(
				"wallet transaction retrieval failed",
				"wallet_id", walletID,
				"transaction_id", transactionID,
				"error", err,
			)

			writeJSON(w, http.StatusInternalServerError, errorResponse{
				Error: "transaction could not be retrieved",
			})
		}
		return
	}

	writeJSON(w, http.StatusOK, result)
}
