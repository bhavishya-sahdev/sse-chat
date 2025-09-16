package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/bhavishya-sahdev/e2e-chat/backend/internals/chat"
	"github.com/bhavishya-sahdev/e2e-chat/backend/internals/db"
	"github.com/bhavishya-sahdev/e2e-chat/backend/internals/models"
)

type MessagePayload struct {
	Content string `json:"content"`
}

type BroadcastMessage struct {
	ID        uint      `json:"id"`
	UserID    uint      `json:"userId"`
	Username  string    `json:"username"`
	RoomID    uint      `json:"roomId"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"createdAt"`
}

// SSE handler for receiving chat messages
func ServeSSE(hub *chat.Hub, w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(float64) // from JWT middleware

	// Set SSE headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Cache-Control")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	client := &chat.Client{ID: uint(userID), Send: make(chan []byte), Closed: make(chan bool)}
	hub.Register <- client

	defer func() {
		hub.Unregister <- client
		close(client.Closed)
	}()

	// Send initial connection message
	fmt.Fprintf(w, "data: {\"type\":\"connected\",\"message\":\"Connected to chat\"}\n\n")
	flusher.Flush()

	// Listen for messages
	for {
		select {
		case msg, ok := <-client.Send:
			if !ok {
				return
			}
			fmt.Fprintf(w, "data: %s\n\n", msg)
			flusher.Flush()
		case <-r.Context().Done():
			return
		case <-client.Closed:
			return
		}
	}
}

// HTTP handler for sending messages
func SendMessage(hub *chat.Hub, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID := r.Context().Value("user_id").(float64) // from JWT middleware

	var payload MessagePayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Get username for broadcast
	var user models.User
	if err := db.DB.First(&user, uint(userID)).Error; err != nil {
		log.Printf("User lookup error: %v", err)
		http.Error(w, "User not found", http.StatusInternalServerError)
		return
	}

	// Save message in Postgres
	msg := models.Message{
		UserID:    uint(userID),
		RoomID:    1, // single room
		Content:   payload.Content,
		CreatedAt: time.Now(),
	}
	if err := db.DB.Create(&msg).Error; err != nil {
		log.Printf("DB save error: %v", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Create broadcast message with username
	broadcastMsg := BroadcastMessage{
		ID:        msg.ID,
		UserID:    msg.UserID,
		Username:  user.Username,
		RoomID:    msg.RoomID,
		Content:   msg.Content,
		CreatedAt: msg.CreatedAt,
	}

	// Publish to Redis for scaling
	data, _ := json.Marshal(broadcastMsg)
	db.RDB.Publish(context.Background(), "chat_channel", data)

	// Broadcast locally
	hub.Broadcast <- data

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}
