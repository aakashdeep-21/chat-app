package ws

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
	"github.com/yourusername/chat-app/backend/internal/db"
	"github.com/yourusername/chat-app/backend/internal/redisclient"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 4096
)

type Client struct {
	Hub    *Hub
	Conn   *websocket.Conn
	Send   chan []byte
	UID    string
	ctx    context.Context
	cancel context.CancelFunc
}

type IncomingMessage struct {
	Type       string `json:"type"`
	ReceiverID string `json:"receiver_id"`
	Text       string `json:"text"`
}

type OutgoingMessage struct {
	Type       string `json:"type"`
	ID         string `json:"id"`
	SenderID   string `json:"sender_id"`
	ReceiverID string `json:"receiver_id"`
	Text       string `json:"text"`
	Timestamp  string `json:"timestamp"`
	IsRead     bool   `json:"is_read"`
}

func (c *Client) ReadPump() {
	defer func() {
		c.Hub.unregister <- c
		c.cancel()
		c.Conn.Close()
	}()

	c.Conn.SetReadLimit(maxMessageSize)
	c.Conn.SetReadDeadline(time.Now().Add(pongWait))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, raw, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				log.Printf("WebSocket read error: %v", err)
			}
			return
		}

		var msg IncomingMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			log.Printf("Invalid message format from %s: %v", c.UID, err)
			continue
		}

		switch msg.Type {
		case "message":
			c.handleChatMessage(msg)
		case "read_receipt":
			c.handleReadReceipt(msg)
		}
	}
}

func (c *Client) handleChatMessage(msg IncomingMessage) {
	if msg.ReceiverID == "" || msg.Text == "" {
		return
	}

	var result struct {
		ID        string    `db:"id"`
		Timestamp time.Time `db:"timestamp"`
	}

	query := `
		INSERT INTO messages (sender_id, receiver_id, text)
		VALUES ($1, $2, $3)
		RETURNING id, timestamp
	`
	if err := db.DB.QueryRowx(query, c.UID, msg.ReceiverID, msg.Text).StructScan(&result); err != nil {
		log.Printf("Failed to save message: %v", err)
		return
	}

	outgoing := OutgoingMessage{
		Type:       "message",
		ID:         result.ID,
		SenderID:   c.UID,
		ReceiverID: msg.ReceiverID,
		Text:       msg.Text,
		Timestamp:  result.Timestamp.UTC().Format(time.RFC3339),
		IsRead:     false,
	}

	data, err := json.Marshal(outgoing)
	if err != nil {
		return
	}

	// Deliver to receiver via Redis Pub/Sub
	redisclient.Rdb.Publish(context.Background(), "user:"+msg.ReceiverID, string(data))

	// Echo back to sender for confirmation
	select {
	case c.Send <- data:
	case <-c.ctx.Done():
	}
}

func (c *Client) handleReadReceipt(msg IncomingMessage) {
	if msg.ReceiverID == "" {
		return
	}
	query := `UPDATE messages SET is_read = TRUE WHERE sender_id = $1 AND receiver_id = $2 AND is_read = FALSE`
	db.DB.Exec(query, msg.ReceiverID, c.UID)

	// Notify the original sender that their messages were read
	notification, _ := json.Marshal(map[string]string{
		"type":      "read_receipt",
		"reader_id": c.UID,
	})
	redisclient.Rdb.Publish(context.Background(), "user:"+msg.ReceiverID, string(notification))
}

func (c *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case message := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}
		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		case <-c.ctx.Done():
			return
		}
	}
}

// SubscribeToRedis listens on the user's Redis channel and forwards
// messages to the WebSocket send buffer. This is the delivery path
// for messages from other users (and read receipts).
func (c *Client) SubscribeToRedis() {
	sub := redisclient.Rdb.Subscribe(c.ctx, "user:"+c.UID)
	defer sub.Close()

	ch := sub.Channel(redis.WithChannelHealthCheckInterval(30 * time.Second))
	for {
		select {
		case msg, ok := <-ch:
			if !ok {
				return
			}
			select {
			case c.Send <- []byte(msg.Payload):
			case <-c.ctx.Done():
				return
			}
		case <-c.ctx.Done():
			return
		}
	}
}
