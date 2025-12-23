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

	"go.uber.org/zap"

	"project-app-portfolio-golang-andre/internal/config"
	"project-app-portfolio-golang-andre/internal/router"
	"project-app-portfolio-golang-andre/internal/util"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize logger
	logger := util.NewLogger()
	defer logger.Sync()

	logger.Info("Starting portfolio application")

	// Initialize router with all dependencies
	r := router.NewRouter(cfg, logger)

	// Create HTTP server
	serverAddr := fmt.Sprintf(":%s", cfg.ServerPort)
	server := &http.Server{
		Addr:         serverAddr,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Channel to listen for errors coming from the server
	serverErrors := make(chan error, 1)

	// Start server in a goroutine
	go func() {
		logger.Info(fmt.Sprintf("Server starting on http://localhost%s", serverAddr))
		log.Printf("Server running at http://localhost%s", serverAddr)
		serverErrors <- server.ListenAndServe()
	}()

	// Channel to listen for interrupt signal
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	// Block until we receive a signal or an error
	select {
	case err := <-serverErrors:
		logger.Fatal("Server error", zap.Error(err))

	case sig := <-shutdown:
		logger.Info(fmt.Sprintf("Received shutdown signal: %v", sig))

		// Give outstanding requests 5 seconds to complete
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			logger.Error("Server shutdown error", zap.Error(err))
			if err := server.Close(); err != nil {
				logger.Fatal("Could not stop server gracefully", zap.Error(err))
			}
		}

		logger.Info("Server stopped gracefully")
	}
}
