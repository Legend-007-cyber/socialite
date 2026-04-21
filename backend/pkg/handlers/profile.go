package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"social-network/pkg/db/sqlite"
)

// -------------------- GET PROFILE --------------------

func GetProfile(w http.ResponseWriter, r *http.Request) {
	targetID := r.URL.Query().Get("id")
	requestingUserID := r.Context().Value("userID").(string)

	if targetID == "" {
		targetID = requestingUserID
	}

	var profile struct {
		ID          string `json:"id"`
		FirstName   string `json:"first_name"`
		LastName    string `json:"last_name"`
		Email       string `json:"email"`
		DateOfBirth string `json:"date_of_birth"`
		Avatar      string `json:"avatar"`
		AboutMe     string `json:"about_me"`
		IsPublic    int    `json:"is_public"`
		CreatedAt   string `json:"created_at"`
	}

	err := sqlite.DB.QueryRow(
		`SELECT id, first_name, last_name, email, date_of_birth, avatar, about_me, is_public, created_at
		 FROM users WHERE id = ?`, targetID,
	).Scan(
		&profile.ID, &profile.FirstName, &profile.LastName, &profile.Email,
		&profile.DateOfBirth, &profile.Avatar, &profile.AboutMe, &profile.IsPublic, &profile.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// If private and not the owner, check if requester follows
	if profile.IsPublic == 0 && targetID != requestingUserID {
		var count int
		sqlite.DB.QueryRow(
			`SELECT COUNT(*) FROM followers WHERE follower_id = ? AND following_id = ?`,
			requestingUserID, targetID,
		).Scan(&count)
		if count == 0 {
			http.Error(w, "This profile is private", http.StatusForbidden)
			return
		}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(profile)
}

// -------------------- UPDATE PROFILE --------------------

type UpdateProfileRequest struct {
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	DateOfBirth string `json:"date_of_birth"`
	Avatar      string `json:"avatar"`
	AboutMe     string `json:"about_me"`
}

func UpdateProfile(w http.ResponseWriter, r *http.Request) {
	var req UpdateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	userID := r.Context().Value("userID").(string)

	_, err := sqlite.DB.Exec(
		`UPDATE users SET first_name = ?, last_name = ?, date_of_birth = ?, avatar = ?, about_me = ? WHERE id = ?`,
		req.FirstName, req.LastName, req.DateOfBirth, req.Avatar, req.AboutMe, userID,
	)
	if err != nil {
		http.Error(w, "Failed to update profile", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Profile updated successfully"})
}
