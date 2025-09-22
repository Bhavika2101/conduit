package main

import (
	"fmt"
	"time"

	"github.com/Bhavika2101/conduit/internal/broker"
	"github.com/Bhavika2101/conduit/internal/config"
	"github.com/Bhavika2101/conduit/internal/publisher"
	"github.com/Bhavika2101/conduit/pkg/logger"
)

func main() {
	cfg := config.Load()
	log := logger.NewLogger(cfg.LogLevel)

	log.Info("Starting Publisher...")

	// Initialize broker
	messageBroker := broker.NewInMemoryBroker(log)
	defer messageBroker.Close()

	// Initialize publisher
	pub := publisher.NewMessagePublisher(messageBroker, log)
	defer pub.Close()

	// Publish sample messages
	topics := []string{"orders", "payments", "notifications"}

	for i := 0; i < 10; i++ {
		for _, topic := range topics {
			payload := map[string]interface{}{
				"message_number": i + 1,
				"content":        fmt.Sprintf("Sample message %d for %s", i+1, topic),
				"timestamp":      time.Now(),
			}

			headers := map[string]string{
				"source":       "sample-publisher",
				"message_type": "sample",
			}

			if err := pub.Publish(topic, payload, headers); err != nil {
				log.Errorf("Failed to publish message: %v", err)
				continue
			}

			time.Sleep(1 * time.Second)
		}
	}

	log.Info("Publisher finished")
}
