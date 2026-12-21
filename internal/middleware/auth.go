package middleware

import (
	"data-import-quality/internal/auth"
	"net/http"
	"strings"
)

// Auth protects /api/* endpoints using Bearer JWT when jwtSecret is set.
// /auth/register, /auth/login, /health, /docs, and /openapi.yaml remain public.
func Auth(jwtSecret string, next http.Handler) http.Handler {
	jwtSecret = strings.TrimSpace(jwtSecret)
	if jwtSecret == "" {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}
		authHeader := r.Header.Get("Authorization")
		if strings.HasPrefix(authHeader, "Bearer ") {
			token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
			if _, err := auth.ParseToken(jwtSecret, token); err == nil {
				next.ServeHTTP(w, r)
				return
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"unauthorized: invalid or missing Bearer token"}`))
	})
}
