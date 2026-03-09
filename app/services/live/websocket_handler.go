package live

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	goravelhttp "github.com/goravel/framework/contracts/http"
	"github.com/gorilla/websocket"
	"github.com/pion/webrtc/v3"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// ServeWs Live session websocket upgrader handler
func ServeWs(ctx goravelhttp.Context, sessionID, clientID string, roomMongoID primitive.ObjectID, capacity int, isTeacher bool) goravelhttp.Response {
	w := ctx.Response().Writer()
	r := ctx.Request().Origin()

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("ws upgrade err:", err)
		return ctx.Response().String(500, "Cannot upgrade to WebSocket")
	}

	room := GetOrCreateRoom(sessionID, roomMongoID, capacity)

	room.Mutex.Lock()
	if len(room.Clients) >= room.MaxCapacity && !isTeacher {
		room.Mutex.Unlock()
		conn.WriteMessage(websocket.CloseMessage, []byte("Room full"))
		conn.Close()
		return nil
	}

	client := &Client{
		ID:        clientID,
		IsTeacher: isTeacher,
		Conn:      conn,
		Room:      room,
		Send:      make(chan []byte, 256),
		JoinedAt:  time.Now(),
	}
	room.Clients[clientID] = client

	if len(room.Clients) > room.MaxConcurrentSeen {
		room.MaxConcurrentSeen = len(room.Clients)
	}
	room.Mutex.Unlock()

	LogEventToMongo(roomMongoID, clientID, "joined")

	go client.writePump()
	go client.readPump()

	return nil
}

func (c *Client) readPump() {
	defer func() {
		LogEventToMongo(c.Room.MongoID, c.ID, "left")
		c.Room.Mutex.Lock()
		delete(c.Room.Clients, c.ID)
		c.Room.Mutex.Unlock()
		c.Conn.Close()
	}()

	for {
		_, payload, err := c.Conn.ReadMessage()
		if err != nil {
			break
		}

		var msg WsMessage
		if err := json.Unmarshal(payload, &msg); err != nil {
			continue
		}

		switch msg.Event {
		case "offer":
			dataStr, ok := msg.Data.(string)
			if !ok {
				continue
			}

			var offer webrtc.SessionDescription
			json.Unmarshal([]byte(dataStr), &offer)

			var answer *webrtc.SessionDescription
			var errOffer error
			if c.IsTeacher {
				answer, errOffer = c.Room.HandleInstructorOffer(offer, c)
			} else {
				answer, errOffer = c.Room.HandleStudentOffer(offer, c)
			}

			if errOffer != nil {
				log.Println("Offer handling error:", errOffer)
			}

			if answer != nil {
				ansJSON, _ := json.Marshal(*answer)
				ansMsg := WsMessage{Event: "answer", Data: string(ansJSON)}
				ansB, _ := json.Marshal(ansMsg)
				select {
				case c.Send <- ansB:
				default:
				}
			}

		case "candidate":
			dataStr, ok := msg.Data.(string)
			if !ok {
				continue
			}
			var candidate webrtc.ICECandidateInit
			json.Unmarshal([]byte(dataStr), &candidate)
			if c.PC != nil {
				c.PC.AddICECandidate(candidate)
			}

		case "chat":
			LogEventToMongo(c.Room.MongoID, c.ID, "sent_chat")
			// Broadcast chat
			c.Room.Broadcast <- payload

		case "hand_raise":
			LogEventToMongo(c.Room.MongoID, c.ID, "raised_hand")
			// Notify teacher
			c.Room.Mutex.RLock()
			if c.Room.Instructor != nil {
				select {
				case c.Room.Instructor.Send <- payload:
				default:
				}
			}
			c.Room.Mutex.RUnlock()
		}
	}
}

func (c *Client) writePump() {
	defer func() {
		c.Conn.Close()
	}()

	for msg := range c.Send {
		c.Conn.WriteMessage(websocket.TextMessage, msg)
	}
}
