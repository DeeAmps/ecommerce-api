// Package config handles all configuration for the application
// using Viper for configuration management
//
// Chapter 1: Configuration Management
// ===================================
// Configuration is loaded from:
// 1. Environment variables (highest priority)
// 2. .env file
// 3. Default values (lowest priority)

package config

import (
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config holds all configuration for the application
// We use a struct to have type-safe access to configuration values
type Config struct {
	App      AppConfig
	Database DatabaseConfig
	Redis    RedisConfig
	JWT      JWTConfig
	RabbitMQ RabbitMQConfig
	Elastic  ElasticConfig
	SMTP     SMTPConfig
	Stripe   StripeConfig
	Logging  LoggingConfig
	CORS     CORSConfig
	Jaeger   JaegerConfig
}

// AppConfig holds application-level configuration
type AppConfig struct {
	Name    string
	Env     string
	Port    int
	Debug   bool
	Version string
}

// DatabaseConfig holds PostgreSQL connection settings
type DatabaseConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	DBName          string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// RedisConfig holds Redis connection settings
type RedisConfig struct {
	Host     string
	Port     int
	Password string
	DB       int
}

// JWTConfig holds JWT authentication settings
type JWTConfig struct {
	Secret             string
	AccessTokenExpiry  time.Duration
	RefreshTokenExpiry time.Duration
	Issuer             string
}

// RabbitMQConfig holds RabbitMQ connection settings
type RabbitMQConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	VHost    string
}

// ElasticConfig holds Elasticsearch connection settings
type ElasticConfig struct {
	URL         string
	IndexPrefix string
}

// SMTPConfig holds email server settings
type SMTPConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	From     string
}

// StripeConfig holds Stripe payment settings
type StripeConfig struct {
	SecretKey      string
	PublishableKey string
	WebhookSecret  string
}

// LoggingConfig holds logging settings
type LoggingConfig struct {
	Level  string
	Format string
}

// CORSConfig holds CORS settings
type CORSConfig struct {
	AllowedOrigins []string
	AllowedMethods []string
	AllowedHeaders []string
}

// JaegerConfig holds distributed tracing settings
type JaegerConfig struct {
	AgentHost   string
	AgentPort   int
	ServiceName string
}

// Load reads configuration from environment variables and .env file
func Load() (*Config, error) {
	// ====================
	// STEP 1: Setup Viper
	// ====================

	// Tell Viper to look for .env file
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AddConfigPath(".")
	viper.AddConfigPath("..")

	// Read the config file (if it exists)
	// We don't return an error if the file doesn't exist
	// because we can use environment variables
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			// Only return error if it's not a "file not found" error
			return nil, err
		}
	}

	// ====================
	// STEP 2: Bind Environment Variables
	// ====================

	// Enable reading from environment variables
	viper.AutomaticEnv()

	// Replace dots with underscores in env var names
	// e.g., "database.host" becomes "DATABASE_HOST"
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// ====================
	// STEP 3: Set Default Values
	// ====================
	setDefaults()

	// ====================
	// STEP 4: Build Config Struct
	// ====================
	cfg := &Config{
		App: AppConfig{
			Name:    viper.GetString("APP_NAME"),
			Env:     viper.GetString("APP_ENV"),
			Port:    viper.GetInt("APP_PORT"),
			Debug:   viper.GetBool("APP_DEBUG"),
			Version: viper.GetString("APP_VERSION"),
		},
		Database: DatabaseConfig{
			Host:            viper.GetString("DB_HOST"),
			Port:            viper.GetInt("DB_PORT"),
			User:            viper.GetString("DB_USER"),
			Password:        viper.GetString("DB_PASSWORD"),
			DBName:          viper.GetString("DB_NAME"),
			SSLMode:         viper.GetString("DB_SSLMODE"),
			MaxOpenConns:    viper.GetInt("DB_MAX_OPEN_CONNS"),
			MaxIdleConns:    viper.GetInt("DB_MAX_IDLE_CONNS"),
			ConnMaxLifetime: viper.GetDuration("DB_CONN_MAX_LIFETIME"),
		},
		Redis: RedisConfig{
			Host:     viper.GetString("REDIS_HOST"),
			Port:     viper.GetInt("REDIS_PORT"),
			Password: viper.GetString("REDIS_PASSWORD"),
			DB:       viper.GetInt("REDIS_DB"),
		},
		JWT: JWTConfig{
			Secret:             viper.GetString("JWT_SECRET"),
			AccessTokenExpiry:  viper.GetDuration("JWT_ACCESS_TOKEN_EXPIRY"),
			RefreshTokenExpiry: viper.GetDuration("JWT_REFRESH_TOKEN_EXPIRY"),
			Issuer:             viper.GetString("JWT_ISSUER"),
		},
		RabbitMQ: RabbitMQConfig{
			Host:     viper.GetString("RABBITMQ_HOST"),
			Port:     viper.GetInt("RABBITMQ_PORT"),
			User:     viper.GetString("RABBITMQ_USER"),
			Password: viper.GetString("RABBITMQ_PASSWORD"),
			VHost:    viper.GetString("RABBITMQ_VHOST"),
		},
		Elastic: ElasticConfig{
			URL:         viper.GetString("ELASTICSEARCH_URL"),
			IndexPrefix: viper.GetString("ELASTICSEARCH_INDEX_PREFIX"),
		},
		SMTP: SMTPConfig{
			Host:     viper.GetString("SMTP_HOST"),
			Port:     viper.GetInt("SMTP_PORT"),
			User:     viper.GetString("SMTP_USER"),
			Password: viper.GetString("SMTP_PASSWORD"),
			From:     viper.GetString("SMTP_FROM"),
		},
		Stripe: StripeConfig{
			SecretKey:      viper.GetString("STRIPE_SECRET_KEY"),
			PublishableKey: viper.GetString("STRIPE_PUBLISHABLE_KEY"),
			WebhookSecret:  viper.GetString("STRIPE_WEBHOOK_SECRET"),
		},
		Logging: LoggingConfig{
			Level:  viper.GetString("LOG_LEVEL"),
			Format: viper.GetString("LOG_FORMAT"),
		},
		CORS: CORSConfig{
			AllowedOrigins: strings.Split(viper.GetString("CORS_ALLOWED_ORIGINS"), ","),
			AllowedMethods: strings.Split(viper.GetString("CORS_ALLOWED_METHODS"), ","),
			AllowedHeaders: strings.Split(viper.GetString("CORS_ALLOWED_HEADERS"), ","),
		},
		Jaeger: JaegerConfig{
			AgentHost:   viper.GetString("JAEGER_AGENT_HOST"),
			AgentPort:   viper.GetInt("JAEGER_AGENT_PORT"),
			ServiceName: viper.GetString("JAEGER_SERVICE_NAME"),
		},
	}

	return cfg, nil
}

