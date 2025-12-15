// Package services - Cart Service
//
// Chapter 7: Shopping Cart
// ========================
// Business logic for shopping cart management

package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/yourusername/go-ecommerce/internal/models"
	"github.com/yourusername/go-ecommerce/internal/repository"
)

// Cart-related errors
var (
	ErrCartNotFound     = errors.New("cart not found")
	ErrCartItemNotFound = errors.New("cart item not found")
	ErrProductNotInCart = errors.New("product not in cart")
	ErrCartEmpty        = errors.New("cart is empty")
)

// CartService handles shopping cart business logic
type CartService struct {
	cartRepo    *repository.CartRepository
	productRepo *repository.ProductRepository
}

// NewCartService creates a new CartService
func NewCartService(cartRepo *repository.CartRepository, productRepo *repository.ProductRepository) *CartService {
	return &CartService{
		cartRepo:    cartRepo,
		productRepo: productRepo,
	}
}

// GetCart retrieves or creates a cart for a user or session
func (s *CartService) GetCart(ctx context.Context, userID *uuid.UUID, sessionID *string) (*models.Cart, error) {
	cart, err := s.cartRepo.GetOrCreateCart(ctx, userID, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get cart: %w", err)
	}

	// Load product details for each item
	if err := s.loadProductDetails(ctx, cart); err != nil {
		return nil, err
	}

	cart.CalculateTotals()
	return cart, nil
}

// GetCartByID retrieves a cart by its ID
func (s *CartService) GetCartByID(ctx context.Context, cartID uuid.UUID) (*models.Cart, error) {
	cart, err := s.cartRepo.GetByID(ctx, cartID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrCartNotFound
		}
		return nil, fmt.Errorf("failed to get cart: %w", err)
	}

	if err := s.loadProductDetails(ctx, cart); err != nil {
		return nil, err
	}

	cart.CalculateTotals()
	return cart, nil
}

// AddItem adds an item to the cart
func (s *CartService) AddItem(ctx context.Context, userID *uuid.UUID, sessionID *string, req *models.AddToCartRequest) (*models.Cart, error) {
	// Get or create cart
	cart, err := s.cartRepo.GetOrCreateCart(ctx, userID, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get cart: %w", err)
	}

	// Parse product ID
	productID, err := uuid.Parse(req.ProductID)
	if err != nil {
		return nil, fmt.Errorf("invalid product ID: %w", err)
	}

	// Get product and verify it exists
	product, err := s.productRepo.GetByID(ctx, productID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrProductNotFound
		}
		return nil, fmt.Errorf("failed to get product: %w", err)
	}

	// Check if product is active
	if product.Status != models.ProductStatusActive {
		return nil, fmt.Errorf("product is not available")
	}

	// Check stock availability
	existingItem := cart.FindItem(productID)
	totalQuantity := req.Quantity
	if existingItem != nil {
		totalQuantity += existingItem.Quantity
	}

	available, err := s.productRepo.CheckStock(ctx, productID, totalQuantity)
	if err != nil {
		return nil, fmt.Errorf("failed to check stock: %w", err)
	}
	if !available {
		return nil, ErrInsufficientStock
	}

	// Add item to cart
	_, err = s.cartRepo.AddItem(ctx, cart.ID, productID, req.Quantity, product.Price)
	if err != nil {
		return nil, fmt.Errorf("failed to add item to cart: %w", err)
	}

	// Return updated cart
	return s.GetCartByID(ctx, cart.ID)
}

// UpdateItemQuantity updates the quantity of an item in the cart
func (s *CartService) UpdateItemQuantity(ctx context.Context, userID *uuid.UUID, sessionID *string, productID uuid.UUID, quantity int) (*models.Cart, error) {
	// Get cart
	cart, err := s.cartRepo.GetOrCreateCart(ctx, userID, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get cart: %w", err)
	}

	// If quantity is 0, remove the item
	if quantity == 0 {
		return s.RemoveItem(ctx, userID, sessionID, productID)
	}

	// Check stock availability
	available, err := s.productRepo.CheckStock(ctx, productID, quantity)
	if err != nil {
		return nil, fmt.Errorf("failed to check stock: %w", err)
	}
	if !available {
		return nil, ErrInsufficientStock
	}

	// Update quantity
	if err := s.cartRepo.UpdateItemQuantity(ctx, cart.ID, productID, quantity); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrProductNotInCart
		}
		return nil, fmt.Errorf("failed to update item quantity: %w", err)
	}

	// Return updated cart
	return s.GetCartByID(ctx, cart.ID)
}

// RemoveItem removes an item from the cart
func (s *CartService) RemoveItem(ctx context.Context, userID *uuid.UUID, sessionID *string, productID uuid.UUID) (*models.Cart, error) {
	// Get cart
	cart, err := s.cartRepo.GetOrCreateCart(ctx, userID, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get cart: %w", err)
	}

	// Remove item
	if err := s.cartRepo.RemoveItem(ctx, cart.ID, productID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrProductNotInCart
		}
		return nil, fmt.Errorf("failed to remove item: %w", err)
	}

	// Return updated cart
	return s.GetCartByID(ctx, cart.ID)
}

