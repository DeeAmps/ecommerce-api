// Package handler provides HTTP and gRPC handlers for the Product Service
//
// Chapter 22: Product Service
// ============================
// gRPC handler implementation

package handler

import (
	"context"

	"github.com/shopspring/decimal"
	"github.com/yourusername/go-ecommerce/services/product/internal/repository"
	"github.com/yourusername/go-ecommerce/services/product/internal/service"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// ProductServiceServer is the gRPC server implementation
// This interface would be generated from the proto file
type ProductServiceServer interface {
	GetProduct(context.Context, *GetProductRequest) (*GetProductResponse, error)
	GetProductBySKU(context.Context, *GetProductBySKURequest) (*GetProductResponse, error)
	CreateProduct(context.Context, *CreateProductRequest) (*CreateProductResponse, error)
	UpdateProduct(context.Context, *UpdateProductRequest) (*UpdateProductResponse, error)
	DeleteProduct(context.Context, *DeleteProductRequest) (*DeleteProductResponse, error)
	ListProducts(context.Context, *ListProductsRequest) (*ListProductsResponse, error)
	CheckStock(context.Context, *CheckStockRequest) (*CheckStockResponse, error)
	ReserveStock(context.Context, *ReserveStockRequest) (*ReserveStockResponse, error)
	ReleaseStock(context.Context, *ReleaseStockRequest) (*ReleaseStockResponse, error)
	UpdateStock(context.Context, *UpdateStockRequest) (*UpdateStockResponse, error)
}

// Request/Response types (would be generated from proto)
type GetProductRequest struct{ ID string }
type GetProductBySKURequest struct{ SKU string }
type GetProductResponse struct{ Product *ProductProto }
type CreateProductRequest struct {
	Name             string
	Description      string
	ShortDescription string
	SKU              string
	Price            string
	CompareAtPrice   string
	StockQuantity    int32
	CategoryID       string
	Status           string
	IsFeatured       bool
	Tags             []string
}
type CreateProductResponse struct{ Product *ProductProto }
type UpdateProductRequest struct {
	ID            string
	Name          *string
	Description   *string
	Price         *string
	StockQuantity *int32
	Status        *string
}
type UpdateProductResponse struct{ Product *ProductProto }
type DeleteProductRequest struct{ ID string }
type DeleteProductResponse struct{ Success bool }
type ListProductsRequest struct {
	Page       int32
	PageSize   int32
	CategoryID string
	Status     string
	Search     string
	MinPrice   string
	MaxPrice   string
	InStock    bool
}
type ListProductsResponse struct {
	Products []*ProductProto
	Total    int32
	Page     int32
	PageSize int32
}
type CheckStockRequest struct{ Items []*StockItemProto }
type CheckStockResponse struct {
	Available bool
	Results   []*StockCheckResultProto
}
type ReserveStockRequest struct {
	OrderID string
	Items   []*StockItemProto
}
type ReserveStockResponse struct {
	Success       bool
	ReservationID string
	Error         string
}
type ReleaseStockRequest struct{ ReservationID string }
type ReleaseStockResponse struct{ Success bool }
type UpdateStockRequest struct {
	ProductID string
	Quantity  int32
	Operation string
}
type UpdateStockResponse struct {
	Success     bool
	NewQuantity int32
}

// ProductProto represents a product in proto format
type ProductProto struct {
	ID               string
	Name             string
	Slug             string
	Description      string
	ShortDescription string
	SKU              string
	Price            string
	CompareAtPrice   string
	StockQuantity    int32
	CategoryID       string
	Status           string
	IsFeatured       bool
	Tags             []string
	CreatedAt        *timestamppb.Timestamp
	UpdatedAt        *timestamppb.Timestamp
}

// StockItemProto represents a stock item in proto format
type StockItemProto struct {
	ProductID string
	Quantity  int32
}

// StockCheckResultProto represents a stock check result
type StockCheckResultProto struct {
	ProductID string
	Available bool
	Requested int32
	InStock   int32
}

// GRPCHandler implements the gRPC ProductServiceServer
type GRPCHandler struct {
	svc *service.ProductService
}

// NewGRPCHandler creates a new gRPC handler
func NewGRPCHandler(svc *service.ProductService) *GRPCHandler {
	return &GRPCHandler{svc: svc}
}

// RegisterProductServiceServer registers the service with the gRPC server
func RegisterProductServiceServer(s *grpc.Server, svc *service.ProductService) {
	handler := NewGRPCHandler(svc)
	// In a real implementation, this would register with the generated proto service
	_ = handler
}

// GetProduct retrieves a product by ID
func (h *GRPCHandler) GetProduct(ctx context.Context, req *GetProductRequest) (*GetProductResponse, error) {
	product, err := h.svc.GetProduct(ctx, req.ID)
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}

	return &GetProductResponse{
		Product: productToProto(product),
	}, nil
}