// setDefaults sets default values for all configuration options
func setDefaults() {
	// Application defaults
	viper.SetDefault("APP_NAME", "go-ecommerce")
	viper.SetDefault("APP_ENV", "development")
	viper.SetDefault("APP_PORT", 8080)
	viper.SetDefault("APP_DEBUG", true)
	viper.SetDefault("APP_VERSION", "1.0.0")

	// Database defaults
	viper.SetDefault("DB_HOST", "localhost")
	viper.SetDefault("DB_PORT", 5432)
	viper.SetDefault("DB_USER", "postgres")
	viper.SetDefault("DB_PASSWORD", "postgres")
	viper.SetDefault("DB_NAME", "ecommerce")
	viper.SetDefault("DB_SSLMODE", "disable")
	viper.SetDefault("DB_MAX_OPEN_CONNS", 25)
	viper.SetDefault("DB_MAX_IDLE_CONNS", 10)
	viper.SetDefault("DB_CONN_MAX_LIFETIME", "5m")

	// Redis defaults
	viper.SetDefault("REDIS_HOST", "localhost")
	viper.SetDefault("REDIS_PORT", 6379)
	viper.SetDefault("REDIS_PASSWORD", "")
	viper.SetDefault("REDIS_DB", 0)

	// JWT defaults
	viper.SetDefault("JWT_SECRET", "change-this-secret-in-production")
	viper.SetDefault("JWT_ACCESS_TOKEN_EXPIRY", "15m")
	viper.SetDefault("JWT_REFRESH_TOKEN_EXPIRY", "168h") // 7 days
	viper.SetDefault("JWT_ISSUER", "go-ecommerce")

	// RabbitMQ defaults
	viper.SetDefault("RABBITMQ_HOST", "localhost")
	viper.SetDefault("RABBITMQ_PORT", 5672)
	viper.SetDefault("RABBITMQ_USER", "admin")
	viper.SetDefault("RABBITMQ_PASSWORD", "admin")
	viper.SetDefault("RABBITMQ_VHOST", "/")

	// Elasticsearch defaults
	viper.SetDefault("ELASTICSEARCH_URL", "http://localhost:9200")
	viper.SetDefault("ELASTICSEARCH_INDEX_PREFIX", "ecommerce")

	// SMTP defaults
	viper.SetDefault("SMTP_HOST", "localhost")
	viper.SetDefault("SMTP_PORT", 1025)
	viper.SetDefault("SMTP_USER", "")
	viper.SetDefault("SMTP_PASSWORD", "")
	viper.SetDefault("SMTP_FROM", "noreply@go-ecommerce.local")

	// Stripe defaults
	viper.SetDefault("STRIPE_SECRET_KEY", "")
	viper.SetDefault("STRIPE_PUBLISHABLE_KEY", "")
	viper.SetDefault("STRIPE_WEBHOOK_SECRET", "")

	// Logging defaults
	viper.SetDefault("LOG_LEVEL", "debug")
	viper.SetDefault("LOG_FORMAT", "console")

	// CORS defaults
	viper.SetDefault("CORS_ALLOWED_ORIGINS", "http://localhost:3000")
	viper.SetDefault("CORS_ALLOWED_METHODS", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
	viper.SetDefault("CORS_ALLOWED_HEADERS", "Accept,Authorization,Content-Type,X-Request-ID")

	// Jaeger defaults
	viper.SetDefault("JAEGER_AGENT_HOST", "localhost")
	viper.SetDefault("JAEGER_AGENT_PORT", 6831)
	viper.SetDefault("JAEGER_SERVICE_NAME", "go-ecommerce")
}

// DSN returns the PostgreSQL connection string
func (d *DatabaseConfig) DSN() string {
	return "host=" + d.Host +
		" port=" + string(rune(d.Port)) +
		" user=" + d.User +
		" password=" + d.Password +
		" dbname=" + d.DBName +
		" sslmode=" + d.SSLMode
}

// ConnectionString returns a formatted PostgreSQL connection URL
func (d *DatabaseConfig) ConnectionString() string {
	return "postgres://" + d.User + ":" + d.Password +
		"@" + d.Host + ":" + string(rune(d.Port)) +
		"/" + d.DBName + "?sslmode=" + d.SSLMode
}

// IsDevelopment returns true if running in development mode
func (a *AppConfig) IsDevelopment() bool {
	return a.Env == "development" || a.Env == "dev"
}

// IsProduction returns true if running in production mode
func (a *AppConfig) IsProduction() bool {
	return a.Env == "production" || a.Env == "prod"
}

