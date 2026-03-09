package video

import (
	"encoding/json"
	"net/http"
	"sync"
)

// ─────────────────────────────────────────────────
// SSE (Server-Sent Events) Hub
// We use SSE instead of WebSockets for simplicity
// and zero external dependency. The frontend just
// does: new EventSource("/api/v1/videos/{video_id}/stream")
// ─────────────────────────────────────────────────

type VideoEvent struct {
	VideoID  string `json:"video_id"`
	Status   string `json:"status"`
	Progress int    `json:"progress"`
	URL      string `json:"url,omitempty"`
	Error    string `json:"error,omitempty"`
}

type sseClient struct {
	ch chan VideoEvent
}

type VideoSSEHub struct {
	mu      sync.RWMutex
	clients map[string]map[*sseClient]bool // videoID -> clients
}

var Hub = &VideoSSEHub{
	clients: make(map[string]map[*sseClient]bool),
}

// Subscribe adds a client listener for a video
func (h *VideoSSEHub) Subscribe(videoID string) *sseClient {
	h.mu.Lock()
	defer h.mu.Unlock()

	client := &sseClient{ch: make(chan VideoEvent, 20)}
	if h.clients[videoID] == nil {
		h.clients[videoID] = make(map[*sseClient]bool)
	}
	h.clients[videoID][client] = true
	return client
}

// Unsubscribe removes a client
func (h *VideoSSEHub) Unsubscribe(videoID string, client *sseClient) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if clients, ok := h.clients[videoID]; ok {
		delete(clients, client)
		close(client.ch)
		if len(clients) == 0 {
			delete(h.clients, videoID)
		}
	}
}

// Broadcast sends an event to all listeners of a video
func (h *VideoSSEHub) Broadcast(evt VideoEvent) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if clients, ok := h.clients[evt.VideoID]; ok {
		for c := range clients {
			select {
			case c.ch <- evt:
			default:
				// client is slow, drop the message
			}
		}
	}
}

// ServeSSE is a standard HTTP handler for the SSE stream
func ServeSSE(w http.ResponseWriter, r *http.Request, videoID string) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "SSE not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	client := Hub.Subscribe(videoID)
	defer Hub.Unsubscribe(videoID, client)

	notify := r.Context().Done()

	for {
		select {
		case evt, ok := <-client.ch:
			if !ok {
				return
			}
			data, _ := json.Marshal(evt)
			_, _ = w.Write([]byte("data: " + string(data) + "\n\n"))
			flusher.Flush()

			// Auto-close when video is ready or failed
			if evt.Status == "ready" || evt.Status == "failed" {
				return
			}
		case <-notify:
			return
		}
	}
}
