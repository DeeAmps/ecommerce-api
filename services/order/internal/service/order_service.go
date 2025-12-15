// Package service provides business logic for the Order Service
//
// Chapter 23: Order Service
// ==========================
// Order service with saga pattern support

package service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/shopspring/decimal"
	"github.com/yourusername/go-ecommerce/services/order/internal/repository"
)

// ProductClient defines the interface for Product Service client
type ProductClient interface {
	CheckStock(ctx context.Context, items []StockCheckItem) (bool, error)
	ReserveStock(ctx context.Context, orderID string, items []StockCheckItem) (string, error)
	ReleaseStock(ctx context.Context, reservationID string) error
	GetProduct(ctx context.Context, productID string) (*ProductInfo, error)
}

// PaymentClient defines the interface for Payment Service client
type PaymentClient interface {
	CreatePaymentIntent(ctx context.Context, orderID string, amount decimal.Decimal, currency string) (*PaymentIntent, error)
	CancelPaymentIntent(ctx context.Context, paymentIntentID string) error
}

// NotificationClient defines the interface for Notification Service client
type NotificationClient interface {
	SendOrderConfirmation(ctx context.Context, userID, orderID string) error
	SendOrderShipped(ctx context.Context, userID, orderID, trackingNumber string) error
	SendOrderCancelled(ctx context.Context, userID, orderID, reason string) error
}

// StockCheckItem represents an item for stock checking
type StockCheckItem struct {
	ProductID string
	Quantity  int
}

// ProductInfo represents product information from Product Service
type ProductInfo struct {
	ID            string
	Name          string
	SKU           string
	Price         decimal.Decimal
	StockQuantity int
	ImageURL      string
}

// PaymentIntent represents a payment intent
type PaymentIntent struct {
	ID           string
	ClientSecret string
	Status       string
}

// OrderService provides order business logic
type OrderService struct {
	repo               repository.OrderRepository
	productClient      ProductClient
	paymentClient      PaymentClient
	notificationClient NotificationClient
	logger             *slog.Logger
}

// NewOrderService creates a new order service
func NewOrderService(
	repo repository.OrderRepository,
	productClient ProductClient,
	paymentClient PaymentClient,
	notificationClient NotificationClient,
	logger *slog.Logger,
) *OrderService {
	return &OrderService{
		repo:               repo,
		productClient:      productClient,
		paymentClient:      paymentClient,
		notificationClient: notificationClient,
		logger:             logger,
	}
}

// CreateOrderInput represents input for creating an order
type CreateOrderInput struct {
	UserID          string
	Items           []CreateOrderItem
	ShippingAddress repository.Address
	BillingAddress  repository.Address
	Notes           string
}

// CreateOrderItem represents an item in the order creation request
type CreateOrderItem struct {
	ProductID string
	Quantity  int
}

// CreateOrderResult represents the result of order creation
type CreateOrderResult struct {
	Order        *repository.Order
	ClientSecret string // For payment processing
}

