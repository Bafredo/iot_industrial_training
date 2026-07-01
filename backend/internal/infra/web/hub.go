package web

import (
	"errors"
	"sync"

	"github.com/gorilla/websocket"
)

type Hub struct {
	mu            sync.Mutex
	clients       map[*websocket.Conn]struct{}
	latestPayload []byte
}

func NewHub() *Hub {
	return &Hub{
		clients: make(map[*websocket.Conn]struct{}),
	}
}

func (h *Hub) Add(conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.clients[conn] = struct{}{}

	if len(h.latestPayload) == 0 {
		return
	}

	_ = conn.WriteMessage(websocket.TextMessage, h.latestPayload)
}

func (h *Hub) Remove(conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.clients, conn)
	_ = conn.Close()
}

func (h *Hub) Broadcast(payload []byte) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.latestPayload = make([]byte, len(payload))
	copy(h.latestPayload, payload)

	for conn := range h.clients {
		if err := conn.WriteMessage(websocket.TextMessage, payload); err != nil {
			return err
		}
	}
	return nil
}

var ErrOriginNotAllowed = errors.New("origin not allowed")
