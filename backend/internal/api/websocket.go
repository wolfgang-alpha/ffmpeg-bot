package api

import (
	"encoding/json"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"

	"ffmpeg-bot/pkg/logger"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for now
	},
}

type WSMessage struct {
	Type    string      `json:"type"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Message string      `json:"message,omitempty"`
}

type WSHub struct {
	connections map[string][]*websocket.Conn
	mu          sync.RWMutex
}

func NewWSHub() *WSHub {
	return &WSHub{
		connections: make(map[string][]*websocket.Conn),
	}
}

func (h *WSHub) Register(sessionID string, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, exists := h.connections[sessionID]; !exists {
		h.connections[sessionID] = make([]*websocket.Conn, 0)
	}

	h.connections[sessionID] = append(h.connections[sessionID], conn)

	logger.Info().
		Str("session_id", sessionID).
		Int("total_connections", len(h.connections[sessionID])).
		Msg("WebSocket connection registered")
}

func (h *WSHub) Unregister(sessionID string, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()

	connections, exists := h.connections[sessionID]
	if !exists {
		return
	}

	// Remove connection
	for i, c := range connections {
		if c == conn {
			h.connections[sessionID] = append(connections[:i], connections[i+1:]...)
			break
		}
	}

	// Clean up empty session entries
	if len(h.connections[sessionID]) == 0 {
		delete(h.connections, sessionID)
	}

	conn.Close()

	logger.Info().
		Str("session_id", sessionID).
		Msg("WebSocket connection unregistered")
}

func (h *WSHub) Broadcast(sessionID string, message WSMessage) error {
	h.mu.RLock()
	connections, exists := h.connections[sessionID]
	h.mu.RUnlock()

	if !exists || len(connections) == 0 {
		return nil
	}

	data, err := json.Marshal(message)
	if err != nil {
		return err
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, conn := range connections {
		if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
			logger.Error().
				Err(err).
				Str("session_id", sessionID).
				Msg("Failed to send WebSocket message")
		}
	}

	return nil
}

func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	sessionID := r.URL.Query().Get("session")
	if sessionID == "" {
		http.Error(w, "session parameter required", http.StatusBadRequest)
		return
	}

	// Verify session exists
	_, err := s.sessionMgr.Get(sessionID)
	if err != nil {
		http.Error(w, "invalid session", http.StatusNotFound)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		logger.Error().Err(err).Msg("Failed to upgrade WebSocket connection")
		return
	}

	// Register connection
	s.wsHub.Register(sessionID, conn)

	// Send welcome message
	s.wsHub.Broadcast(sessionID, WSMessage{
		Type:    "connected",
		Message: "WebSocket connection established",
	})

	// Handle incoming messages (for future use)
	go func() {
		defer s.wsHub.Unregister(sessionID, conn)

		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					logger.Error().Err(err).Msg("WebSocket error")
				}
				break
			}
			// Handle incoming messages if needed
		}
	}()
}
