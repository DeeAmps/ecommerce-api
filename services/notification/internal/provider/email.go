// Package provider provides notification provider integrations
//
// Chapter 25: Notification Service
// =================================
// Email provider implementations

package provider

import (
	"context"

	"github.com/google/uuid"
)

// SendGridProvider implements EmailProvider using SendGrid
type SendGridProvider struct {
	apiKey   string
	from     string
	fromName string
}

// NewSendGridProvider creates a new SendGrid provider
func NewSendGridProvider(apiKey, from, fromName string) *SendGridProvider {
	return &SendGridProvider{
		apiKey:   apiKey,
		from:     from,
		fromName: fromName,
	}
}

// SendEmail sends an email via SendGrid
func (p *SendGridProvider) SendEmail(ctx context.Context, input *SendEmailInput) (string, error) {
	// In a real implementation:
	//
	// from := mail.NewEmail(p.fromName, p.from)
	// to := mail.NewEmail("", input.To)
	// message := mail.NewSingleEmail(from, input.Subject, to, input.TextBody, input.HTMLBody)
	// client := sendgrid.NewSendClient(p.apiKey)
	// response, err := client.SendWithContext(ctx, message)

	// Mock implementation
	return "sg_" + uuid.New().String(), nil
}

// SMTPProvider implements EmailProvider using SMTP
type SMTPProvider struct {
	host     string
	port     int
	username string
	password string
	from     string
}

// NewSMTPProvider creates a new SMTP provider
func NewSMTPProvider(host string, port int, username, password, from string) *SMTPProvider {
	return &SMTPProvider{
		host:     host,
		port:     port,
		username: username,
		password: password,
		from:     from,
	}
}

// SendEmail sends an email via SMTP
func (p *SMTPProvider) SendEmail(ctx context.Context, input *SendEmailInput) (string, error) {
	// In a real implementation, use net/smtp or gomail
	return "smtp_" + uuid.New().String(), nil
}

// MockEmailProvider is a mock email provider for testing
type MockEmailProvider struct{}

// NewMockEmailProvider creates a mock email provider
func NewMockEmailProvider() *MockEmailProvider {
	return &MockEmailProvider{}
}

// SendEmail mocks sending an email
func (p *MockEmailProvider) SendEmail(ctx context.Context, input *SendEmailInput) (string, error) {
	return "mock_email_" + uuid.New().String(), nil
}