// CreateOrder creates a new order using the saga pattern
func (s *OrderService) CreateOrder(ctx context.Context, input *CreateOrderInput) (*CreateOrderResult, error) {
	s.logger.Info("Creating order", "user_id", input.UserID, "items_count", len(input.Items))

	// Step 1: Validate input
	if err := s.validateOrderInput(input); err != nil {
		return nil, err
	}

	// Step 2: Check stock availability
	stockItems := make([]StockCheckItem, len(input.Items))
	for i, item := range input.Items {
		stockItems[i] = StockCheckItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
		}
	}

	available, err := s.productClient.CheckStock(ctx, stockItems)
	if err != nil {
		s.logger.Error("Failed to check stock", "error", err)
		return nil, fmt.Errorf("failed to check stock: %w", err)
	}
	if !available {
		return nil, fmt.Errorf("insufficient stock for one or more items")
	}

	// Step 3: Get product details and calculate totals
	orderItems := make([]repository.OrderItem, len(input.Items))
	subtotal := decimal.Zero

	for i, item := range input.Items {
		product, err := s.productClient.GetProduct(ctx, item.ProductID)
		if err != nil {
			return nil, fmt.Errorf("failed to get product %s: %w", item.ProductID, err)
		}

		itemTotal := product.Price.Mul(decimal.NewFromInt(int64(item.Quantity)))
		subtotal = subtotal.Add(itemTotal)

		orderItems[i] = repository.OrderItem{
			ProductID:   product.ID,
			ProductName: product.Name,
			SKU:         product.SKU,
			Quantity:    item.Quantity,
			UnitPrice:   product.Price,
			Total:       itemTotal,
			ImageURL:    product.ImageURL,
		}
	}

	// Calculate tax and shipping
	taxRate := decimal.NewFromFloat(0.08) // 8% tax
	tax := subtotal.Mul(taxRate).Round(2)
	shippingCost := s.calculateShipping(subtotal)
	total := subtotal.Add(tax).Add(shippingCost)

	// Step 4: Create order record
	order := &repository.Order{
		UserID:          input.UserID,
		Items:           orderItems,
		ShippingAddress: input.ShippingAddress,
		BillingAddress:  input.BillingAddress,
		Subtotal:        subtotal,
		Tax:             tax,
		ShippingCost:    shippingCost,
		Discount:        decimal.Zero,
		Total:           total,
		Status:          repository.OrderStatusPending,
		PaymentStatus:   repository.PaymentStatusPending,
		Notes:           input.Notes,
	}

	if err := s.repo.Create(ctx, order); err != nil {
		s.logger.Error("Failed to create order", "error", err)
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	// Step 5: Reserve stock (part of saga)
	reservationID, err := s.productClient.ReserveStock(ctx, order.ID, stockItems)
	if err != nil {
		// Compensate: Delete the order
		s.logger.Error("Failed to reserve stock, rolling back order", "error", err, "order_id", order.ID)
		s.repo.UpdateStatus(ctx, order.ID, repository.OrderStatusCancelled)
		return nil, fmt.Errorf("failed to reserve stock: %w", err)
	}

	s.logger.Info("Stock reserved", "reservation_id", reservationID, "order_id", order.ID)

	// Step 6: Create payment intent (part of saga)
	paymentIntent, err := s.paymentClient.CreatePaymentIntent(ctx, order.ID, total, "usd")
	if err != nil {
		// Compensate: Release stock reservation
		s.logger.Error("Failed to create payment intent, releasing stock", "error", err, "order_id", order.ID)
		s.productClient.ReleaseStock(ctx, reservationID)
		s.repo.UpdateStatus(ctx, order.ID, repository.OrderStatusCancelled)
		return nil, fmt.Errorf("failed to create payment intent: %w", err)
	}

	// Update order with payment intent
	if err := s.repo.UpdatePaymentStatus(ctx, order.ID, repository.PaymentStatusPending, paymentIntent.ID); err != nil {
		s.logger.Error("Failed to update payment intent ID", "error", err)
	}

	s.logger.Info("Order created successfully",
		"order_id", order.ID,
		"order_number", order.OrderNumber,
		"total", total.String(),
	)

	return &CreateOrderResult{
		Order:        order,
		ClientSecret: paymentIntent.ClientSecret,
	}, nil
}

// GetOrder retrieves an order by ID
func (s *OrderService) GetOrder(ctx context.Context, id string) (*repository.Order, error) {
	order, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get order: %w", err)
	}
	if order == nil {
		return nil, fmt.Errorf("order not found")
	}
	return order, nil
}

// GetOrderByNumber retrieves an order by order number
func (s *OrderService) GetOrderByNumber(ctx context.Context, orderNumber string) (*repository.Order, error) {
	order, err := s.repo.GetByOrderNumber(ctx, orderNumber)
	if err != nil {
		return nil, fmt.Errorf("failed to get order: %w", err)
	}
	if order == nil {
		return nil, fmt.Errorf("order not found")
	}
	return order, nil
}

// ListOrders lists orders with filters
func (s *OrderService) ListOrders(ctx context.Context, filter *repository.OrderFilter) ([]*repository.Order, int, error) {
	return s.repo.List(ctx, filter)
}

// ListUserOrders lists orders for a specific user
func (s *OrderService) ListUserOrders(ctx context.Context, userID string, filter *repository.OrderFilter) ([]*repository.Order, int, error) {
	return s.repo.ListByUser(ctx, userID, filter)
}

// UpdateOrderStatus updates order status
func (s *OrderService) UpdateOrderStatus(ctx context.Context, orderID, status string) (*repository.Order, error) {
	order, err := s.repo.GetByID(ctx, orderID)
	if err != nil || order == nil {
		return nil, fmt.Errorf("order not found")
	}

	// Validate status transition
	if !s.isValidStatusTransition(order.Status, status) {
		return nil, fmt.Errorf("invalid status transition from %s to %s", order.Status, status)
	}

	if err := s.repo.UpdateStatus(ctx, orderID, status); err != nil {
		return nil, fmt.Errorf("failed to update order status: %w", err)
	}

	// Get updated order
	return s.repo.GetByID(ctx, orderID)
}

// ProcessPayment marks an order as paid
func (s *OrderService) ProcessPayment(ctx context.Context, orderID, paymentIntentID string) (*repository.Order, error) {
	order, err := s.repo.GetByID(ctx, orderID)
	if err != nil || order == nil {
		return nil, fmt.Errorf("order not found")
	}

	if order.PaymentStatus == repository.PaymentStatusPaid {
		return order, nil // Already paid
	}

	// Update payment status
	if err := s.repo.UpdatePaymentStatus(ctx, orderID, repository.PaymentStatusPaid, paymentIntentID); err != nil {
		return nil, fmt.Errorf("failed to update payment status: %w", err)
	}

	// Update order status to confirmed
	if err := s.repo.UpdateStatus(ctx, orderID, repository.OrderStatusConfirmed); err != nil {
		s.logger.Error("Failed to update order status", "error", err)
	}

	// Send confirmation notification
	if s.notificationClient != nil {
		go s.notificationClient.SendOrderConfirmation(ctx, order.UserID, orderID)
	}

	s.logger.Info("Payment processed", "order_id", orderID, "payment_intent_id", paymentIntentID)

	return s.repo.GetByID(ctx, orderID)
}

