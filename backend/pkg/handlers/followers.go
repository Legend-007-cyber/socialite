package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"social-network/pkg/db/sqlite"

	"github.com/google/uuid"
)

// -------------------- SEND FOLLOW REQUEST --------------------

type FollowRequestBody struct {
	ReceiverID string `json:"receiver_id"`
}

func SendFollowRequest(w http.ResponseWriter, r *http.Request) {
	var req FollowRequestBody
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	if req.ReceiverID == "" {
		http.Error(w, "receiver_id is required", http.StatusBadRequest)
		return
	}

	senderID := r.Context().Value("userID").(string)

	if senderID == req.ReceiverID {
		http.Error(w, "You cannot follow yourself", http.StatusBadRequest)
		return
	}

	var isPublic int
	err := sqlite.DB.QueryRow(`SELECT is_public FROM users WHERE id = ?`, req.ReceiverID).Scan(&isPublic)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	if isPublic == 1 {
		// Public profile: follow directly
		followID := uuid.New().String()
		_, err = sqlite.DB.Exec(
			`INSERT OR IGNORE INTO followers (id, follower_id, following_id) VALUES (?, ?, ?)`,
			followID, senderID, req.ReceiverID,
		)
		if err != nil {
			http.Error(w, "Failed to follow user", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"message": "Now following user"})
		return
	}

	// Private profile: create follow request
	requestID := uuid.New().String()
	_, err = sqlite.DB.Exec(
		`INSERT INTO follow_requests (id, sender_id, receiver_id) VALUES (?, ?, ?)`,
		requestID, senderID, req.ReceiverID,
	)
	if err != nil {
		http.Error(w, "Failed to send follow request", http.StatusInternalServerError)
		return
	}

	// Notify the receiver
	CreateNotification(req.ReceiverID, "You have a new follow request.")

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Follow request sent"})
}

// -------------------- RESPOND TO FOLLOW REQUEST --------------------

type RespondFollowBody struct {
	RequestID string `json:"request_id"`
	Action    string `json:"action"` // "accept" or "reject"
}

func RespondToFollowRequest(w http.ResponseWriter, r *http.Request) {
	var req RespondFollowBody
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	if req.RequestID == "" || (req.Action != "accept" && req.Action != "reject") {
		http.Error(w, "Valid request_id and action (accept/reject) are required", http.StatusBadRequest)
		return
	}

	userID := r.Context().Value("userID").(string)

	var senderID, receiverID string
	err := sqlite.DB.QueryRow(
		`SELECT sender_id, receiver_id FROM follow_requests WHERE id = ? AND receiver_id = ?`,
		req.RequestID, userID,
	).Scan(&senderID, &receiverID)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Follow request not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	if req.Action == "accept" {
		followID := uuid.New().String()
		_, err = sqlite.DB.Exec(
			`INSERT OR IGNORE INTO followers (id, follower_id, following_id) VALUES (?, ?, ?)`,
			followID, senderID, receiverID,
		)
		if err != nil {
			http.Error(w, "Failed to create follower relationship", http.StatusInternalServerError)
			return
		}
		CreateNotification(senderID, "Your follow request was accepted.")
	}

	status := req.Action + "ed"
	_, err = sqlite.DB.Exec(
		`UPDATE follow_requests SET status = ? WHERE id = ?`, status, req.RequestID,
	)
	if err != nil {
		http.Error(w, "Failed to update follow request", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Follow request " + status})
}

// -------------------- UNFOLLOW USER --------------------

func UnfollowUser(w http.ResponseWriter, r *http.Request) {
	targetID := r.URL.Query().Get("id")
	userID := r.Context().Value("userID").(string)

	if targetID == "" {
		http.Error(w, "Target user ID is required", http.StatusBadRequest)
		return
	}

	_, err := sqlite.DB.Exec(
		`DELETE FROM followers WHERE follower_id = ? AND following_id = ?`, userID, targetID,
	)
	if err != nil {
		http.Error(w, "Failed to unfollow user", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Unfollowed successfully"})
}

// -------------------- GET FOLLOWERS --------------------

func GetFollowers(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("id")
	if userID == "" {
		userID = r.Context().Value("userID").(string)
	}

	rows, err := sqlite.DB.Query(`
		SELECT u.id, u.first_name, u.last_name, u.avatar
		FROM followers f
		JOIN users u ON f.follower_id = u.id
		WHERE f.following_id = ?
		ORDER BY f.created_at DESC
	`, userID)
	if err != nil {
		http.Error(w, "Failed to fetch followers", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var followers []map[string]interface{}
	for rows.Next() {
		var id, firstName, lastName, avatar string
		if err := rows.Scan(&id, &firstName, &lastName, &avatar); err != nil {
			http.Error(w, "Error reading follower data", http.StatusInternalServerError)
			return
		}
		followers = append(followers, map[string]interface{}{
			"id":         id,
			"first_name": firstName,
			"last_name":  lastName,
			"avatar":     avatar,
		})
	}

	if followers == nil {
		followers = []map[string]interface{}{}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(followers)
}

// -------------------- GET FOLLOWING --------------------

func GetFollowing(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("id")
	if userID == "" {
		userID = r.Context().Value("userID").(string)
	}

	rows, err := sqlite.DB.Query(`
		SELECT u.id, u.first_name, u.last_name, u.avatar
		FROM followers f
		JOIN users u ON f.following_id = u.id
		WHERE f.follower_id = ?
		ORDER BY f.created_at DESC
	`, userID)
	if err != nil {
		http.Error(w, "Failed to fetch following list", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var following []map[string]interface{}
	for rows.Next() {
		var id, firstName, lastName, avatar string
		if err := rows.Scan(&id, &firstName, &lastName, &avatar); err != nil {
			http.Error(w, "Error reading following data", http.StatusInternalServerError)
			return
		}
		following = append(following, map[string]interface{}{
			"id":         id,
			"first_name": firstName,
			"last_name":  lastName,
			"avatar":     avatar,
		})
	}

	if following == nil {
		following = []map[string]interface{}{}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(following)
}
