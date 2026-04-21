package handlers

import (
	"encoding/json"
	"net/http"

	"social-network/pkg/db/sqlite"

	"github.com/google/uuid"
)

// -------------------- CREATE EVENT --------------------

type CreateEventRequest struct {
	GroupID     string `json:"group_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	EventDate   string `json:"event_date"` // Format: "2006-01-02 15:04:05"
}

func CreateEvent(w http.ResponseWriter, r *http.Request) {
	var req CreateEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	if req.GroupID == "" || req.Name == "" || req.EventDate == "" {
		http.Error(w, "group_id, name, and event_date are required", http.StatusBadRequest)
		return
	}

	eventID := uuid.New().String()
	_, err := sqlite.DB.Exec(
		`INSERT INTO events (id, group_id, name, description, event_date) VALUES (?, ?, ?, ?, ?)`,
		eventID, req.GroupID, req.Name, req.Description, req.EventDate,
	)
	if err != nil {
		http.Error(w, "Failed to create event", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"message":  "Event created successfully",
		"event_id": eventID,
	})
}

// -------------------- GET GROUP EVENTS --------------------

func GetGroupEvents(w http.ResponseWriter, r *http.Request) {
	groupID := r.URL.Query().Get("id")

	if groupID == "" {
		http.Error(w, "Group ID is required", http.StatusBadRequest)
		return
	}

	rows, err := sqlite.DB.Query(
		`SELECT id, name, description, event_date, created_at FROM events WHERE group_id = ? ORDER BY event_date ASC`,
		groupID,
	)
	if err != nil {
		http.Error(w, "Failed to fetch events", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var events []map[string]interface{}
	for rows.Next() {
		var id, name, description, eventDate, createdAt string
		if err := rows.Scan(&id, &name, &description, &eventDate, &createdAt); err != nil {
			http.Error(w, "Error reading event data", http.StatusInternalServerError)
			return
		}
		events = append(events, map[string]interface{}{
			"id":          id,
			"name":        name,
			"description": description,
			"event_date":  eventDate,
			"created_at":  createdAt,
		})
	}

	if events == nil {
		events = []map[string]interface{}{}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(events)
}

// -------------------- DELETE EVENT --------------------

func DeleteEvent(w http.ResponseWriter, r *http.Request) {
	eventID := r.URL.Query().Get("id")
	userID := r.Context().Value("userID").(string)

	if eventID == "" {
		http.Error(w, "Event ID is required", http.StatusBadRequest)
		return
	}

	// Verify that the user is the group admin
	var adminID string
	err := sqlite.DB.QueryRow(
		`SELECT g.admin_id FROM events e
		 JOIN groups g ON e.group_id = g.id
		 WHERE e.id = ?`, eventID,
	).Scan(&adminID)
	if err != nil {
		http.Error(w, "Event not found", http.StatusNotFound)
		return
	}

	if adminID != userID {
		http.Error(w, "Forbidden: only the group admin can delete events", http.StatusForbidden)
		return
	}

	_, err = sqlite.DB.Exec(`DELETE FROM events WHERE id = ?`, eventID)
	if err != nil {
		http.Error(w, "Failed to delete event", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Event deleted successfully"})
}

// -------------------- RSVP EVENT --------------------

type RSVPEventRequest struct {
	EventID string `json:"event_id"`
	Status  string `json:"status"` // "going" | "not_going"
}

func RSVPEvent(w http.ResponseWriter, r *http.Request) {
	var req RSVPEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	if req.EventID == "" || (req.Status != "going" && req.Status != "not_going") {
		http.Error(w, "event_id and valid status (going/not_going) are required", http.StatusBadRequest)
		return
	}

	userID := r.Context().Value("userID").(string)

	_, err := sqlite.DB.Exec(`
		INSERT INTO event_responses (event_id, user_id, response)
		VALUES (?, ?, ?)
		ON CONFLICT(event_id, user_id) DO UPDATE SET response = excluded.response
	`, req.EventID, userID, req.Status)
	if err != nil {
		http.Error(w, "Failed to save RSVP", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "RSVP saved"})
}
