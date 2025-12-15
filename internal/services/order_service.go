// Package services - Order Service
//
// Chapter 8: Order Processing
// ===========================
// Business logic for order management

package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"github.com/yourusername/go-ecommerce/internal/models"
	"github.com/yourusername/go-ecommerce/internal/repository"
)

// Order-related errors
var (
	ErrOrderNotFound       = errors.New("order not found")
	ErrInvalidOrderStatus  = errors.New("invalid order status transition")
	ErrOrderAlreadyPaid    = errors.New("order already paid")
	ErrOrderCannotCancel   = errors.New("order cannot be cancelled")
	ErrAddressNotFound     = errors.New("address not found")
)

// OrderService handles order business logic
type OrderService struct {
	db          *pgxpool.Pool
	orderRepo   *repository.OrderRepository
	cartRepo    *repository.CartRepository
	productRepo *repository.ProductRepository
	addressRepo *repository.AddressRepository
}

// NewOrderService creates a new OrderService
func NewOrderService(
	db *pgxpool.Pool,
	orderRepo *repository.OrderRepository,
	cartRepo *repository.CartRepository,
	productRepo *repository.ProductRepository,
	addressRepo *repository.AddressRepository,
) *OrderService {
	return &OrderService{
		db:          db,
		orderRepo:   orderRepo,
		cartRepo:    cartRepo,
		productRepo: productRepo,
		addressRepo: addressRepo,
	}
}

// CreateFromCart creates an order from a cart
func (s *OrderService) CreateFromCart(ctx context.Context, userID uuid.UUID, req *models.CreateOrderRequest) (*models.Order, error) {
	// Get user's cart
	cart, err := s.cartRepo.GetByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrCartNotFound
		}
		return nil, fmt.Errorf("failed to get cart: %w", err)
	}

	if len(cart.Items) == 0 {
		return nil, ErrCartEmpty
	}

	// Get shipping address
	shippingAddrID, err := uuid.Parse(req.ShippingAddressID)
	if err != nil {
		return nil, fmt.Errorf("invalid shipping address ID: %w", err)
	}
	shippingAddr, err := s.addressRepo.GetByID(ctx, shippingAddrID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrAddressNotFound
		}
		return nil, fmt.Errorf("failed to get shipping address: %w", err)
	}

	// Get billing address
	billingAddrID, err := uuid.Parse(req.BillingAddressID)
	if err != nil {
		return nil, fmt.Errorf("invalid billing address ID: %w", err)
	}
	billingAddr, err := s.addressRepo.GetByID(ctx, billingAddrID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrAddressNotFound
		}
		return nil, fmt.Errorf("failed to get billing address: %w", err)
	}

	// Calculate totals
	var subtotal decimal.Decimal
	for _, item := range cart.Items {
		itemTotal := item.UnitPrice.Mul(decimal.NewFromInt(int64(item.Quantity)))
		subtotal = subtotal.Add(itemTotal)
	}

	// Calculate tax (10%)
	taxRate := decimal.NewFromFloat(0.10)
	taxAmount := subtotal.Mul(taxRate).Round(2)

	// Calculate shipping (free over $100)
	var shippingAmount decimal.Decimal
	threshold := decimal.NewFromInt(100)
	if subtotal.LessThan(threshold) {
		shippingAmount = decimal.NewFromFloat(9.99)
	}

	total := subtotal.Add(taxAmount).Add(shippingAmount)

	// Create order
	order := &models.Order{
		UserID:               userID,
		Status:               models.OrderStatusPending,
		PaymentStatus:        models.PaymentStatusPending,
		Subtotal:             subtotal,
		DiscountAmount:       decimal.Zero,
		TaxAmount:            taxAmount,
		ShippingAmount:       shippingAmount,
		Total:                total,
		Currency:             "USD",
		ShippingFirstName:    shippingAddr.FirstName,
		ShippingLastName:     shippingAddr.LastName,
		ShippingCompany:      shippingAddr.Company,
		ShippingAddressLine1: shippingAddr.AddressLine1,
		ShippingAddressLine2: shippingAddr.AddressLine2,
		ShippingCity:         shippingAddr.City,
		ShippingState:        shippingAddr.State,
		ShippingPostalCode:   shippingAddr.PostalCode,
		ShippingCountry:      shippingAddr.Country,
		ShippingPhone:        shippingAddr.Phone,
		BillingFirstName:     billingAddr.FirstName,
		BillingLastName:      billingAddr.LastName,
		BillingCompany:       billingAddr.Company,
		BillingAddressLine1:  billingAddr.AddressLine1,
		BillingAddressLine2:  billingAddr.AddressLine2,
		BillingCity:          billingAddr.City,
		BillingState:         billingAddr.State,
		BillingPostalCode:    billingAddr.PostalCode,
		BillingCountry:       billingAddr.Country,
		BillingPhone:         billingAddr.Phone,
		CustomerNotes:        req.CustomerNotes,
	}

	// Start transaction
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to start transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Create order
	if err := s.orderRepo.Create(ctx, order); err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	// Create order items and reserve stock
	for _, cartItem := range cart.Items {
		// Check and decrement stock
		if err := s.productRepo.DecrementStock(ctx, cartItem.ProductID, cartItem.Quantity); err != nil {
			return nil, fmt.Errorf("failed to reserve stock for %s: %w", cartItem.Product.Name, err)
		}

		// Get current product price (in case it changed)
		product, err := s.productRepo.GetByID(ctx, cartItem.ProductID)
		if err != nil {
			return nil, fmt.Errorf("failed to get product: %w", err)
		}

		itemTotal := cartItem.UnitPrice.Mul(decimal.NewFromInt(int64(cartItem.Quantity)))

		// Get product image
		var imageURL *string
		if primary := product.PrimaryImage(); primary != nil {
			imageURL = &primary.URL
		}

		orderItem := &models.OrderItem{
			OrderID:         order.ID,
			ProductID:       &cartItem.ProductID,
			ProductName:     product.Name,
			ProductSKU:      product.SKU,
			ProductImageURL: imageURL,
			Quantity:        cartItem.Quantity,
			UnitPrice:       cartItem.UnitPrice,
			TotalPrice:      itemTotal,
		}

		if err := s.orderRepo.CreateOrderItem(ctx, orderItem); err != nil {
			return nil, fmt.Errorf("failed to create order item: %w", err)
		}

		order.Items = append(order.Items, *orderItem)
	}

	// Deactivate cart
	if err := s.cartRepo.DeactivateCart(ctx, cart.ID); err != nil {
		return nil, fmt.Errorf("failed to deactivate cart: %w", err)
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	// Add initial status history
	note := "Order created"
	s.orderRepo.AddStatusHistory(ctx, order.ID, order.Status, &note, nil)

	return order, nil
}

