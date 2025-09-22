package message

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Message represents a message in the pub/sub system
type Message struct {
	ID        string            `json:"id"`
	Topic     string            `json:"topic"`
	Payload   json.RawMessage   `json:"payload"`
	Headers   map[string]string `json:"headers,omitempty"`
	Timestamp time.Time         `json:"timestamp"`
}

// NewMessage creates a new message with generated ID and timestamp
func NewMessage(topic string, payload interface{}, headers map[string]string) (*Message, error) {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	return &Message{
		ID:        uuid.New().String(),
		Topic:     topic,
		Payload:   payloadBytes,
		Headers:   headers,
		Timestamp: time.Now(),
	}, nil
}

// UnmarshalPayload unmarshals the payload into the provided interface
func (m *Message) UnmarshalPayload(v interface{}) error {
	return json.Unmarshal(m.Payload, v)
}
