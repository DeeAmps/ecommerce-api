// Package repository provides data access for the Notification Service
//
// Chapter 25: Notification Service
// =================================
// Notification repository implementation

package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Notification represents a notification entity
type Notification struct {
	ID          string            `json:"id"`
	UserID      string            `json:"user_id"`
	Type        string            `json:"type"`    // email, sms, push
	Channel     string            `json:"channel"` // transactional, marketing
	TemplateID  string            `json:"template_id"`
	Subject     string            `json:"subject"`
	Body        string            `json:"body"`
	Data        map[string]string `json:"data"`
	Status      string            `json:"status"` // pending, sent, delivered, failed
	Error       string            `json:"error"`
	CreatedAt   time.Time         `json:"created_at"`
	SentAt      *time.Time        `json:"sent_at,omitempty"`
	DeliveredAt *time.Time        `json:"delivered_at,omitempty"`
	ReadAt      *time.Time        `json:"read_at,omitempty"`
}

// NotificationStatus constants
const (
	NotificationStatusPending   = "pending"
	NotificationStatusSending   = "sending"
	NotificationStatusSent      = "sent"
	NotificationStatusDelivered = "delivered"
	NotificationStatusFailed    = "failed"
)

// NotificationType constants
const (
	NotificationTypeEmail = "email"
	NotificationTypeSMS   = "sms"
	NotificationTypePush  = "push"
)

// Template represents a notification template
type Template struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	Subject   string    `json:"subject"`
	Body      string    `json:"body"`
	Variables []string  `json:"variables"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// UserPreference represents notification preferences
type UserPreference struct {
	UserID              string    `json:"user_id"`
	EmailEnabled        bool      `json:"email_enabled"`
	SMSEnabled          bool      `json:"sms_enabled"`
	PushEnabled         bool      `json:"push_enabled"`
	MarketingEnabled    bool      `json:"marketing_enabled"`
	OrderUpdates        bool      `json:"order_updates"`
	PromotionalEmails   bool      `json:"promotional_emails"`
	WeeklyDigest        bool      `json:"weekly_digest"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// NotificationFilter for listing notifications
type NotificationFilter struct {
	UserID     string
	Type       string
	Status     string
	UnreadOnly bool
	FromDate   *time.Time
	ToDate     *time.Time
	Page       int
	PageSize   int
}

// NotificationRepository defines the notification data access interface
type NotificationRepository interface {
	// Notifications
	Create(ctx context.Context, notification *Notification) error
	GetByID(ctx context.Context, id string) (*Notification, error)
	Update(ctx context.Context, notification *Notification) error
	List(ctx context.Context, filter *NotificationFilter) ([]*Notification, int, error)
	MarkAsRead(ctx context.Context, ids []string, userID string) (int, error)
	GetUnreadCount(ctx context.Context, userID string) (int, error)

	// Templates
	GetTemplate(ctx context.Context, id string) (*Template, error)
	GetTemplateByName(ctx context.Context, name string) (*Template, error)
	CreateTemplate(ctx context.Context, template *Template) error
	UpdateTemplate(ctx context.Context, template *Template) error

	// Preferences
	GetUserPreference(ctx context.Context, userID string) (*UserPreference, error)
	SaveUserPreference(ctx context.Context, pref *UserPreference) error

	// Deduplication
	CheckDuplicate(ctx context.Context, key string) (bool, error)
	MarkAsSent(ctx context.Context, key string, ttl time.Duration) error
}

// PostgresNotificationRepository implements NotificationRepository
type PostgresNotificationRepository struct {
	db *sql.DB
}

// NewNotificationRepository creates a new notification repository
func NewNotificationRepository(db *sql.DB) *PostgresNotificationRepository {
	return &PostgresNotificationRepository{db: db}
}

// Create creates a new notification
func (r *PostgresNotificationRepository) Create(ctx context.Context, notification *Notification) error {
	if notification.ID == "" {
		notification.ID = uuid.New().String()
	}
	notification.CreatedAt = time.Now()

	dataJSON, _ := json.Marshal(notification.Data)

	query := `
		INSERT INTO notifications (
			id, user_id, type, channel, template_id, subject, body,
			data, status, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`

	_, err := r.db.ExecContext(ctx, query,
		notification.ID,
		notification.UserID,
		notification.Type,
		notification.Channel,
		notification.TemplateID,
		notification.Subject,
		notification.Body,
		dataJSON,
		notification.Status,
		notification.CreatedAt,
	)

	return err
}

