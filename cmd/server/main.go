package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	httphandler "github.com/Bhavika2101/conduit/api/http"
	"github.com/Bhavika2101/conduit/internal/broker"
	"github.com/Bhavika2101/conduit/internal/config"
	"github.com/Bhavika2101/conduit/internal/publisher"
	"github.com/Bhavika2101/conduit/pkg/logger"
)

func main() {
	cfg := config.Load()
	log := logger.NewLogger(cfg.LogLevel)

	log.Info("Starting PubSub Server...")

	// Initialize broker
	messageBroker := broker.NewInMemoryBroker(log)
	defer messageBroker.Close()

	// Initialize publisher
	pub := publisher.NewMessagePublisher(messageBroker, log)
	defer pub.Close()

	if cfg.EnableHTTP {
		// Setup HTTP server
		httpHandler := httphandler.NewHTTPHandler(pub, messageBroker, log)
		router := httpHandler.SetupRoutes()

		server := &http.Server{
			Addr:    ":" + cfg.ServerPort,
			Handler: router,
		}

		// Start HTTP server in a goroutine
		go func() {
			log.Infof("HTTP Server starting on port %s", cfg.ServerPort)
			if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatalf("HTTP server failed to start: %v", err)
			}
		}()

		// Wait for interrupt signal to gracefully shutdown the server
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit
		log.Info("Shutting down server...")

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			log.Fatalf("Server forced to shutdown: %v", err)
		}
	} else {
		// Keep the server running without HTTP
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit
	}

	log.Info("Server stopped")
}
