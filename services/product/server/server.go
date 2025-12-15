// Package server provides the gRPC and HTTP server for Product Service
//
// Chapter 22: Product Service
// ============================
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

	"github.com/yourusername/go-ecommerce/services/product/config"
	"github.com/yourusername/go-ecommerce/services/product/internal/handler"
	"github.com/yourusername/go-ecommerce/services/product/internal/repository"
	"github.com/yourusername/go-ecommerce/services/product/internal/service"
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

	// Configure connection pool
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Initialize repository
	repo := repository.NewProductRepository(db)

	// Initialize service
	svc := service.NewProductService(repo, logger)

	// Create gRPC server
	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			loggingInterceptor(logger),
			recoveryInterceptor(logger),
		),
	)

	// Register gRPC service
	handler.RegisterProductServiceServer(grpcServer, svc)

	// Enable reflection
	reflection.Register(grpcServer)

	// Health checks
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(grpcServer, healthServer)

	// Create HTTP server (for REST gateway)
	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)

	// Register HTTP handlers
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
	// Mark as healthy
	s.healthServer.SetServingStatus("product-service", grpc_health_v1.HealthCheckResponse_SERVING)

	// Start gRPC server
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

	// Start HTTP server
	s.logger.Info("Starting HTTP server", "port", s.cfg.HTTPPort)
	if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("HTTP server error: %w", err)
	}

	return nil
}

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown(ctx context.Context) error {
	// Mark as not serving
	s.healthServer.SetServingStatus("product-service", grpc_health_v1.HealthCheckResponse_NOT_SERVING)

	// Give load balancers time to notice
	time.Sleep(5 * time.Second)

	// Shutdown HTTP server
	if err := s.httpServer.Shutdown(ctx); err != nil {
		s.logger.Error("HTTP server shutdown error", "error", err)
	}

	// Stop gRPC server
	s.grpcServer.GracefulStop()

	// Close database
	if err := s.db.Close(); err != nil {
		s.logger.Error("Database close error", "error", err)
	}

	return nil
}

// loggingInterceptor creates a logging interceptor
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

// recoveryInterceptor creates a panic recovery interceptor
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