// GetByID retrieves a notification by ID
func (r *PostgresNotificationRepository) GetByID(ctx context.Context, id string) (*Notification, error) {
	query := `
		SELECT id, user_id, type, channel, template_id, subject, body,
			   data, status, error, created_at, sent_at, delivered_at, read_at
		FROM notifications
		WHERE id = $1
	`

	notification := &Notification{}
	var dataJSON []byte

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&notification.ID,
		&notification.UserID,
		&notification.Type,
		&notification.Channel,
		&notification.TemplateID,
		&notification.Subject,
		&notification.Body,
		&dataJSON,
		&notification.Status,
		&notification.Error,
		&notification.CreatedAt,
		&notification.SentAt,
		&notification.DeliveredAt,
		&notification.ReadAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	json.Unmarshal(dataJSON, &notification.Data)

	return notification, nil
}

// Update updates a notification
func (r *PostgresNotificationRepository) Update(ctx context.Context, notification *Notification) error {
	query := `
		UPDATE notifications SET
			status = $2, error = $3, sent_at = $4, delivered_at = $5, read_at = $6
		WHERE id = $1
	`

	_, err := r.db.ExecContext(ctx, query,
		notification.ID,
		notification.Status,
		notification.Error,
		notification.SentAt,
		notification.DeliveredAt,
		notification.ReadAt,
	)

	return err
}

