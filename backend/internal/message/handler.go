package message

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/chat-app/backend/internal/db"
)

type Message struct {
	ID         string    `db:"id" json:"id"`
	SenderID   string    `db:"sender_id" json:"sender_id"`
	ReceiverID string    `db:"receiver_id" json:"receiver_id"`
	Text       string    `db:"text" json:"text"`
	IsRead     bool      `db:"is_read" json:"is_read"`
	Timestamp  time.Time `db:"timestamp" json:"timestamp"`
}

func GetChatHistory(c *gin.Context) {
	currentUID := c.GetString("uid")
	otherUID := c.Param("userId")

	var messages []Message
	query := `
		SELECT id, sender_id, receiver_id, text, is_read, timestamp
		FROM messages
		WHERE (sender_id = $1 AND receiver_id = $2)
		   OR (sender_id = $2 AND receiver_id = $1)
		ORDER BY timestamp ASC
		LIMIT 100
	`

	if err := db.DB.Select(&messages, query, currentUID, otherUID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch messages"})
		return
	}

	if messages == nil {
		messages = []Message{}
	}

	c.JSON(http.StatusOK, messages)
}
