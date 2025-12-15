// Package observability - Business Metrics
//
// Chapter 29: Production Monitoring
// ==================================
// Business-specific metrics for e-commerce platform

package observability

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// BusinessMetrics holds all business-specific metrics
type BusinessMetrics struct {
	// Order metrics
	OrdersCreated     *prometheus.CounterVec
	OrdersFailed      *prometheus.CounterVec
	OrderValue        *prometheus.CounterVec
	OrderProcessTime  *prometheus.HistogramVec

	// Payment metrics
	PaymentsTotal          *prometheus.CounterVec
	PaymentsFailed         *prometheus.CounterVec
	PaymentProcessDuration *prometheus.HistogramVec
	PaymentAmount          *prometheus.CounterVec

	// Cart metrics
	CartsCreated    prometheus.Counter
	CartsAbandoned  prometheus.Counter
	CartsConverted  prometheus.Counter
	CartValue       prometheus.Histogram
	CartItemCount   prometheus.Histogram

	// User metrics
	UserRegistrations *prometheus.CounterVec
	UserLogins        *prometheus.CounterVec
	UserLoginFailures *prometheus.CounterVec

	// Product metrics
	ProductViews    *prometheus.CounterVec
	ProductSearches *prometheus.CounterVec
	SearchLatency   *prometheus.HistogramVec

	// Notification metrics
	NotificationsSent   *prometheus.CounterVec
	NotificationsFailed *prometheus.CounterVec

	// Inventory metrics
	InventoryLow      *prometheus.GaugeVec
	InventoryOutStock *prometheus.GaugeVec
}

// NewBusinessMetrics creates business metrics instance
func NewBusinessMetrics(namespace string) *BusinessMetrics {
	return &BusinessMetrics{
		// Order metrics
		OrdersCreated: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "orders_total",
				Help:      "Total number of orders created",
			},
			[]string{"status"},
		),
		OrdersFailed: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "orders_failed_total",
				Help:      "Total number of failed orders",
			},
			[]string{"reason"},
		),
		OrderValue: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "order_value_total",
				Help:      "Total value of orders in cents",
			},
			[]string{"currency"},
		),
		OrderProcessTime: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Namespace: namespace,
				Name:      "order_processing_duration_seconds",
				Help:      "Time taken to process an order",
				Buckets:   []float64{0.1, 0.5, 1, 2, 5, 10, 30, 60},
			},
			[]string{"status"},
		),

		// Payment metrics
		PaymentsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "payments_total",
				Help:      "Total number of payment attempts",
			},
			[]string{"provider", "status"},
		),
		PaymentsFailed: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "payments_failed_total",
				Help:      "Total number of failed payments",
			},
			[]string{"provider", "error_type"},
		),
		PaymentProcessDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Namespace: namespace,
				Name:      "payment_processing_duration_seconds",
				Help:      "Time taken to process a payment",
				Buckets:   []float64{0.1, 0.5, 1, 2, 5, 10, 30},
			},
			[]string{"provider"},
		),
		PaymentAmount: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "payment_amount_total",
				Help:      "Total payment amount processed in cents",
			},
			[]string{"provider", "currency"},
		),

		// Cart metrics
		CartsCreated: promauto.NewCounter(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "cart_created_total",
				Help:      "Total number of carts created",
			},
		),
		CartsAbandoned: promauto.NewCounter(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "cart_abandoned_total",
				Help:      "Total number of abandoned carts",
			},
		),
		CartsConverted: promauto.NewCounter(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "cart_converted_total",
				Help:      "Total number of carts converted to orders",
			},
		),
		CartValue: promauto.NewHistogram(
			prometheus.HistogramOpts{
				Namespace: namespace,
				Name:      "cart_value_cents",
				Help:      "Distribution of cart values in cents",
				Buckets:   []float64{1000, 5000, 10000, 25000, 50000, 100000, 250000, 500000},
			},
		),
		CartItemCount: promauto.NewHistogram(
			prometheus.HistogramOpts{
				Namespace: namespace,
				Name:      "cart_item_count",
				Help:      "Distribution of items per cart",
				Buckets:   []float64{1, 2, 3, 5, 10, 20, 50},
			},
		),

		// User metrics
		UserRegistrations: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "user_registrations_total",
				Help:      "Total number of user registrations",
			},
			[]string{"source"},
		),
		UserLogins: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "user_logins_total",
				Help:      "Total number of successful logins",
			},
			[]string{"method"},
		),
		UserLoginFailures: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "user_login_failures_total",
				Help:      "Total number of failed login attempts",
			},
			[]string{"reason"},
		),

		// Product metrics
		ProductViews: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "product_views_total",
				Help:      "Total number of product views",
			},
			[]string{"category"},
		),
		ProductSearches: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "product_searches_total",
				Help:      "Total number of product searches",
			},
			[]string{"has_results"},
		),
		SearchLatency: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Namespace: namespace,
				Name:      "search_latency_seconds",
				Help:      "Search query latency",
				Buckets:   []float64{0.01, 0.05, 0.1, 0.25, 0.5, 1, 2.5},
			},
			[]string{"index"},
		),

		// Notification metrics
		NotificationsSent: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "notifications_sent_total",
				Help:      "Total number of notifications sent",
			},
			[]string{"type", "channel"},
		),
		NotificationsFailed: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "notifications_failed_total",
				Help:      "Total number of failed notifications",
			},
			[]string{"type", "channel", "reason"},
		),

		// Inventory metrics
		InventoryLow: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Namespace: namespace,
				Name:      "inventory_low_stock_products",
				Help:      "Number of products with low stock",
			},
			[]string{"category"},
		),
		InventoryOutStock: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Namespace: namespace,
				Name:      "inventory_out_of_stock_products",
				Help:      "Number of out-of-stock products",
			},
			[]string{"category"},
		),
	}
}

