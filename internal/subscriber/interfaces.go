package subscriber

import (
	"context"

	"github.com/Bhavika2101/conduit/internal/message"
)

// MessageHandler defines the interface for handling messages
type MessageHandler interface {
	Handle(msg *message.Message) error
}

// Subscriber defines the interface for subscribing to messages
type Subscriber interface {
	Subscribe(ctx context.Context, topic string, handler MessageHandler) error
	Close() error
}
