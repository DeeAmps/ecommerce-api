// Package service provides business logic for the Notification Service
//
// Chapter 25: Notification Service
// =================================
// Notification service with multiple channel support

package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"html/template"
	"log/slog"
	"strings"
	"time"

	"github.com/yourusername/go-ecommerce/services/notification/internal/provider"
	"github.com/yourusername/go-ecommerce/services/notification/internal/repository"
)

// NotificationService provides notification business logic
type NotificationService struct {
	repo          repository.NotificationRepository
	emailProvider provider.EmailProvider
	smsProvider   provider.SMSProvider
	pushProvider  provider.PushProvider
	logger        *slog.Logger
}

// NewNotificationService creates a new notification service
func NewNotificationService(
	repo repository.NotificationRepository,
	emailProvider provider.EmailProvider,
	smsProvider provider.SMSProvider,
	pushProvider provider.PushProvider,
	logger *slog.Logger,
) *NotificationService {
	return &NotificationService{
		repo:          repo,
		emailProvider: emailProvider,
		smsProvider:   smsProvider,
		pushProvider:  pushProvider,
		logger:        logger,
	}
}

// SendEmailInput represents input for sending an email
type SendEmailInput struct {
	To           string
	UserID       string
	TemplateID   string
	TemplateData map[string]string
	Subject      string
	HTMLBody     string
	TextBody     string
	Channel      string // transactional, marketing
}

// SendEmailResult represents the result of sending an email
type SendEmailResult struct {
	NotificationID string
	MessageID      string
	Status         string
}

// SendEmail sends an email notification
func (s *NotificationService) SendEmail(ctx context.Context, input *SendEmailInput) (*SendEmailResult, error) {
	s.logger.Info("Sending email", "to", input.To, "template", input.TemplateID)

	// Check user preferences
	if input.UserID != "" && input.Channel == "marketing" {
		prefs, _ := s.repo.GetUserPreference(ctx, input.UserID)
		if prefs != nil && !prefs.MarketingEnabled {
			return nil, fmt.Errorf("user has opted out of marketing emails")
		}
	}

	// Check for duplicate
	dedupKey := s.generateDedupKey("email", input.To, input.Subject)
	isDup, _ := s.repo.CheckDuplicate(ctx, dedupKey)
	if isDup {
		s.logger.Warn("Duplicate email detected, skipping", "to", input.To)
		return nil, fmt.Errorf("duplicate notification")
	}

	// Process template if provided
	subject := input.Subject
	htmlBody := input.HTMLBody
	textBody := input.TextBody

	if input.TemplateID != "" {
		tpl, err := s.repo.GetTemplateByName(ctx, input.TemplateID)
		if err != nil || tpl == nil {
			return nil, fmt.Errorf("template not found: %s", input.TemplateID)
		}

		subject = s.processTemplate(tpl.Subject, input.TemplateData)
		htmlBody = s.processTemplate(tpl.Body, input.TemplateData)
		textBody = s.stripHTML(htmlBody)
	}

	// Create notification record
	notification := &repository.Notification{
		UserID:     input.UserID,
		Type:       repository.NotificationTypeEmail,
		Channel:    input.Channel,
		TemplateID: input.TemplateID,
		Subject:    subject,
		Body:       htmlBody,
		Data:       input.TemplateData,
		Status:     repository.NotificationStatusPending,
	}

	if err := s.repo.Create(ctx, notification); err != nil {
		return nil, fmt.Errorf("failed to create notification: %w", err)
	}

	// Send email
	messageID, err := s.emailProvider.SendEmail(ctx, &provider.SendEmailInput{
		To:       input.To,
		Subject:  subject,
		HTMLBody: htmlBody,
		TextBody: textBody,
	})

	now := time.Now()
	if err != nil {
		notification.Status = repository.NotificationStatusFailed
		notification.Error = err.Error()
		s.repo.Update(ctx, notification)

		s.logger.Error("Failed to send email", "error", err, "to", input.To)
		return nil, fmt.Errorf("failed to send email: %w", err)
	}

	// Update notification status
	notification.Status = repository.NotificationStatusSent
	notification.SentAt = &now
	s.repo.Update(ctx, notification)

	// Mark as sent for deduplication
	s.repo.MarkAsSent(ctx, dedupKey, 24*time.Hour)

	s.logger.Info("Email sent", "notification_id", notification.ID, "message_id", messageID)

	return &SendEmailResult{
		NotificationID: notification.ID,
		MessageID:      messageID,
		Status:         notification.Status,
	}, nil
}

