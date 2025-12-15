// Package config provides configuration for the Notification Service
//
// Chapter 25: Notification Service
// =================================
// Service configuration

package config

import (
	"time"

	"github.com/spf13/viper"
)

// Config holds service configuration
type Config struct {
	// Server settings
	GRPCPort        int           `mapstructure:"GRPC_PORT"`
	HTTPPort        int           `mapstructure:"HTTP_PORT"`
	ShutdownTimeout time.Duration `mapstructure:"SHUTDOWN_TIMEOUT"`

	// Database
	DatabaseURL string `mapstructure:"DATABASE_URL"`

	// Redis (for deduplication and rate limiting)
	RedisURL string `mapstructure:"REDIS_URL"`

	// Email Provider (SendGrid)
	SendGridAPIKey string `mapstructure:"SENDGRID_API_KEY"`
	EmailFrom      string `mapstructure:"EMAIL_FROM"`
	EmailFromName  string `mapstructure:"EMAIL_FROM_NAME"`

	// SMS Provider (Twilio)
	TwilioAccountSID string `mapstructure:"TWILIO_ACCOUNT_SID"`
	TwilioAuthToken  string `mapstructure:"TWILIO_AUTH_TOKEN"`
	TwilioPhoneFrom  string `mapstructure:"TWILIO_PHONE_FROM"`

	// Push Notifications (Firebase)
	FirebaseCredentialsFile string `mapstructure:"FIREBASE_CREDENTIALS_FILE"`

	// RabbitMQ (for async processing)
	RabbitMQURL string `mapstructure:"RABBITMQ_URL"`

	// Service Discovery
	ServiceName string `mapstructure:"SERVICE_NAME"`
	ServiceID   string `mapstructure:"SERVICE_ID"`

	// Rate Limiting
	EmailRateLimit int `mapstructure:"EMAIL_RATE_LIMIT"` // per minute
	SMSRateLimit   int `mapstructure:"SMS_RATE_LIMIT"`   // per minute

	// Feature Flags
	EnableEmail   bool `mapstructure:"ENABLE_EMAIL"`
	EnableSMS     bool `mapstructure:"ENABLE_SMS"`
	EnablePush    bool `mapstructure:"ENABLE_PUSH"`
	EnableMetrics bool `mapstructure:"ENABLE_METRICS"`
}

// Load loads configuration from environment
func Load() (*Config, error) {
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./services/notification")
	viper.AutomaticEnv()

	setDefaults()

	_ = viper.ReadInConfig()

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func setDefaults() {
	viper.SetDefault("GRPC_PORT", 50054)
	viper.SetDefault("HTTP_PORT", 8084)
	viper.SetDefault("SHUTDOWN_TIMEOUT", 30*time.Second)

	viper.SetDefault("DATABASE_URL", "postgres://user:password@localhost:5432/ecommerce_notifications?sslmode=disable")
	viper.SetDefault("REDIS_URL", "redis://localhost:6379/3")

	viper.SetDefault("SENDGRID_API_KEY", "")
	viper.SetDefault("EMAIL_FROM", "noreply@example.com")
	viper.SetDefault("EMAIL_FROM_NAME", "E-Commerce Store")

	viper.SetDefault("TWILIO_ACCOUNT_SID", "")
	viper.SetDefault("TWILIO_AUTH_TOKEN", "")
	viper.SetDefault("TWILIO_PHONE_FROM", "")

	viper.SetDefault("FIREBASE_CREDENTIALS_FILE", "")

	viper.SetDefault("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/")

	viper.SetDefault("SERVICE_NAME", "notification-service")
	viper.SetDefault("SERVICE_ID", "notification-service-1")

	viper.SetDefault("EMAIL_RATE_LIMIT", 100)
	viper.SetDefault("SMS_RATE_LIMIT", 50)

	viper.SetDefault("ENABLE_EMAIL", true)
	viper.SetDefault("ENABLE_SMS", false)
	viper.SetDefault("ENABLE_PUSH", false)
	viper.SetDefault("ENABLE_METRICS", true)
}

