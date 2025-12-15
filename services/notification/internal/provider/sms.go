// Package provider provides notification provider integrations
//
// Chapter 25: Notification Service
// =================================
// SMS provider implementations

package provider

import (
	"context"

	"github.com/google/uuid"
)

// TwilioProvider implements SMSProvider using Twilio
type TwilioProvider struct {
	accountSID string
	authToken  string
	phoneFrom  string
}

// NewTwilioProvider creates a new Twilio provider
func NewTwilioProvider(accountSID, authToken, phoneFrom string) *TwilioProvider {
	return &TwilioProvider{
		accountSID: accountSID,
		authToken:  authToken,
		phoneFrom:  phoneFrom,
	}
}

// SendSMS sends an SMS via Twilio
func (p *TwilioProvider) SendSMS(ctx context.Context, input *SendSMSInput) (string, error) {
	// In a real implementation:
	//
	// client := twilio.NewRestClientWithParams(twilio.ClientParams{
	//     Username: p.accountSID,
	//     Password: p.authToken,
	// })
	// params := &twilioApi.CreateMessageParams{}
	// params.SetTo(input.To)
	// params.SetFrom(p.phoneFrom)
	// params.SetBody(input.Message)
	// resp, err := client.Api.CreateMessage(params)

	// Mock implementation
	return "twilio_" + uuid.New().String(), nil
}

// MockSMSProvider is a mock SMS provider for testing
type MockSMSProvider struct{}

// NewMockSMSProvider creates a mock SMS provider
func NewMockSMSProvider() *MockSMSProvider {
	return &MockSMSProvider{}
}

// SendSMS mocks sending an SMS
func (p *MockSMSProvider) SendSMS(ctx context.Context, input *SendSMSInput) (string, error) {
	return "mock_sms_" + uuid.New().String(), nil
}

