// Package config provides configuration for the Order Service
//
// Chapter 23: Order Service
// ==========================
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

	// Redis
	RedisURL string `mapstructure:"REDIS_URL"`

	// Service URLs (for gRPC clients)
	ProductServiceURL      string `mapstructure:"PRODUCT_SERVICE_URL"`
	PaymentServiceURL      string `mapstructure:"PAYMENT_SERVICE_URL"`
	NotificationServiceURL string `mapstructure:"NOTIFICATION_SERVICE_URL"`

	// RabbitMQ
	RabbitMQURL string `mapstructure:"RABBITMQ_URL"`

	// Service Discovery
	ServiceName string `mapstructure:"SERVICE_NAME"`
	ServiceID   string `mapstructure:"SERVICE_ID"`

	// Tracing
	JaegerEndpoint string `mapstructure:"JAEGER_ENDPOINT"`

	// Feature Flags
	EnableSaga    bool `mapstructure:"ENABLE_SAGA"`
	EnableMetrics bool `mapstructure:"ENABLE_METRICS"`
}

// Load loads configuration from environment
func Load() (*Config, error) {
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./services/order")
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
	viper.SetDefault("GRPC_PORT", 50052)
	viper.SetDefault("HTTP_PORT", 8082)
	viper.SetDefault("SHUTDOWN_TIMEOUT", 30*time.Second)

	viper.SetDefault("DATABASE_URL", "postgres://user:password@localhost:5432/ecommerce_orders?sslmode=disable")
	viper.SetDefault("REDIS_URL", "redis://localhost:6379/1")

	viper.SetDefault("PRODUCT_SERVICE_URL", "localhost:50051")
	viper.SetDefault("PAYMENT_SERVICE_URL", "localhost:50053")
	viper.SetDefault("NOTIFICATION_SERVICE_URL", "localhost:50054")

	viper.SetDefault("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/")

	viper.SetDefault("SERVICE_NAME", "order-service")
	viper.SetDefault("SERVICE_ID", "order-service-1")

	viper.SetDefault("JAEGER_ENDPOINT", "http://localhost:14268/api/traces")

	viper.SetDefault("ENABLE_SAGA", true)
	viper.SetDefault("ENABLE_METRICS", true)
}

