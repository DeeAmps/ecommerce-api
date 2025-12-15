// Package security - Audit Logging
//
// Chapter 15: Security Hardening
// ==============================
// Security audit logging

package security

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// AuditAction represents an auditable action
type AuditAction string

const (
	// Authentication actions
	AuditActionLogin              AuditAction = "user.login"
	AuditActionLoginFailed        AuditAction = "user.login_failed"
	AuditActionLogout             AuditAction = "user.logout"
	AuditActionPasswordChange     AuditAction = "user.password_change"
	AuditActionPasswordReset      AuditAction = "user.password_reset"
	AuditActionTwoFactorEnabled   AuditAction = "user.2fa_enabled"
	AuditActionTwoFactorDisabled  AuditAction = "user.2fa_disabled"

	// User actions
	AuditActionUserCreated        AuditAction = "user.created"
	AuditActionUserUpdated        AuditAction = "user.updated"
	AuditActionUserDeleted        AuditAction = "user.deleted"
	AuditActionUserRoleChanged    AuditAction = "user.role_changed"

	// Order actions
	AuditActionOrderCreated       AuditAction = "order.created"
	AuditActionOrderCancelled     AuditAction = "order.cancelled"
	AuditActionOrderRefunded      AuditAction = "order.refunded"
	AuditActionOrderStatusChanged AuditAction = "order.status_changed"

	// Product actions
	AuditActionProductCreated     AuditAction = "product.created"
	AuditActionProductUpdated     AuditAction = "product.updated"
	AuditActionProductDeleted     AuditAction = "product.deleted"
	AuditActionProductPriceChanged AuditAction = "product.price_changed"

	// Admin actions
	AuditActionAdminAccess        AuditAction = "admin.access"
	AuditActionAPIKeyCreated      AuditAction = "admin.apikey_created"
	AuditActionAPIKeyRevoked      AuditAction = "admin.apikey_revoked"
	AuditActionSettingChanged     AuditAction = "admin.setting_changed"
)

