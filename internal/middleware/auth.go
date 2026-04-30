package middleware

import (
	"net/http"
	"strings"

	"stockai2api/internal/config"
)

// Auth returns a middleware that validates Bearer token
func Auth(cfg *config.Config) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if len(cfg.APIKeys) > 0 {
				authHeader := r.Header.Get("Authorization")
				if authHeader == "" {
					http.Error(w, `{"error":{"message":"Missing Authorization header","type":"auth_error"}}`, http.StatusUnauthorized)
					return
				}
				if !strings.HasPrefix(authHeader, "Bearer ") {
					http.Error(w, `{"error":{"message":"Invalid Authorization header format","type":"auth_error"}}`, http.StatusForbidden)
					return
				}
				apiKey := strings.TrimPrefix(authHeader, "Bearer ")
				if !cfg.ValidateAPIKey(apiKey) {
					http.Error(w, `{"error":{"message":"Invalid API key","type":"auth_error"}}`, http.StatusForbidden)
					return
				}
			}
			next(w, r)
		}
	}
}
