package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"go-teltonika/internal/config"
	"go-teltonika/internal/handlers"
	"go-teltonika/internal/middleware"
	"go-teltonika/internal/teltonika"
	"go-teltonika/internal/utils"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Set Gin mode
	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize database
	if err := utils.InitDB(cfg); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer utils.GetDB().Close()

	// Ensure database schema exists
	if err := utils.EnsureSchema(); err != nil {
		log.Fatalf("Failed to ensure schema: %v", err)
	}

	// Initialize Gin router for health check and potential API
	router := gin.New()

	// Global middleware
	router.Use(gin.Recovery())
	router.Use(middleware.CORS())
	router.Use(middleware.Logger())

	// Initialize handlers
	healthHandler := handlers.NewHealthHandler()

	// Initialize Teltonika TCP server
	teltonikaServer := teltonika.NewServer(cfg)
	go func() {
		if err := teltonikaServer.Start(); err != nil {
			log.Printf("⚠️ Teltonika server error: %v", err)
		}
	}()

	// Routes
	router.GET("/", healthHandler.HealthCheck)
	router.GET("/health", healthHandler.HealthCheck)

	// Create HTTP server for health check
	httpServer := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// Start HTTP server in goroutine
	go func() {
		log.Printf("✅ Teltonika Health API ready on port %d", cfg.Port)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start HTTP server: %v", err)
		}
	}()

	// Wait for interrupt signal
	<-quit
	log.Println("Shutting down servers...")

	// Give outstanding requests 5 seconds to complete
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		log.Fatalf("HTTP Server forced to shutdown: %v", err)
	}

	log.Println("Servers exited properly")
}
