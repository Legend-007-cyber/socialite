package handlers

import (
	"encoding/json"
	"net/http"

	"social-network/pkg/db/sqlite"

	"github.com/google/uuid"
)

// -------------------- CREATE NOTIFICATION (internal use) --------------------

func CreateNotification(userID, content string) error {
	notificationID := uuid.New().String()
	_, err := sqlite.DB.Exec(
		`INSERT INTO notifications (id, user_id, content) VALUES (?, ?, ?)`,
		notificationID, userID, content,
	)
	return err
}

// -------------------- GET NOTIFICATIONS --------------------

func GetNotifications(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)

	rows, err := sqlite.DB.Query(
		`SELECT id, content, is_read, created_at FROM notifications WHERE user_id = ? ORDER BY created_at DESC`,
		userID,
	)
	if err != nil {
		http.Error(w, "Failed to fetch notifications", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var notifications []map[string]interface{}
	for rows.Next() {
		var id, content, createdAt string
		var isRead int
		if err := rows.Scan(&id, &content, &isRead, &createdAt); err != nil {
			http.Error(w, "Error reading notification data", http.StatusInternalServerError)
			return
		}
		notifications = append(notifications, map[string]interface{}{
			"id":         id,
			"content":    content,
			"is_read":    isRead == 1,
			"created_at": createdAt,
		})
	}

	if notifications == nil {
		notifications = []map[string]interface{}{}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(notifications)
}

// -------------------- MARK NOTIFICATION AS READ --------------------

func MarkNotificationAsRead(w http.ResponseWriter, r *http.Request) {
	notificationID := r.URL.Query().Get("id")
	userID := r.Context().Value("userID").(string)

	if notificationID == "" {
		http.Error(w, "Notification ID is required", http.StatusBadRequest)
		return
	}

	result, err := sqlite.DB.Exec(
		`UPDATE notifications SET is_read = 1 WHERE id = ? AND user_id = ?`,
		notificationID, userID,
	)
	if err != nil {
		http.Error(w, "Failed to mark notification as read", http.StatusInternalServerError)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "Notification not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Notification marked as read"})
}

// -------------------- MARK ALL NOTIFICATIONS AS READ --------------------

func MarkAllNotificationsAsRead(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)

	_, err := sqlite.DB.Exec(
		`UPDATE notifications SET is_read = 1 WHERE user_id = ?`, userID,
	)
	if err != nil {
		http.Error(w, "Failed to mark all notifications as read", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "All notifications marked as read"})
}