// ClearCart removes all items from the cart
func (s *CartService) ClearCart(ctx context.Context, userID *uuid.UUID, sessionID *string) error {
	// Get cart
	cart, err := s.cartRepo.GetOrCreateCart(ctx, userID, sessionID)
	if err != nil {
		return fmt.Errorf("failed to get cart: %w", err)
	}

	// Clear cart
	if err := s.cartRepo.ClearCart(ctx, cart.ID); err != nil {
		return fmt.Errorf("failed to clear cart: %w", err)
	}

	return nil
}

// MergeGuestCart merges a guest cart into the user's cart after login
func (s *CartService) MergeGuestCart(ctx context.Context, sessionID string, userID uuid.UUID) (*models.Cart, error) {
	resultID, err := s.cartRepo.MergeGuestCart(ctx, sessionID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to merge guest cart: %w", err)
	}

	if resultID == nil {
		// No guest cart to merge, get user's cart
		return s.GetCart(ctx, &userID, nil)
	}

	return s.GetCartByID(ctx, *resultID)
}

// ValidateCartForCheckout validates that the cart is ready for checkout
func (s *CartService) ValidateCartForCheckout(ctx context.Context, cartID uuid.UUID) (*models.Cart, []string, error) {
	cart, err := s.GetCartByID(ctx, cartID)
	if err != nil {
		return nil, nil, err
	}

	if len(cart.Items) == 0 {
		return nil, []string{"Cart is empty"}, ErrCartEmpty
	}

	var warnings []string

	// Check each item for availability
	for _, item := range cart.Items {
		product, err := s.productRepo.GetByID(ctx, item.ProductID)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("Product %s is no longer available", item.Product.Name))
			continue
		}

		if product.Status != models.ProductStatusActive {
			warnings = append(warnings, fmt.Sprintf("Product %s is no longer available", product.Name))
			continue
		}

		// Check stock
		available, _ := s.productRepo.CheckStock(ctx, item.ProductID, item.Quantity)
		if !available {
			warnings = append(warnings, fmt.Sprintf("Insufficient stock for %s (requested: %d)", product.Name, item.Quantity))
		}

		// Check if price has changed
		if !item.UnitPrice.Equal(product.Price) {
			warnings = append(warnings, fmt.Sprintf("Price changed for %s (was: %s, now: %s)", 
				product.Name, item.UnitPrice.StringFixed(2), product.Price.StringFixed(2)))
		}
	}

	return cart, warnings, nil
}

// GetCartSummary returns a summary of the cart for checkout
func (s *CartService) GetCartSummary(ctx context.Context, cartID uuid.UUID) (*CartSummary, error) {
	cart, err := s.GetCartByID(ctx, cartID)
	if err != nil {
		return nil, err
	}

	summary := &CartSummary{
		CartID:     cart.ID,
		ItemCount:  len(cart.Items),
		TotalItems: cart.TotalItems,
		Subtotal:   cart.Subtotal,
		Tax:        decimal.Zero,
		Shipping:   decimal.Zero,
	}

	// Calculate tax (simplified - 10% tax)
	taxRate := decimal.NewFromFloat(0.10)
	summary.Tax = cart.Subtotal.Mul(taxRate).Round(2)

	// Calculate shipping (simplified - free shipping over $100)
	threshold := decimal.NewFromInt(100)
	if cart.Subtotal.LessThan(threshold) {
		summary.Shipping = decimal.NewFromFloat(9.99)
	}

	// Calculate total
	summary.Total = cart.Subtotal.Add(summary.Tax).Add(summary.Shipping)

	return summary, nil
}

// CartSummary represents a cart summary for checkout
type CartSummary struct {
	CartID     uuid.UUID       `json:"cart_id"`
	ItemCount  int             `json:"item_count"`
	TotalItems int             `json:"total_items"`
	Subtotal   decimal.Decimal `json:"subtotal"`
	Tax        decimal.Decimal `json:"tax"`
	Shipping   decimal.Decimal `json:"shipping"`
	Total      decimal.Decimal `json:"total"`
}

// loadProductDetails loads product details for cart items
func (s *CartService) loadProductDetails(ctx context.Context, cart *models.Cart) error {
	if len(cart.Items) == 0 {
		return nil
	}

	// Get product IDs
	productIDs := make([]uuid.UUID, len(cart.Items))
	for i, item := range cart.Items {
		productIDs[i] = item.ProductID
	}

	// Get primary images for products
	for i := range cart.Items {
		if cart.Items[i].Product != nil {
			images, err := s.productRepo.GetProductImages(ctx, cart.Items[i].ProductID)
			if err == nil && len(images) > 0 {
				cart.Items[i].Product.Images = images
			}
		}
	}

	return nil
}

// CleanupExpiredCarts removes expired guest carts (to be run as a background job)
func (s *CartService) CleanupExpiredCarts(ctx context.Context) (int64, error) {
	return s.cartRepo.CleanupExpiredCarts(ctx)
}