// ShipOrder marks an order as shipped
func (s *OrderService) ShipOrder(ctx context.Context, orderID, trackingNumber, carrier string) (*repository.Order, error) {
	order, err := s.repo.GetByID(ctx, orderID)
	if err != nil || order == nil {
		return nil, fmt.Errorf("order not found")
	}

	if order.Status != repository.OrderStatusConfirmed && order.Status != repository.OrderStatusProcessing {
		return nil, fmt.Errorf("order cannot be shipped in current status: %s", order.Status)
	}

	if err := s.repo.UpdateStatus(ctx, orderID, repository.OrderStatusShipped); err != nil {
		return nil, fmt.Errorf("failed to update order status: %w", err)
	}

	// Send shipping notification
	if s.notificationClient != nil {
		go s.notificationClient.SendOrderShipped(ctx, order.UserID, orderID, trackingNumber)
	}

	s.logger.Info("Order shipped", "order_id", orderID, "tracking_number", trackingNumber)

	return s.repo.GetByID(ctx, orderID)
}

// CancelOrder cancels an order
func (s *OrderService) CancelOrder(ctx context.Context, orderID, reason string) error {
	order, err := s.repo.GetByID(ctx, orderID)
	if err != nil || order == nil {
		return fmt.Errorf("order not found")
	}

	// Check if order can be cancelled
	if order.Status == repository.OrderStatusShipped ||
		order.Status == repository.OrderStatusDelivered ||
		order.Status == repository.OrderStatusCancelled {
		return fmt.Errorf("order cannot be cancelled in current status: %s", order.Status)
	}

	// Cancel payment intent if pending
	if order.PaymentIntentID != "" && order.PaymentStatus == repository.PaymentStatusPending {
		if err := s.paymentClient.CancelPaymentIntent(ctx, order.PaymentIntentID); err != nil {
			s.logger.Error("Failed to cancel payment intent", "error", err)
		}
	}

	// Update order status
	if err := s.repo.UpdateStatus(ctx, orderID, repository.OrderStatusCancelled); err != nil {
		return fmt.Errorf("failed to cancel order: %w", err)
	}

	// Update payment status
	s.repo.UpdatePaymentStatus(ctx, orderID, repository.PaymentStatusCancelled, order.PaymentIntentID)

	// Send cancellation notification
	if s.notificationClient != nil {
		go s.notificationClient.SendOrderCancelled(ctx, order.UserID, orderID, reason)
	}

	s.logger.Info("Order cancelled", "order_id", orderID, "reason", reason)

	return nil
}

// validateOrderInput validates order creation input
func (s *OrderService) validateOrderInput(input *CreateOrderInput) error {
	if input.UserID == "" {
		return fmt.Errorf("user ID is required")
	}
	if len(input.Items) == 0 {
		return fmt.Errorf("at least one item is required")
	}
	for _, item := range input.Items {
		if item.ProductID == "" {
			return fmt.Errorf("product ID is required for all items")
		}
		if item.Quantity < 1 {
			return fmt.Errorf("quantity must be at least 1")
		}
	}
	if input.ShippingAddress.AddressLine1 == "" {
		return fmt.Errorf("shipping address is required")
	}
	return nil
}

// calculateShipping calculates shipping cost
func (s *OrderService) calculateShipping(subtotal decimal.Decimal) decimal.Decimal {
	// Free shipping over $100
	freeShippingThreshold := decimal.NewFromInt(100)
	if subtotal.GreaterThanOrEqual(freeShippingThreshold) {
		return decimal.Zero
	}
	// Flat rate shipping
	return decimal.NewFromFloat(9.99)
}

// isValidStatusTransition checks if a status transition is valid
func (s *OrderService) isValidStatusTransition(current, next string) bool {
	validTransitions := map[string][]string{
		repository.OrderStatusPending:    {repository.OrderStatusConfirmed, repository.OrderStatusCancelled},
		repository.OrderStatusConfirmed:  {repository.OrderStatusProcessing, repository.OrderStatusShipped, repository.OrderStatusCancelled},
		repository.OrderStatusProcessing: {repository.OrderStatusShipped, repository.OrderStatusCancelled},
		repository.OrderStatusShipped:    {repository.OrderStatusDelivered},
		repository.OrderStatusDelivered:  {repository.OrderStatusRefunded},
		repository.OrderStatusCancelled:  {},
		repository.OrderStatusRefunded:   {},
	}

	allowed, ok := validTransitions[current]
	if !ok {
		return false
	}

	for _, status := range allowed {
		if status == next {
			return true
		}
	}

	return false
}

