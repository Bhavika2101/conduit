package broker

import (
	"fmt"
	"sync"

	"github.com/Bhavika2101/conduit/internal/message"
	"github.com/Bhavika2101/conduit/pkg/logger"
)

// InMemoryBroker implements MessageBroker using Go channels and in-memory storage
type InMemoryBroker struct {
	mutex       sync.RWMutex
	subscribers map[string][]*Subscriber
	logger      logger.Logger
	closed      bool
}

// NewInMemoryBroker creates a new in-memory message broker
func NewInMemoryBroker(log logger.Logger) *InMemoryBroker {
	return &InMemoryBroker{
		subscribers: make(map[string][]*Subscriber),
		logger:      log,
		closed:      false,
	}
}

// Subscribe creates a new subscription for a topic
func (b *InMemoryBroker) Subscribe(topic string, bufferSize int) (<-chan *message.Message, error) {
	b.mutex.Lock()
	defer b.mutex.Unlock()

	if b.closed {
		return nil, fmt.Errorf("broker is closed")
	}

	subscriber := &Subscriber{
		ID:      fmt.Sprintf("sub-%d", len(b.subscribers[topic])),
		Channel: make(chan *message.Message, bufferSize),
		Topic:   topic,
	}

	b.subscribers[topic] = append(b.subscribers[topic], subscriber)
	b.logger.Infof("New subscriber %s added to topic %s", subscriber.ID, topic)

	return subscriber.Channel, nil
}

// Publish sends a message to all subscribers of a topic
func (b *InMemoryBroker) Publish(msg *message.Message) error {
	b.mutex.RLock()
	subscribers := b.subscribers[msg.Topic]
	b.mutex.RUnlock()

	if len(subscribers) == 0 {
		b.logger.Warnf("No subscribers for topic %s", msg.Topic)
		return nil
	}

	b.logger.Infof("Publishing message %s to topic %s for %d subscribers",
		msg.ID, msg.Topic, len(subscribers))

	for _, sub := range subscribers {
		select {
		case sub.Channel <- msg:
			// Message sent successfully
		default:
			b.logger.Warnf("Subscriber %s channel is full, dropping message %s",
				sub.ID, msg.ID)
		}
	}

	return nil
}

// Unsubscribe removes a subscription
func (b *InMemoryBroker) Unsubscribe(topic string, ch <-chan *message.Message) error {
	b.mutex.Lock()
	defer b.mutex.Unlock()

	subscribers := b.subscribers[topic]
	for i, sub := range subscribers {
		if sub.Channel == ch {
			close(sub.Channel)
			b.subscribers[topic] = append(subscribers[:i], subscribers[i+1:]...)
			b.logger.Infof("Subscriber %s unsubscribed from topic %s", sub.ID, topic)
			return nil
		}
	}

	return fmt.Errorf("subscription not found")
}

// Close shuts down the broker
func (b *InMemoryBroker) Close() error {
	b.mutex.Lock()
	defer b.mutex.Unlock()

	if b.closed {
		return nil
	}

	b.closed = true
	for topic, subscribers := range b.subscribers {
		for _, sub := range subscribers {
			close(sub.Channel)
		}
		delete(b.subscribers, topic)
	}

	b.logger.Info("Broker closed")
	return nil
}

// GetTopics returns all available topics
func (b *InMemoryBroker) GetTopics() []string {
	b.mutex.RLock()
	defer b.mutex.RUnlock()

	topics := make([]string, 0, len(b.subscribers))
	for topic := range b.subscribers {
		topics = append(topics, topic)
	}
	return topics
}

// GetSubscriberCount returns the number of subscribers for a topic
func (b *InMemoryBroker) GetSubscriberCount(topic string) int {
	b.mutex.RLock()
	defer b.mutex.RUnlock()

	return len(b.subscribers[topic])
}