// GetProductBySKU retrieves a product by SKU
func (h *GRPCHandler) GetProductBySKU(ctx context.Context, req *GetProductBySKURequest) (*GetProductResponse, error) {
	product, err := h.svc.GetProductBySKU(ctx, req.SKU)
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}

	return &GetProductResponse{
		Product: productToProto(product),
	}, nil
}

// CreateProduct creates a new product
func (h *GRPCHandler) CreateProduct(ctx context.Context, req *CreateProductRequest) (*CreateProductResponse, error) {
	price, err := decimal.NewFromString(req.Price)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid price format")
	}

	var compareAtPrice decimal.Decimal
	if req.CompareAtPrice != "" {
		compareAtPrice, err = decimal.NewFromString(req.CompareAtPrice)
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "invalid compare_at_price format")
		}
	}

	input := &service.CreateProductInput{
		Name:             req.Name,
		Description:      req.Description,
		ShortDescription: req.ShortDescription,
		SKU:              req.SKU,
		Price:            price,
		CompareAtPrice:   compareAtPrice,
		StockQuantity:    int(req.StockQuantity),
		CategoryID:       req.CategoryID,
		Status:           req.Status,
		IsFeatured:       req.IsFeatured,
		Tags:             req.Tags,
	}

	product, err := h.svc.CreateProduct(ctx, input)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &CreateProductResponse{
		Product: productToProto(product),
	}, nil
}

// UpdateProduct updates a product
func (h *GRPCHandler) UpdateProduct(ctx context.Context, req *UpdateProductRequest) (*UpdateProductResponse, error) {
	input := &service.UpdateProductInput{
		ID: req.ID,
	}

	if req.Name != nil {
		input.Name = req.Name
	}
	if req.Description != nil {
		input.Description = req.Description
	}
	if req.Price != nil {
		price, err := decimal.NewFromString(*req.Price)
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "invalid price format")
		}
		input.Price = &price
	}
	if req.StockQuantity != nil {
		qty := int(*req.StockQuantity)
		input.StockQuantity = &qty
	}
	if req.Status != nil {
		input.Status = req.Status
	}

	product, err := h.svc.UpdateProduct(ctx, input)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &UpdateProductResponse{
		Product: productToProto(product),
	}, nil
}

// DeleteProduct deletes a product
func (h *GRPCHandler) DeleteProduct(ctx context.Context, req *DeleteProductRequest) (*DeleteProductResponse, error) {
	err := h.svc.DeleteProduct(ctx, req.ID)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &DeleteProductResponse{Success: true}, nil
}