// List lists notifications with filters
func (r *PostgresNotificationRepository) List(ctx context.Context, filter *NotificationFilter) ([]*Notification, int, error) {
	conditions := []string{"1 = 1"}
	args := []interface{}{}
	argNum := 1

	if filter.UserID != "" {
		conditions = append(conditions, fmt.Sprintf("user_id = $%d", argNum))
		args = append(args, filter.UserID)
		argNum++
	}

	if filter.Type != "" {
		conditions = append(conditions, fmt.Sprintf("type = $%d", argNum))
		args = append(args, filter.Type)
		argNum++
	}

	if filter.Status != "" {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argNum))
		args = append(args, filter.Status)
		argNum++
	}

	if filter.UnreadOnly {
		conditions = append(conditions, "read_at IS NULL")
	}

	whereClause := strings.Join(conditions, " AND ")

	// Count
	var total int
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM notifications WHERE %s", whereClause)
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Paginate
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PageSize < 1 {
		filter.PageSize = 20
	}

	offset := (filter.Page - 1) * filter.PageSize
	args = append(args, filter.PageSize, offset)

	query := fmt.Sprintf(`
		SELECT id, user_id, type, channel, template_id, subject, body,
			   data, status, error, created_at, sent_at, delivered_at, read_at
		FROM notifications
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argNum, argNum+1)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var notifications []*Notification
	for rows.Next() {
		notification := &Notification{}
		var dataJSON []byte

		err := rows.Scan(
			&notification.ID,
			&notification.UserID,
			&notification.Type,
			&notification.Channel,
			&notification.TemplateID,
			&notification.Subject,
			&notification.Body,
			&dataJSON,
			&notification.Status,
			&notification.Error,
			&notification.CreatedAt,
			&notification.SentAt,
			&notification.DeliveredAt,
			&notification.ReadAt,
		)
		if err != nil {
			return nil, 0, err
		}

		json.Unmarshal(dataJSON, &notification.Data)
		notifications = append(notifications, notification)
	}

	return notifications, total, nil
}

// MarkAsRead marks notifications as read
func (r *PostgresNotificationRepository) MarkAsRead(ctx context.Context, ids []string, userID string) (int, error) {
	if len(ids) == 0 {
		return 0, nil
	}

	placeholders := make([]string, len(ids))
	args := make([]interface{}, len(ids)+2)
	args[0] = time.Now()
	args[1] = userID

	for i, id := range ids {
		placeholders[i] = fmt.Sprintf("$%d", i+3)
		args[i+2] = id
	}

	query := fmt.Sprintf(`
		UPDATE notifications SET read_at = $1
		WHERE user_id = $2 AND id IN (%s) AND read_at IS NULL
	`, strings.Join(placeholders, ", "))

	result, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return 0, err
	}

	affected, _ := result.RowsAffected()
	return int(affected), nil
}

// GetUnreadCount gets the count of unread notifications
func (r *PostgresNotificationRepository) GetUnreadCount(ctx context.Context, userID string) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND read_at IS NULL",
		userID,
	).Scan(&count)
	return count, err
}

// GetTemplate retrieves a template by ID
func (r *PostgresNotificationRepository) GetTemplate(ctx context.Context, id string) (*Template, error) {
	query := `
		SELECT id, name, type, subject, body, variables, is_active, created_at, updated_at
		FROM notification_templates
		WHERE id = $1
	`

	template := &Template{}
	var variablesJSON []byte

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&template.ID,
		&template.Name,
		&template.Type,
		&template.Subject,
		&template.Body,
		&variablesJSON,
		&template.IsActive,
		&template.CreatedAt,
		&template.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	json.Unmarshal(variablesJSON, &template.Variables)

	return template, nil
}

// GetTemplateByName retrieves a template by name
func (r *PostgresNotificationRepository) GetTemplateByName(ctx context.Context, name string) (*Template, error) {
	query := `
		SELECT id, name, type, subject, body, variables, is_active, created_at, updated_at
		FROM notification_templates
		WHERE name = $1 AND is_active = true
	`

	template := &Template{}
	var variablesJSON []byte

	err := r.db.QueryRowContext(ctx, query, name).Scan(
		&template.ID,
		&template.Name,
		&template.Type,
		&template.Subject,
		&template.Body,
		&variablesJSON,
		&template.IsActive,
		&template.CreatedAt,
		&template.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	json.Unmarshal(variablesJSON, &template.Variables)

	return template, nil
}

// CreateTemplate creates a new template
func (r *PostgresNotificationRepository) CreateTemplate(ctx context.Context, template *Template) error {
	if template.ID == "" {
		template.ID = uuid.New().String()
	}
	template.CreatedAt = time.Now()
	template.UpdatedAt = time.Now()

	variablesJSON, _ := json.Marshal(template.Variables)

	query := `
		INSERT INTO notification_templates (
			id, name, type, subject, body, variables, is_active, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	_, err := r.db.ExecContext(ctx, query,
		template.ID,
		template.Name,
		template.Type,
		template.Subject,
		template.Body,
		variablesJSON,
		template.IsActive,
		template.CreatedAt,
		template.UpdatedAt,
	)

	return err
}

// UpdateTemplate updates a template
func (r *PostgresNotificationRepository) UpdateTemplate(ctx context.Context, template *Template) error {
	template.UpdatedAt = time.Now()

	variablesJSON, _ := json.Marshal(template.Variables)

	query := `
		UPDATE notification_templates SET
			name = $2, subject = $3, body = $4, variables = $5,
			is_active = $6, updated_at = $7
		WHERE id = $1
	`

	_, err := r.db.ExecContext(ctx, query,
		template.ID,
		template.Name,
		template.Subject,
		template.Body,
		variablesJSON,
		template.IsActive,
		template.UpdatedAt,
	)

	return err
}

// GetUserPreference retrieves user notification preferences
func (r *PostgresNotificationRepository) GetUserPreference(ctx context.Context, userID string) (*UserPreference, error) {
	query := `
		SELECT user_id, email_enabled, sms_enabled, push_enabled,
			   marketing_enabled, order_updates, promotional_emails,
			   weekly_digest, updated_at
		FROM notification_preferences
		WHERE user_id = $1
	`

	pref := &UserPreference{}
	err := r.db.QueryRowContext(ctx, query, userID).Scan(
		&pref.UserID,
		&pref.EmailEnabled,
		&pref.SMSEnabled,
		&pref.PushEnabled,
		&pref.MarketingEnabled,
		&pref.OrderUpdates,
		&pref.PromotionalEmails,
		&pref.WeeklyDigest,
		&pref.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		// Return default preferences
		return &UserPreference{
			UserID:            userID,
			EmailEnabled:      true,
			SMSEnabled:        false,
			PushEnabled:       true,
			MarketingEnabled:  true,
			OrderUpdates:      true,
			PromotionalEmails: true,
			WeeklyDigest:      false,
		}, nil
	}

	return pref, err
}

// SaveUserPreference saves user notification preferences
func (r *PostgresNotificationRepository) SaveUserPreference(ctx context.Context, pref *UserPreference) error {
	pref.UpdatedAt = time.Now()

	query := `
		INSERT INTO notification_preferences (
			user_id, email_enabled, sms_enabled, push_enabled,
			marketing_enabled, order_updates, promotional_emails,
			weekly_digest, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (user_id) DO UPDATE SET
			email_enabled = $2, sms_enabled = $3, push_enabled = $4,
			marketing_enabled = $5, order_updates = $6, promotional_emails = $7,
			weekly_digest = $8, updated_at = $9
	`

	_, err := r.db.ExecContext(ctx, query,
		pref.UserID,
		pref.EmailEnabled,
		pref.SMSEnabled,
		pref.PushEnabled,
		pref.MarketingEnabled,
		pref.OrderUpdates,
		pref.PromotionalEmails,
		pref.WeeklyDigest,
		pref.UpdatedAt,
	)

	return err
}

// CheckDuplicate checks if a notification was already sent
func (r *PostgresNotificationRepository) CheckDuplicate(ctx context.Context, key string) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx,
		"SELECT EXISTS(SELECT 1 FROM notification_dedup WHERE key = $1 AND expires_at > NOW())",
		key,
	).Scan(&exists)
	return exists, err
}

// MarkAsSent marks a notification key as sent
func (r *PostgresNotificationRepository) MarkAsSent(ctx context.Context, key string, ttl time.Duration) error {
	expiresAt := time.Now().Add(ttl)
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO notification_dedup (key, expires_at) VALUES ($1, $2)
		 ON CONFLICT (key) DO UPDATE SET expires_at = $2`,
		key, expiresAt,
	)
	return err
}

