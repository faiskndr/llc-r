package middleware

import (
	"context"
	"llc-r/backend/helpers"
	"llc-r/backend/model"
	"net/http"
	"strings"
	"time"

	"gorm.io/gorm"
)

// CORSMiddleware handles CORS headers for all requests
func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// AuthMiddleware checks for valid JWT token in the Authorization header
// If token is valid, it sets the user information in the request context
func AuthMiddleware(db *gorm.DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Get token from Authorization header
			authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
			if authHeader == "" {
				http.Error(w, "Authorization header is required", http.StatusUnauthorized)
				return
			}

			token, err := helpers.ExtractBearerToken(authHeader)
			if err != nil {
				http.Error(w, "Invalid token", http.StatusUnauthorized)
				return
			}
			// Find user in database
			var session model.UserSession
			if err := db.
				Preload("User").
				Where("refresh_token_hash = ? AND revoked_at IS NULL AND expires_at > ?", helpers.HashToken(token), time.Now()).
				First(&session).Error; err != nil {
				http.Error(w, "User not found", http.StatusUnauthorized)
				return
			}

			// Set user in request context (optional - you can add a context helper)
			ctx := context.WithValue(r.Context(), "session", &session)
			r = r.WithContext(ctx)

			next.ServeHTTP(w, r)
		})
	}
}
