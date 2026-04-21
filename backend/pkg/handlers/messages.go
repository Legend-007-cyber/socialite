package handlers

import (
	"encoding/json"
	"net/http"

	"social-network/pkg/db/sqlite"

	"github.com/google/uuid"
)

// -------------------- SEND MESSAGE --------------------

type SendMessageRequest struct {
	ReceiverID string `json:"receiver_id"`
	Content    string `json:"content"`
}

func SendMessage(w http.ResponseWriter, r *http.Request) {
	var req SendMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	if req.ReceiverID == "" || req.Content == "" {
		http.Error(w, "receiver_id and content are required", http.StatusBadRequest)
		return
	}

	senderID := r.Context().Value("userID").(string)
	messageID := uuid.New().String()

	_, err := sqlite.DB.Exec(
		`INSERT INTO messages (id, sender_id, receiver_id, content) VALUES (?, ?, ?, ?)`,
		messageID, senderID, req.ReceiverID, req.Content,
	)
	if err != nil {
		http.Error(w, "Failed to send message", http.StatusInternalServerError)
		return
	}

	// Create a notification for the recipient
	notifID := uuid.New().String()
	sqlite.DB.Exec(
		`INSERT INTO notifications (id, user_id, content) VALUES (?, ?, ?)`,
		notifID, req.ReceiverID, "You have a new message.",
	)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"message":    "Message sent successfully",
		"message_id": messageID,
	})
}

// -------------------- GET MESSAGES --------------------

func GetMessages(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)
	withUserID := r.URL.Query().Get("with") // Optional: filter conversation with a specific user

	var rows interface {
		Next() bool
		Scan(...interface{}) error
		Close() error
	}
	var err error

	if withUserID != "" {
		rows, err = sqlite.DB.Query(`
			SELECT id, sender_id, receiver_id, content, created_at
			FROM messages
			WHERE (sender_id = ? AND receiver_id = ?) OR (sender_id = ? AND receiver_id = ?)
			ORDER BY created_at ASC
		`, userID, withUserID, withUserID, userID)
	} else {
		rows, err = sqlite.DB.Query(`
			SELECT id, sender_id, receiver_id, content, created_at
			FROM messages
			WHERE receiver_id = ?
			ORDER BY created_at DESC
		`, userID)
	}

	if err != nil {
		http.Error(w, "Failed to fetch messages", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var messages []map[string]interface{}
	for rows.Next() {
		var id, senderID, receiverID, content, createdAt string
		if err := rows.Scan(&id, &senderID, &receiverID, &content, &createdAt); err != nil {
			http.Error(w, "Error reading message data", http.StatusInternalServerError)
			return
		}
		messages = append(messages, map[string]interface{}{
			"id":          id,
			"sender_id":   senderID,
			"receiver_id": receiverID,
			"content":     content,
			"created_at":  createdAt,
		})
	}

	if messages == nil {
		messages = []map[string]interface{}{}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(messages)
}
