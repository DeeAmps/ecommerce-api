// Package handler provides HTTP handlers for the Notification Service
//
// Chapter 25: Notification Service
// =================================
// HTTP handler implementation

package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/yourusername/go-ecommerce/services/notification/internal/repository"
	"github.com/yourusername/go-ecommerce/services/notification/internal/service"
)

// HTTPHandler handles HTTP requests for the Notification Service
type HTTPHandler struct {
	svc    *service.NotificationService
	logger *slog.Logger
}

// NewHTTPHandler creates a new HTTP handler
func NewHTTPHandler(svc *service.NotificationService, logger *slog.Logger) *HTTPHandler {
	return &HTTPHandler{
		svc:    svc,
		logger: logger,
	}
}

// RegisterRoutes registers HTTP routes
func (h *HTTPHandler) RegisterRoutes(r chi.Router) {
	r.Route("/api/v1/notifications", func(r chi.Router) {
		r.Post("/email", h.SendEmail)
		r.Post("/sms", h.SendSMS)
		r.Post("/push", h.SendPush)
		r.Get("/{id}", h.GetNotification)
		r.Get("/", h.ListNotifications)
		r.Post("/mark-read", h.MarkAsRead)
		r.Get("/unread-count", h.GetUnreadCount)
	})

	r.Route("/api/v1/preferences", func(r chi.Router) {
		r.Get("/{userID}", h.GetPreferences)
		r.Put("/{userID}", h.SavePreferences)
	})

	r.Get("/health", h.HealthCheck)
	r.Get("/ready", h.ReadinessCheck)
}

// Response helpers
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func (h *HTTPHandler) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(&Response{
		Success: status >= 200 && status < 300,
		Data:    data,
	})
}

func (h *HTTPHandler) writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(&Response{
		Success: false,
		Error:   message,
	})
}

// SendEmailRequest represents the request body
type SendEmailRequest struct {
	To           string            `json:"to"`
	UserID       string            `json:"user_id"`
	TemplateID   string            `json:"template_id"`
	TemplateData map[string]string `json:"template_data"`
	Subject      string            `json:"subject"`
	HTMLBody     string            `json:"html_body"`
	TextBody     string            `json:"text_body"`
	Channel      string            `json:"channel"`
}

// SendEmail handles sending an email
func (h *HTTPHandler) SendEmail(w http.ResponseWriter, r *http.Request) {
	var req SendEmailRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.To == "" {
		h.writeError(w, http.StatusBadRequest, "recipient email is required")
		return
	}

	result, err := h.svc.SendEmail(r.Context(), &service.SendEmailInput{
		To:           req.To,
		UserID:       req.UserID,
		TemplateID:   req.TemplateID,
		TemplateData: req.TemplateData,
		Subject:      req.Subject,
		HTMLBody:     req.HTMLBody,
		TextBody:     req.TextBody,
		Channel:      req.Channel,
	})
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, result)
}

// SendSMSRequest represents the request body
type SendSMSRequest struct {
	To      string `json:"to"`
	UserID  string `json:"user_id"`
	Message string `json:"message"`
	Channel string `json:"channel"`
}

// SendSMS handles sending an SMS
func (h *HTTPHandler) SendSMS(w http.ResponseWriter, r *http.Request) {
	var req SendSMSRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.To == "" {
		h.writeError(w, http.StatusBadRequest, "recipient phone is required")
		return
	}

	result, err := h.svc.SendSMS(r.Context(), &service.SendSMSInput{
		To:      req.To,
		UserID:  req.UserID,
		Message: req.Message,
		Channel: req.Channel,
	})
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, result)
}

// SendPushRequest represents the request body
type SendPushRequest struct {
	UserID    string            `json:"user_id"`
	Title     string            `json:"title"`
	Body      string            `json:"body"`
	Icon      string            `json:"icon"`
	ActionURL string            `json:"action_url"`
	Data      map[string]string `json:"data"`
}

