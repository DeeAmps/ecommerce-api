// Package server provides the gRPC and HTTP server for Order Service
//
// Chapter 23: Order Service
// ==========================
// Server setup and lifecycle management

package server

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	_ "github.com/lib/pq"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	"github.com/yourusername/go-ecommerce/services/order/config"
	"github.com/yourusername/go-ecommerce/services/order/internal/client"
	"github.com/yourusername/go-ecommerce/services/order/internal/handler"
	"github.com/yourusername/go-ecommerce/services/order/internal/repository"
	"github.com/yourusername/go-ecommerce/services/order/internal/service"
)

// Server wraps gRPC and HTTP servers
type Server struct {
	cfg          *config.Config
	logger       *slog.Logger
	grpcServer   *grpc.Server
	httpServer   *http.Server
	healthServer *health.Server
	db           *sql.DB
}

// New creates a new server instance
func New(cfg *config.Config, logger *slog.Logger) (*Server, error) {
	// Connect to database
	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Initialize repository
	repo := repository.NewOrderRepository(db)

	// Initialize service clients
	productClient := client.NewProductClient(cfg.ProductServiceURL, logger)
	paymentClient := client.NewPaymentClient(cfg.PaymentServiceURL, logger)
	notificationClient := client.NewNotificationClient(cfg.NotificationServiceURL, logger)

	// Initialize service
	svc := service.NewOrderService(repo, productClient, paymentClient, notificationClient, logger)

	// Create gRPC server
	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			loggingInterceptor(logger),
			recoveryInterceptor(logger),
		),
	)

	reflection.Register(grpcServer)

	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(grpcServer, healthServer)

	// Create HTTP server
	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)

	httpHandler := handler.NewHTTPHandler(svc, logger)
	httpHandler.RegisterRoutes(router)

	httpServer := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.HTTPPort),
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return &Server{
		cfg:          cfg,
		logger:       logger,
		grpcServer:   grpcServer,
		httpServer:   httpServer,
		healthServer: healthServer,
		db:           db,
	}, nil
}

// Start starts both gRPC and HTTP servers
func (s *Server) Start() error {
	s.healthServer.SetServingStatus("order-service", grpc_health_v1.HealthCheckResponse_SERVING)

	go func() {
		addr := fmt.Sprintf(":%d", s.cfg.GRPCPort)
		listener, err := net.Listen("tcp", addr)
		if err != nil {
			s.logger.Error("Failed to listen for gRPC", "error", err)
			return
		}

		s.logger.Info("Starting gRPC server", "port", s.cfg.GRPCPort)
		if err := s.grpcServer.Serve(listener); err != nil {
			s.logger.Error("gRPC server error", "error", err)
		}
	}()

	s.logger.Info("Starting HTTP server", "port", s.cfg.HTTPPort)
	if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("HTTP server error: %w", err)
	}

	return nil
}

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown(ctx context.Context) error {
	s.healthServer.SetServingStatus("order-service", grpc_health_v1.HealthCheckResponse_NOT_SERVING)
	time.Sleep(5 * time.Second)

	if err := s.httpServer.Shutdown(ctx); err != nil {
		s.logger.Error("HTTP server shutdown error", "error", err)
	}

	s.grpcServer.GracefulStop()

	if err := s.db.Close(); err != nil {
		s.logger.Error("Database close error", "error", err)
	}

	return nil
}

func loggingInterceptor(logger *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		logger.Info("gRPC request",
			"method", info.FullMethod,
			"duration_ms", time.Since(start).Milliseconds(),
			"error", err,
		)
		return resp, err
	}
}

func recoveryInterceptor(logger *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp interface{}, err error) {
		defer func() {
			if r := recover(); r != nil {
				logger.Error("Panic recovered", "method", info.FullMethod, "panic", r)
				err = fmt.Errorf("internal server error")
			}
		}()
		return handler(ctx, req)
	}
}

