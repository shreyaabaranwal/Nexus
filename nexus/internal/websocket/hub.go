package websocket

import (
	"sync"

	"github.com/gorilla/websocket"
)

// Hub tracks active WebSocket connections keyed by a session/job ID, so
// output from a running job can be routed to whichever client is
// currently watching it — without the runtime layer needing to know
// anything about HTTP or WebSockets itself.
type Hub struct {
	mu    sync.Mutex
	conns map[string]*websocket.Conn
}

func NewHub() *Hub {
	return &Hub{conns: make(map[string]*websocket.Conn)}
}

// Register associates a connection with an ID. If a connection already
// exists for that ID (e.g. a client reconnected without cleanly
// closing), the old one is closed first — one active watcher per ID,
// not a silent leak of dangling sockets.
func (h *Hub) Register(id string, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if existing, ok := h.conns[id]; ok {
		existing.Close()
	}
	h.conns[id] = conn
}

// Unregister removes a connection, typically called when the client
// disconnects or the job finishes. Safe to call even if the ID was
// never registered or was already removed.
func (h *Hub) Unregister(id string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.conns, id)
}

// Send writes a chunk of output to whichever client is watching this
// ID. Returns false if there's no one watching — the caller (terminal
// streaming loop) can use that to decide whether to keep buffering or
// just drop output for a job nobody's currently attached to.
func (h *Hub) Send(id string, data []byte) bool {
	h.mu.Lock()
	conn, ok := h.conns[id]
	h.mu.Unlock()

	if !ok {
		return false
	}

	if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
		h.Unregister(id)
		return false
	}
	return true
}