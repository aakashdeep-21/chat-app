package user

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/chat-app/backend/internal/db"
)

type User struct {
	UID         string    `db:"uid" json:"uid"`
	Email       string    `db:"email" json:"email"`
	DisplayName string    `db:"display_name" json:"display_name"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
}

// RegisterUser creates a new user in PostgreSQL after Firebase signup
func RegisterUser(c *gin.Context) {
	var input struct {
		Email       string `json:"email" binding:"required"`
		DisplayName string `json:"display_name" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get UID from middleware (already verified)
	uid := c.GetString("uid")

	// Insert user into PostgreSQL
	query := `
		INSERT INTO users (uid, email, display_name)
		VALUES ($1, $2, $3)
		ON CONFLICT (uid) DO NOTHING
		RETURNING uid, email, display_name, created_at
	`

	var user User
	err := db.DB.QueryRowx(query, uid, input.Email, input.DisplayName).StructScan(&user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
		return
	}

	c.JSON(http.StatusCreated, user)
}

// GetAllUsers returns all users except the current user
func GetAllUsers(c *gin.Context) {
	uid := c.GetString("uid")

	var users []User
	query := `
		SELECT uid, email, display_name, created_at
		FROM users
		WHERE uid != $1
		ORDER BY display_name ASC
	`

	err := db.DB.Select(&users, query, uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch users"})
		return
	}

	c.JSON(http.StatusOK, users)
}
