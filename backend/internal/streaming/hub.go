package streaming

import (
	"sync"

	"nexus-iot/backend/internal/models"
)

type Hub struct {
	mu          sync.RWMutex
	subscribers map[chan models.Telemetry]struct{}
}

func NewHub() *Hub {
	return &Hub{
		subscribers: make(map[chan models.Telemetry]struct{}),
	}
}

func (h *Hub) Subscribe() (chan models.Telemetry, func()) {
	ch := make(chan models.Telemetry, 64)

	h.mu.Lock()
	h.subscribers[ch] = struct{}{}
	h.mu.Unlock()

	unsubscribe := func() {
		h.mu.Lock()
		defer h.mu.Unlock()

		if _, exists := h.subscribers[ch]; exists {
			delete(h.subscribers, ch)
			close(ch)
		}
	}

	return ch, unsubscribe
}

func (h *Hub) Broadcast(t models.Telemetry) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for ch := range h.subscribers {
		select {
		case ch <- t:
		default:
			// Drop an update for a slow client rather than
			// blocking MQTT ingestion.
		}
	}
}