// ListProducts lists products with filters
func (h *GRPCHandler) ListProducts(ctx context.Context, req *ListProductsRequest) (*ListProductsResponse, error) {
	filter := &repository.ProductFilter{
		CategoryID: req.CategoryID,
		Status:     req.Status,
		Search:     req.Search,
		InStock:    req.InStock,
		Page:       int(req.Page),
		PageSize:   int(req.PageSize),
	}

	if req.MinPrice != "" {
		minPrice, err := decimal.NewFromString(req.MinPrice)
		if err == nil {
			filter.MinPrice = &minPrice
		}
	}

	if req.MaxPrice != "" {
		maxPrice, err := decimal.NewFromString(req.MaxPrice)
		if err == nil {
			filter.MaxPrice = &maxPrice
		}
	}

	products, total, err := h.svc.ListProducts(ctx, filter)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	protoProducts := make([]*ProductProto, len(products))
	for i, p := range products {
		protoProducts[i] = productToProto(p)
	}

	return &ListProductsResponse{
		Products: protoProducts,
		Total:    int32(total),
		Page:     req.Page,
		PageSize: req.PageSize,
	}, nil
}

// CheckStock checks stock availability
func (h *GRPCHandler) CheckStock(ctx context.Context, req *CheckStockRequest) (*CheckStockResponse, error) {
	items := make([]repository.StockItem, len(req.Items))
	for i, item := range req.Items {
		items[i] = repository.StockItem{
			ProductID: item.ProductID,
			Quantity:  int(item.Quantity),
		}
	}

	available, results, err := h.svc.CheckStock(ctx, &service.CheckStockInput{Items: items})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	protoResults := make([]*StockCheckResultProto, len(results))
	for i, r := range results {
		protoResults[i] = &StockCheckResultProto{
			ProductID: r.ProductID,
			Available: r.Available,
			Requested: int32(r.Requested),
			InStock:   int32(r.InStock),
		}
	}

	return &CheckStockResponse{
		Available: available,
		Results:   protoResults,
	}, nil
}

// ReserveStock reserves stock for an order
func (h *GRPCHandler) ReserveStock(ctx context.Context, req *ReserveStockRequest) (*ReserveStockResponse, error) {
	items := make([]repository.StockItem, len(req.Items))
	for i, item := range req.Items {
		items[i] = repository.StockItem{
			ProductID: item.ProductID,
			Quantity:  int(item.Quantity),
		}
	}

	reservationID, err := h.svc.ReserveStock(ctx, req.OrderID, items)
	if err != nil {
		return &ReserveStockResponse{
			Success: false,
			Error:   err.Error(),
		}, nil
	}

	return &ReserveStockResponse{
		Success:       true,
		ReservationID: reservationID,
	}, nil
}

// ReleaseStock releases reserved stock
func (h *GRPCHandler) ReleaseStock(ctx context.Context, req *ReleaseStockRequest) (*ReleaseStockResponse, error) {
	err := h.svc.ReleaseStock(ctx, req.ReservationID)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &ReleaseStockResponse{Success: true}, nil
}

// UpdateStock updates product stock
func (h *GRPCHandler) UpdateStock(ctx context.Context, req *UpdateStockRequest) (*UpdateStockResponse, error) {
	err := h.svc.UpdateStock(ctx, req.ProductID, int(req.Quantity), req.Operation)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	// Get updated product
	product, _ := h.svc.GetProduct(ctx, req.ProductID)
	newQty := int32(0)
	if product != nil {
		newQty = int32(product.StockQuantity)
	}

	return &UpdateStockResponse{
		Success:     true,
		NewQuantity: newQty,
	}, nil
}

// productToProto converts a product to proto format
func productToProto(p *repository.Product) *ProductProto {
	proto := &ProductProto{
		ID:               p.ID,
		Name:             p.Name,
		Slug:             p.Slug,
		Description:      p.Description,
		ShortDescription: p.ShortDescription,
		SKU:              p.SKU,
		Price:            p.Price.String(),
		CompareAtPrice:   p.CompareAtPrice.String(),
		StockQuantity:    int32(p.StockQuantity),
		Status:           p.Status,
		IsFeatured:       p.IsFeatured,
		Tags:             p.Tags,
		CreatedAt:        timestamppb.New(p.CreatedAt),
		UpdatedAt:        timestamppb.New(p.UpdatedAt),
	}

	if p.CategoryID != nil {
		proto.CategoryID = *p.CategoryID
	}

	return proto
}