// GetByID retrieves an order by ID
func (s *OrderService) GetByID(ctx context.Context, id uuid.UUID) (*models.Order, error) {
	order, err := s.orderRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, fmt.Errorf("failed to get order: %w", err)
	}
	return order, nil
}

// GetByOrderNumber retrieves an order by order number
func (s *OrderService) GetByOrderNumber(ctx context.Context, orderNumber string) (*models.Order, error) {
	order, err := s.orderRepo.GetByOrderNumber(ctx, orderNumber)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, fmt.Errorf("failed to get order: %w", err)
	}
	return order, nil
}

// GetUserOrders retrieves orders for a user
func (s *OrderService) GetUserOrders(ctx context.Context, userID uuid.UUID, pagination *models.Pagination) ([]*models.Order, error) {
	return s.orderRepo.GetUserOrders(ctx, userID, pagination)
}

// List retrieves all orders with filtering
func (s *OrderService) List(ctx context.Context, filter *models.OrderFilter, pagination *models.Pagination) ([]*models.Order, error) {
	return s.orderRepo.List(ctx, filter, pagination)
}

// UpdateStatus updates the order status (admin function)
func (s *OrderService) UpdateStatus(ctx context.Context, id uuid.UUID, req *models.UpdateOrderStatusRequest, updatedBy *uuid.UUID) (*models.Order, error) {
	order, err := s.orderRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, fmt.Errorf("failed to get order: %w", err)
	}

	newStatus := models.OrderStatus(req.Status)

	// Validate status transition
	if !order.CanTransitionTo(newStatus) {
		return nil, ErrInvalidOrderStatus
	}

	// Update based on new status
	switch newStatus {
	case models.OrderStatusProcessing:
		if err := s.orderRepo.UpdateStatus(ctx, id, newStatus); err != nil {
			return nil, err
		}
	case models.OrderStatusShipped:
		if err := s.orderRepo.MarkAsShipped(ctx, id, req.TrackingNumber, req.TrackingURL); err != nil {
			return nil, err
		}
	case models.OrderStatusDelivered:
		if err := s.orderRepo.MarkAsDelivered(ctx, id); err != nil {
			return nil, err
		}
	case models.OrderStatusCancelled:
		reason := "Admin cancelled"
		if req.Notes != nil {
			reason = *req.Notes
		}
		if err := s.cancelOrder(ctx, order, reason); err != nil {
			return nil, err
		}
	default:
		if err := s.orderRepo.UpdateStatus(ctx, id, newStatus); err != nil {
			return nil, err
		}
	}

	// Add status history
	s.orderRepo.AddStatusHistory(ctx, id, newStatus, req.Notes, updatedBy)

	// Return updated order
	return s.orderRepo.GetByID(ctx, id)
}

