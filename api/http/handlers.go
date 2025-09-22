package http

import (
	"encoding/json"
	"net/http"

	"github.com/Bhavika2101/conduit/internal/broker"
	"github.com/Bhavika2101/conduit/internal/publisher"
	"github.com/Bhavika2101/conduit/pkg/logger"
	"github.com/gorilla/mux"
)

// HTTPHandler handles HTTP requests for the pub/sub system
type HTTPHandler struct {
	publisher publisher.Publisher
	broker    broker.MessageBroker
	logger    logger.Logger
}

// NewHTTPHandler creates a new HTTP handler
func NewHTTPHandler(pub publisher.Publisher, broker broker.MessageBroker, log logger.Logger) *HTTPHandler {
	return &HTTPHandler{
		publisher: pub,
		broker:    broker,
		logger:    log,
	}
}

// PublishRequest represents the request body for publishing messages
type PublishRequest struct {
	Topic   string                 `json:"topic"`
	Payload map[string]interface{} `json:"payload"`
	Headers map[string]string      `json:"headers,omitempty"`
}

// PublishMessage handles POST /publish
func (h *HTTPHandler) PublishMessage(w http.ResponseWriter, r *http.Request) {
	var req PublishRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Errorf("Failed to decode request: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Topic == "" {
		http.Error(w, "Topic is required", http.StatusBadRequest)
		return
	}

	if err := h.publisher.Publish(req.Topic, req.Payload, req.Headers); err != nil {
		h.logger.Errorf("Failed to publish message: %v", err)
		http.Error(w, "Failed to publish message", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "published"})
}

// GetTopics handles GET /topics
func (h *HTTPHandler) GetTopics(w http.ResponseWriter, r *http.Request) {
	topics := h.broker.GetTopics()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string][]string{"topics": topics})
}

// GetTopicStats handles GET /topics/{topic}/stats
func (h *HTTPHandler) GetTopicStats(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	topic := vars["topic"]

	if topic == "" {
		http.Error(w, "Topic is required", http.StatusBadRequest)
		return
	}

	subscriberCount := h.broker.GetSubscriberCount(topic)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"topic":            topic,
		"subscriber_count": subscriberCount,
	})
}

// SetupRoutes sets up the HTTP routes
func (h *HTTPHandler) SetupRoutes() *mux.Router {
	router := mux.NewRouter()

	router.HandleFunc("/publish", h.PublishMessage).Methods("POST")
	router.HandleFunc("/topics", h.GetTopics).Methods("GET")
	router.HandleFunc("/topics/{topic}/stats", h.GetTopicStats).Methods("GET")

	return router
}