// AuditLog represents an audit log entry
type AuditLog struct {
	ID          uuid.UUID              `json:"id"`
	Timestamp   time.Time              `json:"timestamp"`
	Action      AuditAction            `json:"action"`
	UserID      *uuid.UUID             `json:"user_id,omitempty"`
	UserEmail   string                 `json:"user_email,omitempty"`
	ResourceType string               `json:"resource_type,omitempty"`
	ResourceID  string                 `json:"resource_id,omitempty"`
	IPAddress   string                 `json:"ip_address"`
	UserAgent   string                 `json:"user_agent"`
	Success     bool                   `json:"success"`
	FailReason  string                 `json:"fail_reason,omitempty"`
	OldValue    map[string]interface{} `json:"old_value,omitempty"`
	NewValue    map[string]interface{} `json:"new_value,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// AuditLogger handles audit logging
type AuditLogger struct {
	db *pgxpool.Pool
}

// NewAuditLogger creates a new audit logger
func NewAuditLogger(db *pgxpool.Pool) *AuditLogger {
	return &AuditLogger{db: db}
}

// Log logs an audit event
func (l *AuditLogger) Log(ctx context.Context, log *AuditLog) error {
	if log.ID == uuid.Nil {
		log.ID = uuid.New()
	}
	if log.Timestamp.IsZero() {
		log.Timestamp = time.Now()
	}

	oldValueJSON, _ := json.Marshal(log.OldValue)
	newValueJSON, _ := json.Marshal(log.NewValue)
	metadataJSON, _ := json.Marshal(log.Metadata)

	query := `
		INSERT INTO audit_logs (
			id, timestamp, action, user_id, user_email, resource_type, resource_id,
			ip_address, user_agent, success, fail_reason, old_value, new_value, metadata
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`

	_, err := l.db.Exec(ctx, query,
		log.ID,
		log.Timestamp,
		log.Action,
		log.UserID,
		log.UserEmail,
		log.ResourceType,
		log.ResourceID,
		log.IPAddress,
		log.UserAgent,
		log.Success,
		log.FailReason,
		oldValueJSON,
		newValueJSON,
		metadataJSON,
	)

	return err
}

// LogSuccess logs a successful action
func (l *AuditLogger) LogSuccess(ctx context.Context, action AuditAction, userID *uuid.UUID, resourceType, resourceID, ipAddress, userAgent string) error {
	return l.Log(ctx, &AuditLog{
		Action:       action,
		UserID:       userID,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		IPAddress:    ipAddress,
		UserAgent:    userAgent,
		Success:      true,
	})
}

// LogFailure logs a failed action
func (l *AuditLogger) LogFailure(ctx context.Context, action AuditAction, userID *uuid.UUID, reason, ipAddress, userAgent string) error {
	return l.Log(ctx, &AuditLog{
		Action:     action,
		UserID:     userID,
		IPAddress:  ipAddress,
		UserAgent:  userAgent,
		Success:    false,
		FailReason: reason,
	})
}

// LogDataChange logs a data change with old and new values
func (l *AuditLogger) LogDataChange(ctx context.Context, action AuditAction, userID *uuid.UUID, resourceType, resourceID string, oldValue, newValue map[string]interface{}, ipAddress, userAgent string) error {
	return l.Log(ctx, &AuditLog{
		Action:       action,
		UserID:       userID,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		IPAddress:    ipAddress,
		UserAgent:    userAgent,
		Success:      true,
		OldValue:     oldValue,
		NewValue:     newValue,
	})
}

// Query retrieves audit logs with filtering
func (l *AuditLogger) Query(ctx context.Context, filter *AuditFilter) ([]*AuditLog, error) {
	query := `
		SELECT id, timestamp, action, user_id, user_email, resource_type, resource_id,
			   ip_address, user_agent, success, fail_reason, old_value, new_value, metadata
		FROM audit_logs
		WHERE 1=1
	`
	args := []interface{}{}
	argNum := 1

	if filter.UserID != nil {
		query += ` AND user_id = $` + string(rune(argNum))
		args = append(args, *filter.UserID)
		argNum++
	}

	if filter.Action != "" {
		query += ` AND action = $` + string(rune(argNum))
		args = append(args, filter.Action)
		argNum++
	}

	if filter.ResourceType != "" {
		query += ` AND resource_type = $` + string(rune(argNum))
		args = append(args, filter.ResourceType)
		argNum++
	}

	if !filter.From.IsZero() {
		query += ` AND timestamp >= $` + string(rune(argNum))
		args = append(args, filter.From)
		argNum++
	}

	if !filter.To.IsZero() {
		query += ` AND timestamp <= $` + string(rune(argNum))
		args = append(args, filter.To)
		argNum++
	}

	query += ` ORDER BY timestamp DESC LIMIT 100`

	rows, err := l.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []*AuditLog
	for rows.Next() {
		log := &AuditLog{}
		var oldValueJSON, newValueJSON, metadataJSON []byte

		err := rows.Scan(
			&log.ID,
			&log.Timestamp,
			&log.Action,
			&log.UserID,
			&log.UserEmail,
			&log.ResourceType,
			&log.ResourceID,
			&log.IPAddress,
			&log.UserAgent,
			&log.Success,
			&log.FailReason,
			&oldValueJSON,
			&newValueJSON,
			&metadataJSON,
		)
		if err != nil {
			return nil, err
		}

		json.Unmarshal(oldValueJSON, &log.OldValue)
		json.Unmarshal(newValueJSON, &log.NewValue)
		json.Unmarshal(metadataJSON, &log.Metadata)

		logs = append(logs, log)
	}

	return logs, nil
}

// AuditFilter for querying audit logs
type AuditFilter struct {
	UserID       *uuid.UUID
	Action       AuditAction
	ResourceType string
	From         time.Time
	To           time.Time
}

