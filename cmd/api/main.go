// Package main is the entry point for the Go E-Commerce API
// This file demonstrates the basic structure of a Go HTTP server
//
// Chapter 1: Project Setup & Go Fundamentals
// ===========================================
// In this chapter, we set up the foundation for our e-commerce application.
// We'll learn about:
// - Go project structure
// - Configuration management
// - Structured logging
// - Graceful shutdown

package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/yourusername/go-ecommerce/internal/config"
	appMiddleware "github.com/yourusername/go-ecommerce/internal/middleware"
)

func main() {
	// ====================
	// STEP 1: Setup Logger
	// ====================
	// zerolog is a high-performance structured logger
	// We configure it to output pretty logs in development
	setupLogger()

	log.Info().Msg("🚀 Starting Go E-Commerce API...")

	// ====================
	// STEP 2: Load Configuration
	// ====================
	// Configuration is loaded from environment variables and .env file
	// using Viper - a complete configuration solution for Go applications
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load configuration")
	}

	log.Info().
		Str("app", cfg.App.Name).
		Str("env", cfg.App.Env).
		Int("port", cfg.App.Port).
		Msg("Configuration loaded")

	// ====================
	// STEP 3: Initialize Router
	// ====================
	// Chi is a lightweight, idiomatic router for building HTTP services
	// It's fully compatible with net/http and supports middleware
	router := setupRouter(cfg)

	// ====================
	// STEP 4: Create HTTP Server
	// ====================
	// We create an http.Server with sensible timeouts to prevent
	// resource exhaustion attacks
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.App.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// ====================
	// STEP 5: Start Server in Goroutine
	// ====================
	// We start the server in a goroutine so we can handle
	// graceful shutdown signals
	go func() {
		log.Info().
			Int("port", cfg.App.Port).
			Msg("HTTP server is running")

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("HTTP server failed")
		}
	}()

	// ====================
	// STEP 6: Graceful Shutdown
	// ====================
	// We listen for OS signals (SIGINT, SIGTERM) to gracefully
	// shutdown the server, allowing in-flight requests to complete
	gracefulShutdown(server)
}

// setupLogger configures zerolog for the application
func setupLogger() {
	// Use pretty console output in development
	// In production, you'd use JSON format for log aggregation
	log.Logger = zerolog.New(
		zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: time.RFC3339,
		},
	).With().Timestamp().Caller().Logger()

	// Set the global log level
	zerolog.SetGlobalLevel(zerolog.DebugLevel)
}

// setupRouter creates and configures the Chi router with middleware
func setupRouter(cfg *config.Config) *chi.Mux {
	router := chi.NewRouter()

	// ====================
	// Global Middleware
	// ====================
	// Middleware is executed in the order it's added

	// RequestID adds a unique ID to each request for tracing
	router.Use(middleware.RequestID)

	// RealIP extracts the real client IP from headers
	router.Use(middleware.RealIP)

	// Logger logs each request (we'll replace with custom logger later)
	router.Use(middleware.Logger)

	// Recoverer handles panics and returns 500 instead of crashing
	router.Use(middleware.Recoverer)

	// Timeout sets a deadline for each request
	router.Use(middleware.Timeout(30 * time.Second))

	// Custom request ID middleware that sets it in context
	router.Use(appMiddleware.RequestIDMiddleware)

	// ====================
	// API Routes
	// ====================
	// We version our API to allow for future breaking changes

	router.Route("/api/v1", func(r chi.Router) {
		// Health check endpoint - essential for load balancers
		r.Get("/health", healthCheckHandler)

		// Readiness check - indicates if the app is ready to serve traffic
		r.Get("/ready", readinessHandler)

		// Info endpoint - returns API information
		r.Get("/info", infoHandler(cfg))
	})

	// Root redirect to health check
	router.Get("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/api/v1/health", http.StatusMovedPermanently)
	})

	return router
}

// healthCheckHandler returns the health status of the application
// This is used by load balancers and orchestrators to check if the service is alive
func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"healthy","message":"Go E-Commerce API is running"}`))
}

// readinessHandler indicates if the application is ready to accept traffic
// In later chapters, we'll add database and cache connectivity checks here
func readinessHandler(w http.ResponseWriter, r *http.Request) {
	// TODO: Add database ping check
	// TODO: Add Redis ping check
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ready"}`))
}

// infoHandler returns information about the API
func infoHandler(cfg *config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		info := fmt.Sprintf(`{
			"name": "%s",
			"version": "1.0.0",
			"environment": "%s",
			"description": "Go E-Commerce API - From Monolith to Microservices"
		}`, cfg.App.Name, cfg.App.Env)

		w.Write([]byte(info))
	}
}

// gracefulShutdown handles the graceful shutdown of the HTTP server
func gracefulShutdown(server *http.Server) {
	// Create a channel to receive OS signals
	quit := make(chan os.Signal, 1)

	// Notify the channel on SIGINT (Ctrl+C) and SIGTERM (kill command)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// Block until we receive a signal
	sig := <-quit
	log.Info().Str("signal", sig.String()).Msg("Shutting down server...")

	// Create a context with a timeout for the shutdown process
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Attempt graceful shutdown
	if err := server.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("Server forced to shutdown")
	}

	log.Info().Msg("Server exited gracefully")
}

