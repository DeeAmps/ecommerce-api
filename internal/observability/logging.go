// Package observability - Structured Logging
//
// Chapter 14: Logging & Monitoring
// ================================
// Structured logging with slog

package observability

import (
	"context"
	"io"
	"log/slog"
	"os"
	"time"

	"github.com/yourusername/go-ecommerce/internal/config"
)

// LogLevel maps string levels to slog.Level
var LogLevel = map[string]slog.Level{
	"debug": slog.LevelDebug,
	"info":  slog.LevelInfo,
	"warn":  slog.LevelWarn,
	"error": slog.LevelError,
}

// Logger wraps slog.Logger with additional functionality
type Logger struct {
	*slog.Logger
}

// NewLogger creates a new structured logger
func NewLogger(cfg *config.LoggingConfig) *Logger {
	level := LogLevel[cfg.Level]
	if level == 0 {
		level = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{
		Level:     level,
		AddSource: cfg.Level == "debug",
	}

	var handler slog.Handler
	var output io.Writer = os.Stdout

	switch cfg.Format {
	case "json":
		handler = slog.NewJSONHandler(output, opts)
	default:
		handler = slog.NewTextHandler(output, opts)
	}

	logger := slog.New(handler)
	slog.SetDefault(logger)

	return &Logger{Logger: logger}
}

// WithRequestID adds request ID to the logger
func (l *Logger) WithRequestID(requestID string) *Logger {
	return &Logger{Logger: l.With("request_id", requestID)}
}

// WithUserID adds user ID to the logger
func (l *Logger) WithUserID(userID string) *Logger {
	return &Logger{Logger: l.With("user_id", userID)}
}

// WithError adds error to the logger
func (l *Logger) WithError(err error) *Logger {
	return &Logger{Logger: l.With("error", err.Error())}
}

// WithDuration adds duration to the logger
func (l *Logger) WithDuration(d time.Duration) *Logger {
	return &Logger{Logger: l.With("duration_ms", d.Milliseconds())}
}

// ============================================================
// CONTEXT LOGGER
// ============================================================

type contextKey string

const loggerKey contextKey = "logger"

// ContextWithLogger adds logger to context
func ContextWithLogger(ctx context.Context, logger *Logger) context.Context {
	return context.WithValue(ctx, loggerKey, logger)
}

// LoggerFromContext gets logger from context
func LoggerFromContext(ctx context.Context) *Logger {
	if logger, ok := ctx.Value(loggerKey).(*Logger); ok {
		return logger
	}
	return &Logger{Logger: slog.Default()}
}

// ============================================================
// LOG HELPERS
// ============================================================

// LogHTTPRequest logs an HTTP request
func LogHTTPRequest(logger *Logger, method, path string, statusCode int, duration time.Duration) {
	level := slog.LevelInfo
	if statusCode >= 500 {
		level = slog.LevelError
	} else if statusCode >= 400 {
		level = slog.LevelWarn
	}

	logger.Log(context.Background(), level, "HTTP request",
		"method", method,
		"path", path,
		"status", statusCode,
		"duration_ms", duration.Milliseconds(),
	)
}

// LogDatabaseQuery logs a database query
func LogDatabaseQuery(logger *Logger, query string, duration time.Duration, err error) {
	attrs := []any{
		"query", truncateQuery(query, 100),
		"duration_ms", duration.Milliseconds(),
	}

	if err != nil {
		attrs = append(attrs, "error", err.Error())
		logger.Error("Database query failed", attrs...)
	} else {
		logger.Debug("Database query", attrs...)
	}
}

// LogCacheOperation logs a cache operation
func LogCacheOperation(logger *Logger, operation, key string, hit bool, duration time.Duration) {
	logger.Debug("Cache operation",
		"operation", operation,
		"key", key,
		"hit", hit,
		"duration_ms", duration.Milliseconds(),
	)
}

// LogJobProcessed logs a background job
func LogJobProcessed(logger *Logger, jobType, jobID string, success bool, duration time.Duration, err error) {
	attrs := []any{
		"job_type", jobType,
		"job_id", jobID,
		"success", success,
		"duration_ms", duration.Milliseconds(),
	}

	if err != nil {
		attrs = append(attrs, "error", err.Error())
		logger.Error("Job failed", attrs...)
	} else {
		logger.Info("Job processed", attrs...)
	}
}

// truncateQuery truncates long queries for logging
func truncateQuery(query string, maxLen int) string {
	if len(query) <= maxLen {
		return query
	}
	return query[:maxLen] + "..."
}

// ============================================================
// AUDIT LOGGING
// ============================================================

// AuditEvent represents an audit log entry
type AuditEvent struct {
	Timestamp   time.Time              `json:"timestamp"`
	UserID      string                 `json:"user_id,omitempty"`
	Action      string                 `json:"action"`
	Resource    string                 `json:"resource"`
	ResourceID  string                 `json:"resource_id,omitempty"`
	IPAddress   string                 `json:"ip_address,omitempty"`
	UserAgent   string                 `json:"user_agent,omitempty"`
	Success     bool                   `json:"success"`
	Details     map[string]interface{} `json:"details,omitempty"`
}

// LogAuditEvent logs an audit event
func LogAuditEvent(logger *Logger, event *AuditEvent) {
	attrs := []any{
		"audit", true,
		"action", event.Action,
		"resource", event.Resource,
		"success", event.Success,
	}

	if event.UserID != "" {
		attrs = append(attrs, "user_id", event.UserID)
	}
	if event.ResourceID != "" {
		attrs = append(attrs, "resource_id", event.ResourceID)
	}
	if event.IPAddress != "" {
		attrs = append(attrs, "ip_address", event.IPAddress)
	}

	logger.Info("Audit event", attrs...)
}

