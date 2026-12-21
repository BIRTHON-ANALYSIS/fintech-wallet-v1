package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"financial-engine/internal/domain"
	"financial-engine/internal/ports"
	"financial-engine/internal/service"
)

type WalletHandler struct {
	wallets *service.WalletService
}

func NewWalletHandler(wallets *service.WalletService) *WalletHandler {
	return &WalletHandler{
		wallets: wallets,
	}
}

type createWalletRequest struct {
	UserID   string `json:"user_id"`
	Currency string `json:"currency"`
}

type walletErrorResponse struct {
	Error string `json:"error"`
}

// POST /internal/v1/wallets
func (h *WalletHandler) CreateWallet(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeJSON(w, http.StatusMethodNotAllowed, walletErrorResponse{
			Error: "method not allowed",
		})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var input createWalletRequest

	if err := decoder.Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, walletErrorResponse{
			Error: "invalid request body",
		})
		return
	}

	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, walletErrorResponse{
			Error: "request must contain one JSON object",
		})
		return
	}

	input.UserID = strings.TrimSpace(input.UserID)
	input.Currency = strings.ToUpper(strings.TrimSpace(input.Currency))

	if input.UserID == "" || input.Currency == "" {
		writeJSON(w, http.StatusBadRequest, walletErrorResponse{
			Error: "user_id and currency are required",
		})
		return
	}

	wallet, err := h.wallets.CreateWallet(
		r.Context(),
		service.CreateWalletRequest{
			UserID:   input.UserID,
			Currency: input.Currency,
		},
	)

	if err != nil {
		slog.Error("wallet creation failed", "error", err)

		writeJSON(w, http.StatusBadRequest, walletErrorResponse{
			Error: "wallet could not be created",
		})
		return
	}

	writeJSON(w, http.StatusCreated, wallet)
}

// GET /internal/v1/wallets/{wallet_id}
func (h *WalletHandler) GetWallet(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeJSON(w, http.StatusMethodNotAllowed, walletErrorResponse{
			Error: "method not allowed",
		})
		return
	}

	walletID := strings.TrimSpace(r.PathValue("wallet_id"))

	if walletID == "" {
		writeJSON(w, http.StatusBadRequest, walletErrorResponse{
			Error: "wallet_id is required",
		})
		return
	}

	wallet, err := h.wallets.GetWallet(r.Context(), walletID)

	if err != nil {
		if errors.Is(err, ports.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, walletErrorResponse{
				Error: "wallet not found",
			})
			return
		}

		slog.Error("wallet retrieval failed", "error", err)

		writeJSON(w, http.StatusInternalServerError, walletErrorResponse{
			Error: "wallet could not be retrieved",
		})
		return
	}

	writeJSON(w, http.StatusOK, wallet)
}

// GET /internal/v1/users/{user_id}/wallets/{currency}
func (h *WalletHandler) GetWalletByUserAndCurrency(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeJSON(w, http.StatusMethodNotAllowed, walletErrorResponse{
			Error: "method not allowed",
		})
		return
	}

	userID := strings.TrimSpace(r.PathValue("user_id"))
	currency := strings.ToUpper(
		strings.TrimSpace(r.PathValue("currency")),
	)

	if userID == "" || currency == "" {
		writeJSON(w, http.StatusBadRequest, walletErrorResponse{
			Error: "user_id and currency are required",
		})
		return
	}

	wallet, err := h.wallets.GetWalletByUserAndCurrency(
		r.Context(),
		userID,
		currency,
	)

	if err != nil {
		if errors.Is(err, ports.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, walletErrorResponse{
				Error: "wallet not found",
			})
			return
		}

		slog.Error(
			"wallet lookup failed",
			"user_id", userID,
			"currency", currency,
			"error", err,
		)

		writeJSON(w, http.StatusInternalServerError, walletErrorResponse{
			Error: "wallet could not be retrieved",
		})
		return
	}

	writeJSON(w, http.StatusOK, wallet)
}

// Keep a compile-time reference to the domain wallet type.
// The service returns domain.Wallet objects.
var _ domain.Wallet

type changeWalletStatusRequest struct {
	Status    domain.WalletStatus `json:"status"`
	ChangedBy string              `json:"changed_by"`
	Reason    string              `json:"reason"`
}

func (h *WalletHandler) ChangeStatus(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeJSON(w, http.StatusMethodNotAllowed, walletErrorResponse{
			Error: "method not allowed",
		})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var input changeWalletStatusRequest

	if err := decoder.Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, walletErrorResponse{
			Error: "invalid request body",
		})
		return
	}

	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, walletErrorResponse{
			Error: "request must contain one JSON object",
		})
		return
	}

	walletID := strings.TrimSpace(r.PathValue("wallet_id"))
	input.ChangedBy = strings.TrimSpace(input.ChangedBy)
	input.Reason = strings.TrimSpace(input.Reason)

	if walletID == "" ||
		input.ChangedBy == "" ||
		input.Reason == "" {
		writeJSON(w, http.StatusBadRequest, walletErrorResponse{
			Error: "wallet_id, changed_by and reason are required",
		})
		return
	}

	switch input.Status {
	case domain.WalletActive,
		domain.WalletFrozen,
		domain.WalletClosed:
	default:
		writeJSON(w, http.StatusBadRequest, walletErrorResponse{
			Error: "invalid wallet status",
		})
		return
	}

	wallet, err := h.wallets.ChangeWalletStatus(
		r.Context(),
		service.ChangeWalletStatusRequest{
			WalletID:  walletID,
			NewStatus: input.Status,
			ChangedBy: input.ChangedBy,
			Reason:    input.Reason,
		},
	)

	if err != nil {
		switch {
		case errors.Is(err, ports.ErrNotFound):
			writeJSON(w, http.StatusNotFound, walletErrorResponse{
				Error: "wallet not found",
			})

		case errors.Is(err, ports.ErrWalletHasBalance):
			writeJSON(w, http.StatusConflict, walletErrorResponse{
				Error: "wallet must have zero balance before closure",
			})

		case errors.Is(err, domain.ErrInvalidWalletStatusTransition):
			writeJSON(w, http.StatusConflict, walletErrorResponse{
				Error: "wallet status transition is not allowed",
			})

		default:
			slog.Error(
				"wallet status change failed",
				"wallet_id", walletID,
				"error", err,
			)

			writeJSON(w, http.StatusInternalServerError, walletErrorResponse{
				Error: "wallet status could not be changed",
			})
		}
		return
	}

	writeJSON(w, http.StatusOK, wallet)
}
