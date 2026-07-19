package websocket

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

// upgrader converts an HTTP connection into a WebSocket connection.
// CheckOrigin returns true unconditionally for now — fine for local
// dev, but this MUST be tightened before any real deployment (verify
// the Origin header against an allowlist), otherwise any website could
// open a WebSocket to a logged-in user's NEXUS session.
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// TerminalHandler upgrades a request to a WebSocket and registers it
// with the hub under the given ID (typically a job or session ID), so
// the runtime can push output to it as the job runs. Held open as a
// blocking read loop — the handler doesn't return until the client
// disconnects or the connection errors out.
func TerminalHandler(hub *Hub, id string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("websocket upgrade failed for %s: %v", id, err)
			return
		}
		defer conn.Close()

		hub.Register(id, conn)
		defer hub.Unregister(id)

		// Read loop exists mainly to detect disconnection — clients
		// aren't expected to send meaningful messages back for a
		// one-way output stream, but ReadMessage blocking is what lets
		// us notice a closed connection and clean up instead of
		// leaking a registered-but-dead entry in the hub.
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}
}