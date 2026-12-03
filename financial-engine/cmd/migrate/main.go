package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"financial-engine/internal/database"
	"financial-engine/internal/httpapi"
	"financial-engine/internal/repository"
	"financial-engine/internal/service"

	"github.com/jackc/pgx/v5/pgxpool"
)

type HealthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
}

var requestCounter atomic.Uint64

func requestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := fmt.Sprintf(
			"%d-%d",
			time.Now().UTC().Unix(),
			requestCounter.Add(1),
		)

		w.Header().Set("X-Request-ID", requestID)

		start := time.Now()
		next.ServeHTTP(w, r)

		slog.Info(
			"http request completed",
			"request_id", requestID,
			"method", r.Method,
			"path", r.URL.Path,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

func serviceAuthMiddleware(
	expectedToken string,
	next http.Handler,
) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const bearerPrefix = "Bearer "

		authHeader := r.Header.Get("Authorization")

		if !strings.HasPrefix(authHeader, bearerPrefix) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "service authentication required",
			})
			return
		}

		providedToken := strings.TrimSpace(
			strings.TrimPrefix(authHeader, bearerPrefix),
		)

		if providedToken == "" ||
			subtle.ConstantTimeCompare(
				[]byte(providedToken),
				[]byte(expectedToken),
			) != 1 {
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "invalid service credentials",
			})
			return
		}

		next.ServeHTTP(w, r)
	})
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "method not allowed",
		})
		return
	}

	writeJSON(w, http.StatusOK, HealthResponse{
		Status:  "healthy",
		Service: "financial-engine",
	})
}

func readinessHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
				"error": "method not allowed",
			})
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := pool.Ping(ctx); err != nil {
			slog.Error("database readiness check failed", "error", err)

			writeJSON(w, http.StatusServiceUnavailable, map[string]string{
				"status": "not_ready",
				"reason": "database unavailable",
			})
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{
			"status":   "ready",
			"service":  "financial-engine",
			"database": "connected",
		})
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(value); err != nil {
		slog.Error("failed to encode JSON response", "error", err)
	}
}

func run() error {
	logger := slog.New(
		slog.NewJSONHandler(os.Stdout, nil),
	)
	slog.SetDefault(logger)

	port := os.Getenv("FINANCIAL_ENGINE_PORT")
	if port == "" {
		port = "8081"
	}

	serviceToken := strings.TrimSpace(
		os.Getenv("FINANCIAL_ENGINE_SERVICE_TOKEN"),
	)

	if serviceToken == "" {
		return errors.New(
			"FINANCIAL_ENGINE_SERVICE_TOKEN is required",
		)
	}

	startupCtx, cancelStartup := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)

	pool, err := database.OpenPostgres(startupCtx)
	cancelStartup()

	if err != nil {
		return fmt.Errorf("initialize PostgreSQL: %w", err)
	}
	defer pool.Close()

	slog.Info("PostgreSQL connection pool initialized")

	// Repository layer.
	postgresRepository := repository.NewPostgresRepository(pool)

	// Service layer.
	transferService := service.NewTransferService(
		postgresRepository,
	)

	walletService := service.NewWalletService(
		postgresRepository,
	)

	// HTTP handler layer.
	transferHandler := httpapi.NewTransferHandler(
		transferService,
	)

	walletHandler := httpapi.NewWalletHandler(
		walletService,
	)

	// Route registration.
	mux := http.NewServeMux()

	// Public infrastructure endpoints.
	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("GET /ready", readinessHandler(pool))

	// Internal wallet endpoints.
	mux.Handle(
		"POST /internal/v1/wallets",
		serviceAuthMiddleware(
			serviceToken,
			http.HandlerFunc(walletHandler.CreateWallet),
		),
	)

	mux.Handle(
		"GET /internal/v1/wallets/{wallet_id}",
		serviceAuthMiddleware(
			serviceToken,
			http.HandlerFunc(walletHandler.GetWallet),
		),
	)

	mux.Handle(
		"GET /internal/v1/users/{user_id}/wallets/{currency}",
		serviceAuthMiddleware(
			serviceToken,
			http.HandlerFunc(walletHandler.GetWalletByUserAndCurrency),
		),
	)

	// Internal transfer endpoint.
	mux.Handle(
		"POST /internal/v1/transfers",
		serviceAuthMiddleware(serviceToken, transferHandler),
	)

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           requestIDMiddleware(mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	shutdownSignal := make(chan os.Signal, 1)

	signal.Notify(
		shutdownSignal,
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer signal.Stop(shutdownSignal)

	serverErrors := make(chan error, 1)

	go func() {
		slog.Info("financial engine starting", "port", port)
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("HTTP server failed: %w", err)
		}

	case sig := <-shutdownSignal:
		slog.Info("shutdown signal received", "signal", sig.String())

		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			slog.Error("graceful shutdown failed", "error", err)

			if closeErr := server.Close(); closeErr != nil {
				slog.Error("forced server close failed", "error", closeErr)
			}
		}

		if err := <-serverErrors; err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("server stopped with error: %w", err)
		}
	}

	slog.Info("financial engine stopped")
	return nil
}

func main() {
	if err := run(); err != nil {
		slog.Error("financial engine error", "error", err)
		os.Exit(1)
	}
}
