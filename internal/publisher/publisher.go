package publisher

import (
	"github.com/Bhavika2101/conduit/internal/broker"
	"github.com/Bhavika2101/conduit/internal/message"
	"github.com/Bhavika2101/conduit/pkg/logger"
)

// MessagePublisher implements Publisher interface
type MessagePublisher struct {
	broker broker.MessageBroker
	logger logger.Logger
}

// NewMessagePublisher creates a new message publisher
func NewMessagePublisher(b broker.MessageBroker, log logger.Logger) *MessagePublisher {
	return &MessagePublisher{
		broker: b,
		logger: log,
	}
}

// Publish publishes a message to a topic
func (p *MessagePublisher) Publish(topic string, payload interface{}, headers map[string]string) error {
	msg, err := message.NewMessage(topic, payload, headers)
	if err != nil {
		p.logger.Errorf("Failed to create message: %v", err)
		return err
	}

	if err := p.broker.Publish(msg); err != nil {
		p.logger.Errorf("Failed to publish message: %v", err)
		return err
	}

	p.logger.Infof("Message %s published to topic %s", msg.ID, topic)
	return nil
}

// Close closes the publisher
func (p *MessagePublisher) Close() error {
	p.logger.Info("Publisher closed")
	return nil
}
