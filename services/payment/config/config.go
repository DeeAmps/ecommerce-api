// Package config provides configuration for the Payment Service
//
// Chapter 24: Payment Service
// ============================
// Service configuration with security considerations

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

	// Redis (for idempotency keys)
	RedisURL string `mapstructure:"REDIS_URL"`

	// Payment Providers
	StripeSecretKey      string `mapstructure:"STRIPE_SECRET_KEY"`
	StripeWebhookSecret  string `mapstructure:"STRIPE_WEBHOOK_SECRET"`
	StripePublishableKey string `mapstructure:"STRIPE_PUBLISHABLE_KEY"`

	// Alternative providers (for fallback)
	PayPalClientID     string `mapstructure:"PAYPAL_CLIENT_ID"`
	PayPalClientSecret string `mapstructure:"PAYPAL_CLIENT_SECRET"`
	PayPalMode         string `mapstructure:"PAYPAL_MODE"` // sandbox or live

	// Service Discovery
	ServiceName string `mapstructure:"SERVICE_NAME"`
	ServiceID   string `mapstructure:"SERVICE_ID"`

	// RabbitMQ (for async payment events)
	RabbitMQURL string `mapstructure:"RABBITMQ_URL"`

	// Security
	EncryptionKey string `mapstructure:"ENCRYPTION_KEY"` // For PCI compliance - encrypt sensitive data

	// Feature Flags
	EnableStripe  bool `mapstructure:"ENABLE_STRIPE"`
	EnablePayPal  bool `mapstructure:"ENABLE_PAYPAL"`
	EnableMetrics bool `mapstructure:"ENABLE_METRICS"`
}

// Load loads configuration from environment
func Load() (*Config, error) {
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./services/payment")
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
	viper.SetDefault("GRPC_PORT", 50053)
	viper.SetDefault("HTTP_PORT", 8083)
	viper.SetDefault("SHUTDOWN_TIMEOUT", 30*time.Second)

	viper.SetDefault("DATABASE_URL", "postgres://user:password@localhost:5432/ecommerce_payments?sslmode=disable")
	viper.SetDefault("REDIS_URL", "redis://localhost:6379/2")

	viper.SetDefault("STRIPE_SECRET_KEY", "")
	viper.SetDefault("STRIPE_WEBHOOK_SECRET", "")
	viper.SetDefault("STRIPE_PUBLISHABLE_KEY", "")

	viper.SetDefault("PAYPAL_CLIENT_ID", "")
	viper.SetDefault("PAYPAL_CLIENT_SECRET", "")
	viper.SetDefault("PAYPAL_MODE", "sandbox")

	viper.SetDefault("SERVICE_NAME", "payment-service")
	viper.SetDefault("SERVICE_ID", "payment-service-1")

	viper.SetDefault("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/")

	viper.SetDefault("ENCRYPTION_KEY", "")

	viper.SetDefault("ENABLE_STRIPE", true)
	viper.SetDefault("ENABLE_PAYPAL", false)
	viper.SetDefault("ENABLE_METRICS", true)
}

