// Package config provides configuration for the Product Service
//
// Chapter 22: Product Service
// ============================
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

	// Elasticsearch
	ElasticsearchURL string `mapstructure:"ELASTICSEARCH_URL"`
	ElasticsearchIdx string `mapstructure:"ELASTICSEARCH_INDEX"`

	// Service Discovery
	ServiceName    string `mapstructure:"SERVICE_NAME"`
	ServiceID      string `mapstructure:"SERVICE_ID"`
	RegistryURL    string `mapstructure:"REGISTRY_URL"`
	HealthCheckURL string `mapstructure:"HEALTH_CHECK_URL"`

	// RabbitMQ
	RabbitMQURL string `mapstructure:"RABBITMQ_URL"`

	// Tracing
	JaegerEndpoint string `mapstructure:"JAEGER_ENDPOINT"`

	// Feature Flags
	EnableCache   bool `mapstructure:"ENABLE_CACHE"`
	EnableSearch  bool `mapstructure:"ENABLE_SEARCH"`
	EnableMetrics bool `mapstructure:"ENABLE_METRICS"`
}

// Load loads configuration from environment
func Load() (*Config, error) {
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./services/product")
	viper.AutomaticEnv()

	// Set defaults
	setDefaults()

	// Try to read config file (ignore error if not found)
	_ = viper.ReadInConfig()

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func setDefaults() {
	viper.SetDefault("GRPC_PORT", 50051)
	viper.SetDefault("HTTP_PORT", 8081)
	viper.SetDefault("SHUTDOWN_TIMEOUT", 30*time.Second)

	viper.SetDefault("DATABASE_URL", "postgres://user:password@localhost:5432/ecommerce_products?sslmode=disable")
	viper.SetDefault("REDIS_URL", "redis://localhost:6379/0")
	viper.SetDefault("ELASTICSEARCH_URL", "http://localhost:9200")
	viper.SetDefault("ELASTICSEARCH_INDEX", "products")

	viper.SetDefault("SERVICE_NAME", "product-service")
	viper.SetDefault("SERVICE_ID", "product-service-1")
	viper.SetDefault("REGISTRY_URL", "")
	viper.SetDefault("HEALTH_CHECK_URL", "")

	viper.SetDefault("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/")
	viper.SetDefault("JAEGER_ENDPOINT", "http://localhost:14268/api/traces")

	viper.SetDefault("ENABLE_CACHE", true)
	viper.SetDefault("ENABLE_SEARCH", true)
	viper.SetDefault("ENABLE_METRICS", true)
}

