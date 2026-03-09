package realtime

import (
	"encoding/json"
	"goravel/app/facades"
	"net/http"
	"strconv"
	"sync"
	"time"

	contractshttp "github.com/goravel/framework/contracts/http"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// Allow any origin for simplicity, in production you should restrict this
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// Event structure for Real-time Notifications
type DashboardEvent struct {
	Type      string      `json:"type"`    // e.g., "student_subscribed", "wallet_update", "system_alert"
	Message   string      `json:"message"` // e.g., "Student XYZ has subscribed to course ABC"
	Data      interface{} `json:"data"`    // Any additional data
	Timestamp time.Time   `json:"timestamp"`
}

type wsClient struct {
	conn       *websocket.Conn
	hub        *DashboardHub
	instructor uint // The authenticated instructor ID
	send       chan []byte
}

type DashboardHub struct {
	mu         sync.RWMutex
	clients    map[uint]map[*wsClient]bool // instructorID -> clients
	broadcast  chan DashboardEvent
	register   chan *wsClient
	unregister chan *wsClient
}

var Hub = &DashboardHub{
	clients:    make(map[uint]map[*wsClient]bool),
	broadcast:  make(chan DashboardEvent),
	register:   make(chan *wsClient),
	unregister: make(chan *wsClient),
}

func init() {
	go Hub.run()
}

func (h *DashboardHub) run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			if h.clients[client.instructor] == nil {
				h.clients[client.instructor] = make(map[*wsClient]bool)
			}
			h.clients[client.instructor][client] = true
			h.mu.Unlock()

		case client := <-h.unregister:
			h.mu.Lock()
			if clients, ok := h.clients[client.instructor]; ok {
				if _, ok := clients[client]; ok {
					delete(clients, client)
					close(client.send)
					if len(clients) == 0 {
						delete(h.clients, client.instructor)
					}
				}
			}
			h.mu.Unlock()

		case event := <-h.broadcast:
			// NOTE: Broadcast sends to ALL connected clients
			h.mu.RLock()
			data, err := json.Marshal(event)
			if err == nil {
				for _, clients := range h.clients {
					for client := range clients {
						select {
						case client.send <- data:
						default:
							// Buffer full, dropping will be handled by unregister
						}
					}
				}
			}
			h.mu.RUnlock()
		}
	}
}

// Default fallback sending to a specific instructor
// SendToInstructor sends an event specifically to one instructor's active connections
func (h *DashboardHub) SendToInstructor(instructorID uint, event DashboardEvent) {
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now()
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	clients, ok := h.clients[instructorID]
	if !ok || len(clients) == 0 {
		return // no active connections for this instructor
	}

	data, err := json.Marshal(event)
	if err != nil {
		return
	}

	for client := range clients {
		select {
		case client.send <- data:
		default:
			// client channel blocked, ignore
		}
	}
}

// Broadcast sends event to ALL connected instructors
func (h *DashboardHub) Broadcast(event DashboardEvent) {
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now()
	}
	h.broadcast <- event
}

// Write pump - sends messages to the actual websocket connection
func (c *wsClient) writePump() {
	ticker := time.NewTicker(54 * time.Second) // Ping duration
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()
	for {
		select {
		case message, ok := <-c.send:
			if !ok {
				// The hub closed the channel.
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// Add queued messages
			n := len(c.send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				w.Write(<-c.send)
			}

			if err := w.Close(); err != nil {
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// Read pump - reads incoming messages from peer
func (c *wsClient) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()
	c.conn.SetReadLimit(512)
	c.conn.SetReadDeadline(time.Now().Add(60 * time.Second)) // Pong wait time
	c.conn.SetPongHandler(func(string) error { c.conn.SetReadDeadline(time.Now().Add(60 * time.Second)); return nil })
	for {
		_, _, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				// Log error if needed
			}
			break
		}
		// Currently we do not process inbound messages, just act as a push hub
	}
}

// ServeWS handles WebSocket requests from the peer.
func ServeWS(ctx contractshttp.Context) contractshttp.Response {
	originReq := ctx.Request().Origin()
	originRes, ok := ctx.Response().Origin().(http.ResponseWriter)
	if !ok {
		return ctx.Response().String(500, "Invalid Response Writer")
	}

	token := ctx.Request().Input("token")
	if token == "" {
		http.Error(originRes, "Token is required", http.StatusUnauthorized)
		return nil
	}

	payload, err := facades.Auth(ctx).Guard("instructor").Parse(token)
	if err != nil {
		http.Error(originRes, "Invalid or expired token", http.StatusUnauthorized)
		return nil
	}

	uid, err := strconv.ParseUint(payload.Key, 10, 32)
	if err != nil {
		http.Error(originRes, "Invalid instructor ID encoded in token", http.StatusUnauthorized)
		return nil
	}
	instructorID := uint(uid)

	conn, err := upgrader.Upgrade(originRes, originReq, nil)
	if err != nil {
		return nil // upgrader responded with error
	}

	client := &wsClient{
		hub:        Hub,
		conn:       conn,
		instructor: instructorID,
		send:       make(chan []byte, 256),
	}

	client.hub.register <- client

	// Allow collection of memory referenced by the caller by doing all work in
	// new goroutines.
	go client.writePump()
	go client.readPump()

	return nil // connection seized by websocket upgrader
}