// SendPush handles sending a push notification
func (h *HTTPHandler) SendPush(w http.ResponseWriter, r *http.Request) {
	var req SendPushRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.UserID == "" {
		h.writeError(w, http.StatusBadRequest, "user ID is required")
		return
	}

	result, err := h.svc.SendPush(r.Context(), &service.SendPushInput{
		UserID:    req.UserID,
		Title:     req.Title,
		Body:      req.Body,
		Icon:      req.Icon,
		ActionURL: req.ActionURL,
		Data:      req.Data,
	})
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, result)
}

// GetNotification handles getting a notification
func (h *HTTPHandler) GetNotification(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		h.writeError(w, http.StatusBadRequest, "notification ID is required")
		return
	}

	notification, err := h.svc.GetNotification(r.Context(), id)
	if err != nil || notification == nil {
		h.writeError(w, http.StatusNotFound, "notification not found")
		return
	}

	h.writeJSON(w, http.StatusOK, notification)
}

// ListNotifications handles listing notifications
func (h *HTTPHandler) ListNotifications(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	page, _ := strconv.Atoi(query.Get("page"))
	if page < 1 {
		page = 1
	}

	pageSize, _ := strconv.Atoi(query.Get("page_size"))
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	filter := &repository.NotificationFilter{
		UserID:     query.Get("user_id"),
		Type:       query.Get("type"),
		Status:     query.Get("status"),
		UnreadOnly: query.Get("unread_only") == "true",
		Page:       page,
		PageSize:   pageSize,
	}

	notifications, total, err := h.svc.ListNotifications(r.Context(), filter)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"notifications": notifications,
		"total":         total,
		"page":          page,
		"page_size":     pageSize,
	})
}

// MarkAsReadRequest represents the request body
type MarkAsReadRequest struct {
	IDs    []string `json:"ids"`
	UserID string   `json:"user_id"`
}

// MarkAsRead handles marking notifications as read
func (h *HTTPHandler) MarkAsRead(w http.ResponseWriter, r *http.Request) {
	var req MarkAsReadRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	marked, err := h.svc.MarkAsRead(r.Context(), req.IDs, req.UserID)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, map[string]int{"marked": marked})
}

// GetUnreadCount handles getting unread count
func (h *HTTPHandler) GetUnreadCount(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		h.writeError(w, http.StatusBadRequest, "user ID is required")
		return
	}

	count, err := h.svc.GetUnreadCount(r.Context(), userID)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, map[string]int{"unread_count": count})
}

// GetPreferences handles getting user preferences
func (h *HTTPHandler) GetPreferences(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userID")
	if userID == "" {
		h.writeError(w, http.StatusBadRequest, "user ID is required")
		return
	}

	prefs, err := h.svc.GetUserPreference(r.Context(), userID)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, prefs)
}

// SavePreferencesRequest represents the request body
type SavePreferencesRequest struct {
	EmailEnabled      bool `json:"email_enabled"`
	SMSEnabled        bool `json:"sms_enabled"`
	PushEnabled       bool `json:"push_enabled"`
	MarketingEnabled  bool `json:"marketing_enabled"`
	OrderUpdates      bool `json:"order_updates"`
	PromotionalEmails bool `json:"promotional_emails"`
	WeeklyDigest      bool `json:"weekly_digest"`
}

// SavePreferences handles saving user preferences
func (h *HTTPHandler) SavePreferences(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userID")
	if userID == "" {
		h.writeError(w, http.StatusBadRequest, "user ID is required")
		return
	}

	var req SavePreferencesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	pref := &repository.UserPreference{
		UserID:            userID,
		EmailEnabled:      req.EmailEnabled,
		SMSEnabled:        req.SMSEnabled,
		PushEnabled:       req.PushEnabled,
		MarketingEnabled:  req.MarketingEnabled,
		OrderUpdates:      req.OrderUpdates,
		PromotionalEmails: req.PromotionalEmails,
		WeeklyDigest:      req.WeeklyDigest,
	}

	if err := h.svc.SaveUserPreference(r.Context(), pref); err != nil {
		h.writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, pref)
}

// HealthCheck handles health check requests
func (h *HTTPHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, http.StatusOK, map[string]string{"status": "healthy"})
}

// ReadinessCheck handles readiness check requests
func (h *HTTPHandler) ReadinessCheck(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

