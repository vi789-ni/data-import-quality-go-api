package middleware

import (
	"net/http"
	"strings"
)

// APIKey protects /api/* endpoints by checking the X-API-Key header when apiKey is set.
func APIKey(apiKey string, next http.Handler) http.Handler {
	if strings.TrimSpace(apiKey) == "" {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}
		if r.Header.Get("X-API-Key") != apiKey {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"unauthorized: invalid or missing X-API-Key"}`))
			return
		}
		next.ServeHTTP(w, r)
	})
}