// SendSMSInput represents input for sending an SMS
type SendSMSInput struct {
	To      string
	UserID  string
	Message string
	Channel string
}

// SendSMSResult represents the result of sending an SMS
type SendSMSResult struct {
	NotificationID string
	MessageID      string
	Status         string
}

// SendSMS sends an SMS notification
func (s *NotificationService) SendSMS(ctx context.Context, input *SendSMSInput) (*SendSMSResult, error) {
	s.logger.Info("Sending SMS", "to", input.To)

	// Check user preferences
	if input.UserID != "" {
		prefs, _ := s.repo.GetUserPreference(ctx, input.UserID)
		if prefs != nil && !prefs.SMSEnabled {
			return nil, fmt.Errorf("user has opted out of SMS")
		}
	}

	// Check for duplicate
	dedupKey := s.generateDedupKey("sms", input.To, input.Message)
	isDup, _ := s.repo.CheckDuplicate(ctx, dedupKey)
	if isDup {
		s.logger.Warn("Duplicate SMS detected, skipping", "to", input.To)
		return nil, fmt.Errorf("duplicate notification")
	}

	// Create notification record
	notification := &repository.Notification{
		UserID:  input.UserID,
		Type:    repository.NotificationTypeSMS,
		Channel: input.Channel,
		Body:    input.Message,
		Status:  repository.NotificationStatusPending,
	}

	if err := s.repo.Create(ctx, notification); err != nil {
		return nil, fmt.Errorf("failed to create notification: %w", err)
	}

	// Send SMS
	messageID, err := s.smsProvider.SendSMS(ctx, &provider.SendSMSInput{
		To:      input.To,
		Message: input.Message,
	})

	now := time.Now()
	if err != nil {
		notification.Status = repository.NotificationStatusFailed
		notification.Error = err.Error()
		s.repo.Update(ctx, notification)

		s.logger.Error("Failed to send SMS", "error", err, "to", input.To)
		return nil, fmt.Errorf("failed to send SMS: %w", err)
	}

	notification.Status = repository.NotificationStatusSent
	notification.SentAt = &now
	s.repo.Update(ctx, notification)

	s.repo.MarkAsSent(ctx, dedupKey, 24*time.Hour)

	s.logger.Info("SMS sent", "notification_id", notification.ID, "message_id", messageID)

	return &SendSMSResult{
		NotificationID: notification.ID,
		MessageID:      messageID,
		Status:         notification.Status,
	}, nil
}

// SendPushInput represents input for sending a push notification
type SendPushInput struct {
	UserID    string
	Title     string
	Body      string
	Icon      string
	ActionURL string
	Data      map[string]string
}

// SendPushResult represents the result of sending a push notification
type SendPushResult struct {
	NotificationID string
	Status         string
}

