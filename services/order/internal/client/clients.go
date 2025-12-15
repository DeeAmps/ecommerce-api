// Package client provides gRPC clients for external services
//
// Chapter 23: Order Service
// ==========================
// Service clients for Product, Payment, and Notification services

package client

import (
	"context"
	"log/slog"

	"github.com/shopspring/decimal"
	"github.com/yourusername/go-ecommerce/services/order/internal/service"
)

// ProductClientImpl implements ProductClient
type ProductClientImpl struct {
	address string
	logger  *slog.Logger
}

// NewProductClient creates a new product service client
func NewProductClient(address string, logger *slog.Logger) *ProductClientImpl {
	return &ProductClientImpl{
		address: address,
		logger:  logger,
	}
}

// CheckStock checks stock availability
func (c *ProductClientImpl) CheckStock(ctx context.Context, items []service.StockCheckItem) (bool, error) {
	// In a real implementation, this would make a gRPC call to the Product Service
	// For now, we'll return true to allow the flow to continue
	c.logger.Info("Checking stock", "items_count", len(items), "service_address", c.address)
	return true, nil
}

// ReserveStock reserves stock for an order
func (c *ProductClientImpl) ReserveStock(ctx context.Context, orderID string, items []service.StockCheckItem) (string, error) {
	// In a real implementation, this would make a gRPC call to the Product Service
	c.logger.Info("Reserving stock", "order_id", orderID, "items_count", len(items))
	return "res-" + orderID, nil
}

// ReleaseStock releases reserved stock
func (c *ProductClientImpl) ReleaseStock(ctx context.Context, reservationID string) error {
	// In a real implementation, this would make a gRPC call to the Product Service
	c.logger.Info("Releasing stock", "reservation_id", reservationID)
	return nil
}

// GetProduct gets product details
func (c *ProductClientImpl) GetProduct(ctx context.Context, productID string) (*service.ProductInfo, error) {
	// In a real implementation, this would make a gRPC call to the Product Service
	// For demonstration, return mock data
	return &service.ProductInfo{
		ID:            productID,
		Name:          "Sample Product",
		SKU:           "SKU-" + productID[:8],
		Price:         decimal.NewFromFloat(29.99),
		StockQuantity: 100,
		ImageURL:      "https://example.com/product.jpg",
	}, nil
}

// PaymentClientImpl implements PaymentClient
type PaymentClientImpl struct {
	address string
	logger  *slog.Logger
}

// NewPaymentClient creates a new payment service client
func NewPaymentClient(address string, logger *slog.Logger) *PaymentClientImpl {
	return &PaymentClientImpl{
		address: address,
		logger:  logger,
	}
}

// CreatePaymentIntent creates a payment intent
func (c *PaymentClientImpl) CreatePaymentIntent(ctx context.Context, orderID string, amount decimal.Decimal, currency string) (*service.PaymentIntent, error) {
	// In a real implementation, this would make a gRPC call to the Payment Service
	c.logger.Info("Creating payment intent", "order_id", orderID, "amount", amount.String(), "currency", currency)
	return &service.PaymentIntent{
		ID:           "pi_" + orderID,
		ClientSecret: "pi_" + orderID + "_secret",
		Status:       "requires_payment_method",
	}, nil
}

// CancelPaymentIntent cancels a payment intent
func (c *PaymentClientImpl) CancelPaymentIntent(ctx context.Context, paymentIntentID string) error {
	// In a real implementation, this would make a gRPC call to the Payment Service
	c.logger.Info("Cancelling payment intent", "payment_intent_id", paymentIntentID)
	return nil
}

// NotificationClientImpl implements NotificationClient
type NotificationClientImpl struct {
	address string
	logger  *slog.Logger
}

// NewNotificationClient creates a new notification service client
func NewNotificationClient(address string, logger *slog.Logger) *NotificationClientImpl {
	return &NotificationClientImpl{
		address: address,
		logger:  logger,
	}
}

// SendOrderConfirmation sends an order confirmation notification
func (c *NotificationClientImpl) SendOrderConfirmation(ctx context.Context, userID, orderID string) error {
	// In a real implementation, this would make a gRPC call to the Notification Service
	c.logger.Info("Sending order confirmation", "user_id", userID, "order_id", orderID)
	return nil
}

// SendOrderShipped sends an order shipped notification
func (c *NotificationClientImpl) SendOrderShipped(ctx context.Context, userID, orderID, trackingNumber string) error {
	// In a real implementation, this would make a gRPC call to the Notification Service
	c.logger.Info("Sending order shipped notification", "user_id", userID, "order_id", orderID, "tracking", trackingNumber)
	return nil
}

// SendOrderCancelled sends an order cancelled notification
func (c *NotificationClientImpl) SendOrderCancelled(ctx context.Context, userID, orderID, reason string) error {
	// In a real implementation, this would make a gRPC call to the Notification Service
	c.logger.Info("Sending order cancelled notification", "user_id", userID, "order_id", orderID, "reason", reason)
	return nil
}

