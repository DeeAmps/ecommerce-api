// Package jobs - Job Handlers
//
// Chapter 13: Background Jobs
// ===========================
// Handlers for different job types

package jobs

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
)

// Handlers contains all job handlers and their dependencies
type Handlers struct {
	logger        *slog.Logger
	emailService  EmailService
	searchService SearchService
	orderService  OrderService
}

// EmailService interface for sending emails
type EmailService interface {
	SendEmail(ctx context.Context, to, subject, template string, data map[string]interface{}) error
}

// SearchService interface for search operations
type SearchService interface {
	IndexProduct(ctx context.Context, productID uuid.UUID) error
	RemoveProduct(ctx context.Context, productID uuid.UUID) error
}

// OrderService interface for order operations
type OrderService interface {
	ProcessOrder(ctx context.Context, orderID uuid.UUID) error
}

// HandlersConfig holds configuration for handlers
type HandlersConfig struct {
	Logger        *slog.Logger
	EmailService  EmailService
	SearchService SearchService
	OrderService  OrderService
}

// NewHandlers creates handlers with dependencies
func NewHandlers(config *HandlersConfig) *Handlers {
	return &Handlers{
		logger:        config.Logger,
		emailService:  config.EmailService,
		searchService: config.SearchService,
		orderService:  config.OrderService,
	}
}

// RegisterAll registers all handlers with the worker
func (h *Handlers) RegisterAll(worker *Worker) {
	worker.RegisterHandler(JobTypeSendEmail, h.HandleSendEmail)
	worker.RegisterHandler(JobTypeSyncSearch, h.HandleSyncSearch)
	worker.RegisterHandler(JobTypeProcessOrder, h.HandleProcessOrder)
	worker.RegisterHandler(JobTypeCleanupExpired, h.HandleCleanupExpired)
	worker.RegisterHandler(JobTypeSendNotification, h.HandleSendNotification)
	worker.RegisterHandler(JobTypeGenerateReport, h.HandleGenerateReport)
}

// ============================================================
// EMAIL HANDLER
// ============================================================

// HandleSendEmail handles email sending jobs
func (h *Handlers) HandleSendEmail(ctx context.Context, job *Job) error {
	to, _ := job.Payload["to"].(string)
	subject, _ := job.Payload["subject"].(string)
	template, _ := job.Payload["template"].(string)
	data, _ := job.Payload["data"].(map[string]interface{})

	if to == "" || subject == "" || template == "" {
		return fmt.Errorf("invalid email job payload")
	}

	h.logger.Info("Sending email",
		"to", to,
		"subject", subject,
		"template", template,
	)

	if h.emailService != nil {
		return h.emailService.SendEmail(ctx, to, subject, template, data)
	}

	// Log only if no email service
	h.logger.Info("Email would be sent (no email service configured)",
		"to", to,
		"subject", subject,
	)

	return nil
}

// ============================================================
// SEARCH SYNC HANDLER
// ============================================================

// HandleSyncSearch handles search sync jobs
func (h *Handlers) HandleSyncSearch(ctx context.Context, job *Job) error {
	productIDStr, _ := job.Payload["product_id"].(string)
	action, _ := job.Payload["action"].(string)

	if productIDStr == "" {
		return fmt.Errorf("invalid sync job payload: missing product_id")
	}

	productID, err := uuid.Parse(productIDStr)
	if err != nil {
		return fmt.Errorf("invalid product_id: %w", err)
	}

	h.logger.Info("Syncing product to search",
		"product_id", productID,
		"action", action,
	)

	if h.searchService == nil {
		h.logger.Info("Search sync skipped (no search service configured)")
		return nil
	}

	switch action {
	case "index":
		return h.searchService.IndexProduct(ctx, productID)
	case "delete":
		return h.searchService.RemoveProduct(ctx, productID)
	default:
		return fmt.Errorf("unknown action: %s", action)
	}
}

// ============================================================
// ORDER PROCESSING HANDLER
// ============================================================

// HandleProcessOrder handles order processing jobs
func (h *Handlers) HandleProcessOrder(ctx context.Context, job *Job) error {
	orderIDStr, _ := job.Payload["order_id"].(string)

	if orderIDStr == "" {
		return fmt.Errorf("invalid order job payload: missing order_id")
	}

	orderID, err := uuid.Parse(orderIDStr)
	if err != nil {
		return fmt.Errorf("invalid order_id: %w", err)
	}

	h.logger.Info("Processing order", "order_id", orderID)

	if h.orderService == nil {
		h.logger.Info("Order processing skipped (no order service configured)")
		return nil
	}

	return h.orderService.ProcessOrder(ctx, orderID)
}

// ============================================================
// CLEANUP HANDLER
// ============================================================

// HandleCleanupExpired handles cleanup jobs
func (h *Handlers) HandleCleanupExpired(ctx context.Context, job *Job) error {
	dataType, _ := job.Payload["data_type"].(string)

	h.logger.Info("Running cleanup", "data_type", dataType)

	switch dataType {
	case "sessions":
		// Clean up expired sessions
		h.logger.Info("Cleaning up expired sessions")
	case "carts":
		// Clean up abandoned carts
		h.logger.Info("Cleaning up abandoned carts")
	case "tokens":
		// Clean up expired tokens
		h.logger.Info("Cleaning up expired tokens")
	default:
		h.logger.Info("Unknown data type for cleanup", "data_type", dataType)
	}

	return nil
}

// ============================================================
// NOTIFICATION HANDLER
// ============================================================

// HandleSendNotification handles notification jobs
func (h *Handlers) HandleSendNotification(ctx context.Context, job *Job) error {
	userID, _ := job.Payload["user_id"].(string)
	notificationType, _ := job.Payload["type"].(string)
	message, _ := job.Payload["message"].(string)

	h.logger.Info("Sending notification",
		"user_id", userID,
		"type", notificationType,
		"message", message,
	)

	// In production, you'd send push notifications, in-app notifications, etc.
	return nil
}

// ============================================================
// REPORT GENERATION HANDLER
// ============================================================

// HandleGenerateReport handles report generation jobs
func (h *Handlers) HandleGenerateReport(ctx context.Context, job *Job) error {
	reportType, _ := job.Payload["report_type"].(string)
	params, _ := job.Payload["params"].(map[string]interface{})

	h.logger.Info("Generating report",
		"report_type", reportType,
		"params", params,
	)

	// In production, you'd generate and store the report
	switch reportType {
	case "sales":
		h.logger.Info("Generating sales report")
	case "inventory":
		h.logger.Info("Generating inventory report")
	case "users":
		h.logger.Info("Generating users report")
	default:
		return fmt.Errorf("unknown report type: %s", reportType)
	}

	return nil
}