// CancelOrder cancels an order
func (s *OrderService) CancelOrder(ctx context.Context, id uuid.UUID, reason string) error {
	order, err := s.orderRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrOrderNotFound
		}
		return fmt.Errorf("failed to get order: %w", err)
	}

	if !order.IsCancellable() {
		return ErrOrderCannotCancel
	}

	return s.cancelOrder(ctx, order, reason)
}

// cancelOrder performs the actual cancellation
func (s *OrderService) cancelOrder(ctx context.Context, order *models.Order, reason string) error {
	// Start transaction
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to start transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Restore stock for each item
	for _, item := range order.Items {
		if item.ProductID != nil {
			// Get current stock and add back
			product, err := s.productRepo.GetByID(ctx, *item.ProductID)
			if err == nil {
				newStock := product.StockQuantity + item.Quantity
				s.productRepo.UpdateStock(ctx, *item.ProductID, newStock)
			}
		}
	}

	// Cancel the order
	if err := s.orderRepo.Cancel(ctx, order.ID, reason); err != nil {
		return err
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// MarkAsPaid marks an order as paid (called by payment service)
func (s *OrderService) MarkAsPaid(ctx context.Context, id uuid.UUID, paymentMethod models.PaymentMethod) error {
	order, err := s.orderRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrOrderNotFound
		}
		return fmt.Errorf("failed to get order: %w", err)
	}

	if order.PaymentStatus == models.PaymentStatusSucceeded {
		return ErrOrderAlreadyPaid
	}

	if err := s.orderRepo.MarkAsPaid(ctx, id, paymentMethod); err != nil {
		return err
	}

	// Add status history
	note := fmt.Sprintf("Payment received via %s", paymentMethod)
	s.orderRepo.AddStatusHistory(ctx, id, models.OrderStatusPaid, &note, nil)

	return nil
}

// SetPaymentIntent sets the Stripe payment intent for an order
func (s *OrderService) SetPaymentIntent(ctx context.Context, orderID uuid.UUID, paymentIntentID string) error {
	return s.orderRepo.SetPaymentIntent(ctx, orderID, paymentIntentID)
}

// GetByPaymentIntentID retrieves an order by payment intent
func (s *OrderService) GetByPaymentIntentID(ctx context.Context, paymentIntentID string) (*models.Order, error) {
	order, err := s.orderRepo.GetByPaymentIntentID(ctx, paymentIntentID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, fmt.Errorf("failed to get order: %w", err)
	}
	return order, nil
}

// GetStatusHistory retrieves the status history for an order
func (s *OrderService) GetStatusHistory(ctx context.Context, orderID uuid.UUID) ([]models.OrderStatusChange, error) {
	return s.orderRepo.GetStatusHistory(ctx, orderID)
}

// GetOrderStats retrieves order statistics
func (s *OrderService) GetOrderStats(ctx context.Context, userID *uuid.UUID) (*repository.OrderStats, error) {
	return s.orderRepo.GetOrderStats(ctx, userID)
}

// ValidateOrderOwnership checks if a user owns an order
func (s *OrderService) ValidateOrderOwnership(ctx context.Context, orderID, userID uuid.UUID) error {
	order, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrOrderNotFound
		}
		return err
	}

	if order.UserID != userID {
		return ErrOrderNotFound // Return not found to not leak information
	}

	return nil
}

