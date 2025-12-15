// Package provider provides notification provider integrations
//
// Chapter 25: Notification Service
// =================================
// Provider abstractions for email, SMS, and push

package provider

import (
	"context"
)

// EmailProvider defines the interface for email providers
type EmailProvider interface {
	SendEmail(ctx context.Context, input *SendEmailInput) (messageID string, err error)
}

// SMSProvider defines the interface for SMS providers
type SMSProvider interface {
	SendSMS(ctx context.Context, input *SendSMSInput) (messageID string, err error)
}

// PushProvider defines the interface for push notification providers
type PushProvider interface {
	SendPush(ctx context.Context, input *SendPushInput) error
}

// SendEmailInput represents input for sending an email
type SendEmailInput struct {
	To          string
	From        string
	FromName    string
	Subject     string
	HTMLBody    string
	TextBody    string
	Attachments []Attachment
}

// Attachment represents an email attachment
type Attachment struct {
	Filename    string
	ContentType string
	Content     []byte
}

// SendSMSInput represents input for sending an SMS
type SendSMSInput struct {
	To      string
	From    string
	Message string
}

// SendPushInput represents input for sending a push notification
type SendPushInput struct {
	UserID    string
	DeviceID  string
	Title     string
	Body      string
	Icon      string
	ActionURL string
	Data      map[string]string
}