// SendPush sends a push notification
func (s *NotificationService) SendPush(ctx context.Context, input *SendPushInput) (*SendPushResult, error) {
	s.logger.Info("Sending push notification", "user_id", input.UserID)

	// Check user preferences
	prefs, _ := s.repo.GetUserPreference(ctx, input.UserID)
	if prefs != nil && !prefs.PushEnabled {
		return nil, fmt.Errorf("user has opted out of push notifications")
	}

	// Create notification record
	notification := &repository.Notification{
		UserID:  input.UserID,
		Type:    repository.NotificationTypePush,
		Subject: input.Title,
		Body:    input.Body,
		Data:    input.Data,
		Status:  repository.NotificationStatusPending,
	}

	if err := s.repo.Create(ctx, notification); err != nil {
		return nil, fmt.Errorf("failed to create notification: %w", err)
	}

	// Send push notification
	err := s.pushProvider.SendPush(ctx, &provider.SendPushInput{
		UserID:    input.UserID,
		Title:     input.Title,
		Body:      input.Body,
		Icon:      input.Icon,
		ActionURL: input.ActionURL,
		Data:      input.Data,
	})

	now := time.Now()
	if err != nil {
		notification.Status = repository.NotificationStatusFailed
		notification.Error = err.Error()
		s.repo.Update(ctx, notification)

		s.logger.Error("Failed to send push", "error", err, "user_id", input.UserID)
		return nil, fmt.Errorf("failed to send push: %w", err)
	}

	notification.Status = repository.NotificationStatusSent
	notification.SentAt = &now
	s.repo.Update(ctx, notification)

	s.logger.Info("Push notification sent", "notification_id", notification.ID)

	return &SendPushResult{
		NotificationID: notification.ID,
		Status:         notification.Status,
	}, nil
}

// GetNotification retrieves a notification
func (s *NotificationService) GetNotification(ctx context.Context, id string) (*repository.Notification, error) {
	return s.repo.GetByID(ctx, id)
}

// ListNotifications lists notifications
func (s *NotificationService) ListNotifications(ctx context.Context, filter *repository.NotificationFilter) ([]*repository.Notification, int, error) {
	return s.repo.List(ctx, filter)
}

// MarkAsRead marks notifications as read
func (s *NotificationService) MarkAsRead(ctx context.Context, ids []string, userID string) (int, error) {
	return s.repo.MarkAsRead(ctx, ids, userID)
}

// GetUnreadCount gets the count of unread notifications
func (s *NotificationService) GetUnreadCount(ctx context.Context, userID string) (int, error) {
	return s.repo.GetUnreadCount(ctx, userID)
}

// GetUserPreference retrieves user notification preferences
func (s *NotificationService) GetUserPreference(ctx context.Context, userID string) (*repository.UserPreference, error) {
	return s.repo.GetUserPreference(ctx, userID)
}

// SaveUserPreference saves user notification preferences
func (s *NotificationService) SaveUserPreference(ctx context.Context, pref *repository.UserPreference) error {
	return s.repo.SaveUserPreference(ctx, pref)
}

// Helper functions

func (s *NotificationService) generateDedupKey(notifType, recipient, content string) string {
	hash := sha256.Sum256([]byte(notifType + recipient + content))
	return fmt.Sprintf("%x", hash[:16])
}

func (s *NotificationService) processTemplate(templateStr string, data map[string]string) string {
	if data == nil {
		return templateStr
	}

	tpl, err := template.New("notification").Parse(templateStr)
	if err != nil {
		return templateStr
	}

	var buf bytes.Buffer
	if err := tpl.Execute(&buf, data); err != nil {
		return templateStr
	}

	return buf.String()
}

func (s *NotificationService) stripHTML(html string) string {
	// Simple HTML stripping - in production, use a proper library
	text := html
	text = strings.ReplaceAll(text, "<br>", "\n")
	text = strings.ReplaceAll(text, "<br/>", "\n")
	text = strings.ReplaceAll(text, "<br />", "\n")
	text = strings.ReplaceAll(text, "</p>", "\n\n")
	text = strings.ReplaceAll(text, "</div>", "\n")

	// Remove remaining tags
	for {
		start := strings.Index(text, "<")
		if start == -1 {
			break
		}
		end := strings.Index(text[start:], ">")
		if end == -1 {
			break
		}
		text = text[:start] + text[start+end+1:]
	}

	return strings.TrimSpace(text)
}

