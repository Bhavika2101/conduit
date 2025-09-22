package subscriber

import (
	"context"
	"fmt"

	"github.com/Bhavika2101/conduit/internal/broker"
	"github.com/Bhavika2101/conduit/internal/message"
	"github.com/Bhavika2101/conduit/pkg/logger"
)

// MessageSubscriber implements Subscriber interface
type MessageSubscriber struct {
	broker     broker.MessageBroker
	logger     logger.Logger
	bufferSize int
}

// NewMessageSubscriber creates a new message subscriber
func NewMessageSubscriber(b broker.MessageBroker, log logger.Logger, bufferSize int) *MessageSubscriber {
	return &MessageSubscriber{
		broker:     b,
		logger:     log,
		bufferSize: bufferSize,
	}
}

// Subscribe subscribes to a topic and processes messages using the handler
func (s *MessageSubscriber) Subscribe(ctx context.Context, topic string, handler MessageHandler) error {
	ch, err := s.broker.Subscribe(topic, s.bufferSize)
	if err != nil {
		return fmt.Errorf("failed to subscribe to topic %s: %w", topic, err)
	}

	s.logger.Infof("Subscribed to topic: %s", topic)

	go s.processMessages(ctx, topic, ch, handler)
	return nil
}

// processMessages processes incoming messages from the channel
func (s *MessageSubscriber) processMessages(ctx context.Context, topic string, ch <-chan *message.Message, handler MessageHandler) {
	for {
		select {
		case msg, ok := <-ch:
			if !ok {
				s.logger.Infof("Channel closed for topic: %s", topic)
				return
			}

			if err := handler.Handle(msg); err != nil {
				s.logger.Errorf("Error handling message %s: %v", msg.ID, err)
			} else {
				s.logger.Infof("Successfully processed message %s from topic %s", msg.ID, topic)
			}

		case <-ctx.Done():
			s.logger.Infof("Context cancelled, stopping subscription to topic: %s", topic)
			s.broker.Unsubscribe(topic, ch)
			return
		}
	}
}

// Close closes the subscriber
func (s *MessageSubscriber) Close() error {
	s.logger.Info("Subscriber closed")
	return nil
}

// DefaultMessageHandler is a simple implementation of MessageHandler
type DefaultMessageHandler struct {
	logger logger.Logger
}

// NewDefaultMessageHandler creates a new default message handler
func NewDefaultMessageHandler(log logger.Logger) *DefaultMessageHandler {
	return &DefaultMessageHandler{logger: log}
}

// Handle handles a message by logging its content
func (h *DefaultMessageHandler) Handle(msg *message.Message) error {
	h.logger.Infof("Received message: ID=%s, Topic=%s, Payload=%s, Timestamp=%s",
		msg.ID, msg.Topic, string(msg.Payload), msg.Timestamp.Format("2006-01-02 15:04:05"))
	return nil
}