// ============================================================
// ORDER RECORDING METHODS
// ============================================================

// RecordOrderCreated records a new order
func (m *BusinessMetrics) RecordOrderCreated(status string, valueCents int64, currency string, processingTime time.Duration) {
	m.OrdersCreated.WithLabelValues(status).Inc()
	m.OrderValue.WithLabelValues(currency).Add(float64(valueCents))
	m.OrderProcessTime.WithLabelValues(status).Observe(processingTime.Seconds())
}

// RecordOrderFailed records a failed order
func (m *BusinessMetrics) RecordOrderFailed(reason string) {
	m.OrdersFailed.WithLabelValues(reason).Inc()
}

// ============================================================
// PAYMENT RECORDING METHODS
// ============================================================

// RecordPayment records a payment attempt
func (m *BusinessMetrics) RecordPayment(provider, status string, amountCents int64, currency string, duration time.Duration) {
	m.PaymentsTotal.WithLabelValues(provider, status).Inc()
	m.PaymentAmount.WithLabelValues(provider, currency).Add(float64(amountCents))
	m.PaymentProcessDuration.WithLabelValues(provider).Observe(duration.Seconds())
}

// RecordPaymentFailure records a payment failure
func (m *BusinessMetrics) RecordPaymentFailure(provider, errorType string) {
	m.PaymentsFailed.WithLabelValues(provider, errorType).Inc()
}

// ============================================================
// CART RECORDING METHODS
// ============================================================

// RecordCartCreated records a new cart
func (m *BusinessMetrics) RecordCartCreated() {
	m.CartsCreated.Inc()
}

// RecordCartAbandoned records an abandoned cart
func (m *BusinessMetrics) RecordCartAbandoned(valueCents float64, itemCount int) {
	m.CartsAbandoned.Inc()
	m.CartValue.Observe(valueCents)
	m.CartItemCount.Observe(float64(itemCount))
}

// RecordCartConverted records a cart converted to order
func (m *BusinessMetrics) RecordCartConverted(valueCents float64, itemCount int) {
	m.CartsConverted.Inc()
	m.CartValue.Observe(valueCents)
	m.CartItemCount.Observe(float64(itemCount))
}

// ============================================================
// USER RECORDING METHODS
// ============================================================

// RecordUserRegistration records a user registration
func (m *BusinessMetrics) RecordUserRegistration(source string) {
	m.UserRegistrations.WithLabelValues(source).Inc()
}

