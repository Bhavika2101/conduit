package publisher

// Publisher defines the interface for publishing messages
type Publisher interface {
	Publish(topic string, payload interface{}, headers map[string]string) error
	Close() error
}
