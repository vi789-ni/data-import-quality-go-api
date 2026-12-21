package middleware

import (
<<<<<<< HEAD
	"data-import-quality/internal/auth"
=======
>>>>>>> origin/main
	"net/http"
	"strings"
)

<<<<<<< HEAD
// Auth protects /api/* endpoints using Bearer JWT (when jwtSecret is set) and/or X-API-Key (when apiKey is set).
// /auth/register, /auth/login, /health, /docs, and /openapi.yaml remain public.
func Auth(apiKey, jwtSecret string, next http.Handler) http.Handler {
	apiKey = strings.TrimSpace(apiKey)
	jwtSecret = strings.TrimSpace(jwtSecret)
	if apiKey == "" && jwtSecret == "" {
=======
// APIKey protects /api/* endpoints by checking the X-API-Key header when apiKey is set.
func APIKey(apiKey string, next http.Handler) http.Handler {
	if strings.TrimSpace(apiKey) == "" {
>>>>>>> origin/main
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}
<<<<<<< HEAD
		if apiKey != "" && r.Header.Get("X-API-Key") == apiKey {
			next.ServeHTTP(w, r)
			return
		}
		if jwtSecret != "" {
			authHeader := r.Header.Get("Authorization")
			if strings.HasPrefix(authHeader, "Bearer ") {
				token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
				if _, err := auth.ParseToken(jwtSecret, token); err == nil {
					next.ServeHTTP(w, r)
					return
				}
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"unauthorized: invalid or missing Bearer token or X-API-Key"}`))
=======
		if r.Header.Get("X-API-Key") != apiKey {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"unauthorized: invalid or missing X-API-Key"}`))
			return
		}
		next.ServeHTTP(w, r)
>>>>>>> origin/main
	})
}
