package httpapi

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"strings"

	"financial-engine/internal/service"
)

type AnalyticsHandler struct {
	analyticsService *service.AnalyticsService
	internalSecret   string
}

func NewAnalyticsHandler(
	analyticsService *service.AnalyticsService,
	internalSecret string,
) *AnalyticsHandler {
	return &AnalyticsHandler{
		analyticsService: analyticsService,
		internalSecret:   internalSecret,
	}
}

func (h *AnalyticsHandler) GetOverview(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Reject requests if internal authentication is not configured.
	if h.internalSecret == "" {
		http.Error(
			w,
			"Internal service authentication is not configured",
			http.StatusServiceUnavailable,
		)
		return
	}

	providedSecret := r.Header.Get("X-Internal-Service-Token")

	if subtle.ConstantTimeCompare(
		[]byte(providedSecret),
		[]byte(h.internalSecret),
	) != 1 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	userID := strings.TrimSpace(r.URL.Query().Get("user_id"))
	currency := strings.TrimSpace(r.URL.Query().Get("currency"))
	period := strings.TrimSpace(r.URL.Query().Get("period"))

	if userID == "" || currency == "" || period == "" {
		http.Error(
			w,
			"user_id, currency and period are required",
			http.StatusBadRequest,
		)
		return
	}

	result, err := h.analyticsService.GetOverview(
		r.Context(),
		userID,
		currency,
		period,
	)

	if err != nil {
		// Invalid input is a client error. Repository failures are server errors.
		if strings.Contains(err.Error(), "required") ||
			strings.Contains(err.Error(), "unsupported") {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		http.Error(
			w,
			"Unable to retrieve analytics",
			http.StatusInternalServerError,
		)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")

	if err := json.NewEncoder(w).Encode(result); err != nil {
		// The response may already have started; log this in the application
		// logger when logging is wired into the HTTP server.
		return
	}
}