// RecordUserLogin records a successful login
func (m *BusinessMetrics) RecordUserLogin(method string) {
	m.UserLogins.WithLabelValues(method).Inc()
}

// RecordUserLoginFailure records a failed login
func (m *BusinessMetrics) RecordUserLoginFailure(reason string) {
	m.UserLoginFailures.WithLabelValues(reason).Inc()
}

// ============================================================
// PRODUCT RECORDING METHODS
// ============================================================

// RecordProductView records a product view
func (m *BusinessMetrics) RecordProductView(category string) {
	m.ProductViews.WithLabelValues(category).Inc()
}

// RecordProductSearch records a product search
func (m *BusinessMetrics) RecordProductSearch(hasResults bool, latency time.Duration, index string) {
	resultLabel := "false"
	if hasResults {
		resultLabel = "true"
	}
	m.ProductSearches.WithLabelValues(resultLabel).Inc()
	m.SearchLatency.WithLabelValues(index).Observe(latency.Seconds())
}

// ============================================================
// NOTIFICATION RECORDING METHODS
// ============================================================

// RecordNotificationSent records a sent notification
func (m *BusinessMetrics) RecordNotificationSent(notificationType, channel string) {
	m.NotificationsSent.WithLabelValues(notificationType, channel).Inc()
}

// RecordNotificationFailed records a failed notification
func (m *BusinessMetrics) RecordNotificationFailed(notificationType, channel, reason string) {
	m.NotificationsFailed.WithLabelValues(notificationType, channel, reason).Inc()
}

// ============================================================
// INVENTORY METHODS
// ============================================================

// UpdateInventoryLow updates low stock count
func (m *BusinessMetrics) UpdateInventoryLow(category string, count int) {
	m.InventoryLow.WithLabelValues(category).Set(float64(count))
}

// UpdateInventoryOutOfStock updates out of stock count
func (m *BusinessMetrics) UpdateInventoryOutOfStock(category string, count int) {
	m.InventoryOutStock.WithLabelValues(category).Set(float64(count))
}

// ============================================================
// SLI HELPERS
// ============================================================

// SLIMetrics provides Service Level Indicator calculations
type SLIMetrics struct {
	// Availability SLI
	AvailabilityErrors *prometheus.CounterVec
	AvailabilityTotal  *prometheus.CounterVec

	// Latency SLI
	LatencyBucket *prometheus.HistogramVec

	// Error Budget
	ErrorBudgetRemaining *prometheus.GaugeVec
}

// NewSLIMetrics creates SLI metrics
func NewSLIMetrics(namespace string) *SLIMetrics {
	return &SLIMetrics{
		AvailabilityErrors: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Subsystem: "sli",
				Name:      "availability_errors_total",
				Help:      "Total number of errors for availability SLI",
			},
			[]string{"service"},
		),
		AvailabilityTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Subsystem: "sli",
				Name:      "availability_requests_total",
				Help:      "Total number of requests for availability SLI",
			},
			[]string{"service"},
		),
		LatencyBucket: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Namespace: namespace,
				Subsystem: "sli",
				Name:      "latency_seconds",
				Help:      "Request latency for SLI calculation",
				Buckets:   []float64{0.1, 0.25, 0.5, 1.0, 2.5, 5.0, 10.0},
			},
			[]string{"service"},
		),
		ErrorBudgetRemaining: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Namespace: namespace,
				Subsystem: "sli",
				Name:      "error_budget_remaining_ratio",
				Help:      "Remaining error budget as a ratio (1.0 = 100%)",
			},
			[]string{"service", "slo"},
		),
	}
}

// RecordRequest records a request for SLI calculation
func (s *SLIMetrics) RecordRequest(service string, isError bool, latency time.Duration) {
	s.AvailabilityTotal.WithLabelValues(service).Inc()
	if isError {
		s.AvailabilityErrors.WithLabelValues(service).Inc()
	}
	s.LatencyBucket.WithLabelValues(service).Observe(latency.Seconds())
}

// UpdateErrorBudget updates the remaining error budget
func (s *SLIMetrics) UpdateErrorBudget(service, slo string, remaining float64) {
	s.ErrorBudgetRemaining.WithLabelValues(service, slo).Set(remaining)
}

