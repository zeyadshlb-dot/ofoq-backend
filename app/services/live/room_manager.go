package live

import (
	"context"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/pion/webrtc/v3"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"goravel/app/database"
)

// WsMessage represents the JSON structure of a signaling message.
type WsMessage struct {
	Event string      `json:"event"` // join, offer, answer, candidate, chat, hand_raise, leave
	Data  interface{} `json:"data"`  // Payload varies based on Event
}

// Client represents a WebSocket connection to a room.
type Client struct {
	ID        string // Student ID or "instructor"
	IsTeacher bool
	Conn      *websocket.Conn
	PC        *webrtc.PeerConnection
	Room      *Room
	Send      chan []byte
	JoinedAt  time.Time
}

// Room holds all clients and media tracks for a specific session.
type Room struct {
	SessionID         string
	MongoID           primitive.ObjectID
	MaxCapacity       int
	Clients           map[string]*Client
	Instructor        *Client
	LocalTracks       map[string]*webrtc.TrackLocalStaticRTP // Tracks being broadcast
	Mutex             sync.RWMutex
	Broadcast         chan []byte
	MaxConcurrentSeen int
}

var (
	Rooms      = make(map[string]*Room)
	RoomsMutex sync.RWMutex
)

// GetOrCreateRoom safely accesses or creates a room state in memory.
func GetOrCreateRoom(sessionID string, mongoID primitive.ObjectID, capacity int) *Room {
	RoomsMutex.Lock()
	defer RoomsMutex.Unlock()

	if room, exists := Rooms[sessionID]; exists {
		return room
	}

	room := &Room{
		SessionID:   sessionID,
		MongoID:     mongoID,
		MaxCapacity: capacity,
		Clients:     make(map[string]*Client),
		LocalTracks: make(map[string]*webrtc.TrackLocalStaticRTP),
		Broadcast:   make(chan []byte, 100),
	}
	Rooms[sessionID] = room

	go room.run()
	return room
}

func (r *Room) run() {
	for {
		msg, ok := <-r.Broadcast
		if !ok {
			break // Room closed
		}

		r.Mutex.Lock()
		for id, client := range r.Clients {
			select {
			case client.Send <- msg:
			default:
				close(client.Send)
				delete(r.Clients, id)
			}
		}
		r.Mutex.Unlock()
	}
}

// CloseRoom forcefully clears resources for a room.
func CloseRoom(sessionID string) {
	RoomsMutex.Lock()
	defer RoomsMutex.Unlock()

	if room, exists := Rooms[sessionID]; exists {
		room.Mutex.Lock()
		for _, c := range room.Clients {
			close(c.Send)
			if c.PC != nil {
				c.PC.Close()
			}
		}
		close(room.Broadcast)
		room.Mutex.Unlock()
		delete(Rooms, sessionID)
	}
}

// LogEventToMongo logs a chat, raise_hand, or other event to MongoDB in the background.
func LogEventToMongo(roomMongoID primitive.ObjectID, user, action string) {
	go func() {
		col := database.MongoClient.Database("ofoq").Collection("live_sessions")
		event := bson.M{
			"time":   time.Now().Format("15:04:05"),
			"user":   user,
			"action": action,
		}

		col.UpdateOne(context.Background(), bson.M{"_id": roomMongoID}, bson.M{
			"$push": bson.M{"event_logs": event},
		})
	}()
}
