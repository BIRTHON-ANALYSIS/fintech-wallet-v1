package httpapi

import (
	"bytes"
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

type WebhookSignatureVerifier interface {
	VerifyWebhookSignature(body []byte, signature string) bool
}

type DepositHandler struct {
	deposits  *service.DepositService
	signature WebhookSignatureVerifier
}

func NewDepositHandler(
	deposits *service.DepositService,
	signature WebhookSignatureVerifier,
) *DepositHandler {
	return &DepositHandler{
		deposits:  deposits,
		signature: signature,
	}
}

func depositJSON(
	w http.ResponseWriter,
	status int,
	data any,
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func (h *DepositHandler) Initialize(
	w http.ResponseWriter,
	r *http.Request,
) {
	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	defer r.Body.Close()

	var input struct {
		WalletID string `json:"wallet_id"`
		Email    string `json:"email"`
		Amount   int64  `json:"amount_minor"`
		Currency string `json:"currency"`
	}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil {
		depositJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
		return
	}

	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		depositJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Request must contain one JSON object",
		})
		return
	}

	input.WalletID = strings.TrimSpace(input.WalletID)
	input.Email = strings.TrimSpace(input.Email)
	input.Currency = strings.ToUpper(strings.TrimSpace(input.Currency))

	idempotencyKey := strings.TrimSpace(
		r.Header.Get("Idempotency-Key"),
	)

	if input.WalletID == "" ||
		input.Email == "" ||
		idempotencyKey == "" ||
		input.Amount <= 0 ||
		input.Currency != "NGN" {
		depositJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid deposit details",
		})
		return
	}

	result, err := h.deposits.Initialize(
		r.Context(),
		service.InitializeDepositRequest{
			WalletID: input.WalletID,
			Email:    input.Email,
			Amount: domain.Money{
				AmountMinor: input.Amount,
				Currency:    input.Currency,
			},
			IdempotencyKey: idempotencyKey,
		},
	)

	if err != nil {
		slog.Error("deposit initialization failed", "error", err)

		depositJSON(w, http.StatusUnprocessableEntity, map[string]string{
			"error": "Deposit could not be initialized",
		})
		return
	}

	depositJSON(w, http.StatusCreated, result)
}

func (h *DepositHandler) Verify(
	w http.ResponseWriter,
	r *http.Request,
) {
	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	defer r.Body.Close()

	var input struct {
		WalletID  string `json:"wallet_id"`
		Reference string `json:"reference"`
	}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil {
		depositJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
		return
	}

	input.WalletID = strings.TrimSpace(input.WalletID)
	input.Reference = strings.TrimSpace(input.Reference)

	if input.WalletID == "" || input.Reference == "" {
		depositJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Wallet ID and reference are required",
		})
		return
	}

	transaction, err := h.deposits.Verify(
		r.Context(),
		service.VerifyDepositRequest{
			WalletID:  input.WalletID,
			Reference: input.Reference,
		},
	)

	if err != nil {
		if errors.Is(err, ports.ErrNotFound) {
			depositJSON(w, http.StatusNotFound, map[string]string{
				"error": "Deposit not found",
			})
			return
		}

		slog.Error("deposit verification failed", "error", err)

		depositJSON(w, http.StatusUnprocessableEntity, map[string]string{
			"error": "Deposit has not been confirmed",
		})
		return
	}

	depositJSON(w, http.StatusOK, transaction)
}

func (h *DepositHandler) PaystackWebhook(
	w http.ResponseWriter,
	r *http.Request,
) {
	if h.signature == nil {
		depositJSON(w, http.StatusServiceUnavailable, map[string]string{
			"error": "Webhook verification is not configured",
		})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	body, err := io.ReadAll(r.Body)
	if err != nil {
		depositJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid webhook body",
		})
		return
	}

	signature := r.Header.Get("x-paystack-signature")

	if !h.signature.VerifyWebhookSignature(body, signature) {
		depositJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "Invalid webhook signature",
		})
		return
	}

	var event struct {
		Event string `json:"event"`
		Data  struct {
			Reference string `json:"reference"`
		} `json:"data"`
	}

	if err := json.NewDecoder(bytes.NewReader(body)).Decode(&event); err != nil {
		depositJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid webhook event",
		})
		return
	}

	if event.Event != "charge.success" {
		depositJSON(w, http.StatusOK, map[string]string{
			"status": "ignored",
		})
		return
	}

	reference := strings.TrimSpace(event.Data.Reference)

	if reference == "" {
		depositJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Payment reference is missing",
		})
		return
	}

	_, err = h.deposits.VerifyWebhook(r.Context(), reference)

	if err != nil {
		slog.Error(
			"Paystack webhook processing failed",
			"reference", reference,
			"error", err,
		)

		depositJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Webhook processing failed",
		})
		return
	}

	depositJSON(w, http.StatusOK, map[string]string{
		"status": "processed",
	})
}
