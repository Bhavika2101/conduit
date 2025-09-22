package broker

import "github.com/Bhavika2101/conduit/internal/message"

// MessageBroker defines the interface for message broker operations
type MessageBroker interface {
	Subscribe(topic string, bufferSize int) (<-chan *message.Message, error)
	Publish(msg *message.Message) error
	Unsubscribe(topic string, ch <-chan *message.Message) error
	Close() error
	GetTopics() []string
	GetSubscriberCount(topic string) int
}

// Subscriber represents a subscriber in the system
type Subscriber struct {
	ID      string
	Channel chan *message.Message
	Topic   string
}
