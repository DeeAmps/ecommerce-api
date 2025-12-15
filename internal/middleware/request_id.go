// Package middleware contains HTTP middleware for the application
//
// Chapter 1: Custom Middleware
// ============================
// Middleware in Go HTTP servers intercepts requests/responses
// to add functionality like logging, authentication, etc.

package middleware

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/rs/zerolog/log"
)

// ContextKey is a custom type for context keys to avoid collisions
type ContextKey string

const (
	// RequestIDKey is the context key for the request ID
	RequestIDKey ContextKey = "requestID"
)

// RequestIDMiddleware extracts the request ID from Chi's middleware
// and makes it available in the context with our custom key
func RequestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get the request ID from Chi's middleware
		requestID := middleware.GetReqID(r.Context())

		// Add it to our custom context key
		ctx := context.WithValue(r.Context(), RequestIDKey, requestID)

		// Update the logger with the request ID for correlation
		log.Logger = log.With().Str("request_id", requestID).Logger()

		// Add request ID to response headers for client correlation
		w.Header().Set("X-Request-ID", requestID)

		// Continue with the next handler
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GetRequestID retrieves the request ID from the context
func GetRequestID(ctx context.Context) string {
	if requestID, ok := ctx.Value(RequestIDKey).(string); ok {
		return requestID
	}
	return ""
}

