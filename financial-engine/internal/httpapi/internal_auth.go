package httpapi

import (
	"crypto/subtle"
	"net/http"
	"os"
	"strings"
)

func InternalAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		expectedToken := os.Getenv("FINANCIAL_ENGINE_SERVICE_TOKEN")

		if expectedToken == "" {
			http.Error(
				w,
				"Internal authentication is not configured.",
				http.StatusServiceUnavailable,
			)
			return
		}

		authorization := r.Header.Get("Authorization")
		providedToken, found := strings.CutPrefix(
			authorization,
			"Bearer ",
		)

		if !found || providedToken == "" {
			http.Error(
				w,
				"Unauthorized.",
				http.StatusUnauthorized,
			)
			return
		}

		if subtle.ConstantTimeCompare(
			[]byte(providedToken),
			[]byte(expectedToken),
		) != 1 {
			http.Error(
				w,
				"Unauthorized.",
				http.StatusUnauthorized,
			)
			return
		}

		next.ServeHTTP(w, r)
	})
}
