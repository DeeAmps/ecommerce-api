// Package middleware - Logging Middleware
//
// Chapter 14: Logging & Monitoring
// ================================
// HTTP request/response logging

package middleware

import (
	"net/http"
	"time"

	"github.com/yourusername/go-ecommerce/internal/observability"
)

// LoggingMiddleware creates a middleware that logs HTTP requests
func LoggingMiddleware(logger *observability.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// Get request ID from context
			requestID := ""
			if id := r.Context().Value(RequestIDKey); id != nil {
				requestID = id.(string)
			}

			// Create request-scoped logger
			reqLogger := logger.WithRequestID(requestID)

			// Add logger to context
			ctx := observability.ContextWithLogger(r.Context(), reqLogger)
			r = r.WithContext(ctx)

			// Wrap response writer
			wrapped := &statusResponseWriter{ResponseWriter: w, statusCode: http.StatusOK}

			// Process request
			next.ServeHTTP(wrapped, r)

			// Log request
			duration := time.Since(start)
			observability.LogHTTPRequest(reqLogger, r.Method, r.URL.Path, wrapped.statusCode, duration)
		})
	}
}

// statusResponseWriter wraps http.ResponseWriter to capture status code
type statusResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (w *statusResponseWriter) WriteHeader(code int) {
	w.statusCode = code
	w.ResponseWriter.WriteHeader(code)
}

// RecoveryMiddleware creates a middleware that recovers from panics
func RecoveryMiddleware(logger *observability.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					// Get logger from context
					reqLogger := observability.LoggerFromContext(r.Context())
					
					reqLogger.Error("Panic recovered",
						"error", err,
						"method", r.Method,
						"path", r.URL.Path,
					)

					http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}

