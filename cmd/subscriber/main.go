package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Bhavika2101/conduit/internal/broker"
	"github.com/Bhavika2101/conduit/internal/config"
	"github.com/Bhavika2101/conduit/internal/subscriber"
	"github.com/Bhavika2101/conduit/pkg/logger"
)

func main() {
	cfg := config.Load()
	log := logger.NewLogger(cfg.LogLevel)

	log.Info("Starting Subscriber...")

	// Initialize broker
	messageBroker := broker.NewInMemoryBroker(log)
	defer messageBroker.Close()

	// Initialize subscriber
	sub := subscriber.NewMessageSubscriber(messageBroker, log, cfg.BufferSize)
	defer sub.Close()

	// Create message handler
	handler := subscriber.NewDefaultMessageHandler(log)

	// Create context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Subscribe to topics
	topics := []string{"orders", "payments", "notifications"}
	for _, topic := range topics {
		if err := sub.Subscribe(ctx, topic, handler); err != nil {
			log.Errorf("Failed to subscribe to topic %s: %v", topic, err)
			continue
		}
		time.Sleep(100 * time.Millisecond) // Small delay between subscriptions
	}

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down subscriber...")
	cancel()                    // Cancel context to stop all subscriptions
	time.Sleep(1 * time.Second) // Give time for cleanup

	log.Info("Subscriber stopped")
}
