package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"social-network/pkg/db/sqlite"

	"golang.org/x/crypto/bcrypt"
)

// -------------------- CHANGE PASSWORD --------------------

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

func ChangePassword(w http.ResponseWriter, r *http.Request) {
	var req ChangePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	if req.OldPassword == "" || req.NewPassword == "" {
		http.Error(w, "old_password and new_password are required", http.StatusBadRequest)
		return
	}

	if len(req.NewPassword) < 6 {
		http.Error(w, "New password must be at least 6 characters", http.StatusBadRequest)
		return
	}

	userID := r.Context().Value("userID").(string)

	var currentHash string
	err := sqlite.DB.QueryRow(`SELECT password FROM users WHERE id = ?`, userID).Scan(&currentHash)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(currentHash), []byte(req.OldPassword)); err != nil {
		http.Error(w, "Incorrect current password", http.StatusUnauthorized)
		return
	}

	newHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Failed to hash new password", http.StatusInternalServerError)
		return
	}

	_, err = sqlite.DB.Exec(`UPDATE users SET password = ? WHERE id = ?`, string(newHash), userID)
	if err != nil {
		http.Error(w, "Failed to update password", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Password updated successfully"})
}

// -------------------- TOGGLE PRIVACY --------------------

func TogglePrivacy(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)

	var isPublic int
	err := sqlite.DB.QueryRow(`SELECT is_public FROM users WHERE id = ?`, userID).Scan(&isPublic)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	newPrivacy := 1
	if isPublic == 1 {
		newPrivacy = 0
	}

	_, err = sqlite.DB.Exec(`UPDATE users SET is_public = ? WHERE id = ?`, newPrivacy, userID)
	if err != nil {
		http.Error(w, "Failed to update privacy setting", http.StatusInternalServerError)
		return
	}

	privacyStatus := "public"
	if newPrivacy == 0 {
		privacyStatus = "private"
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message":   "Privacy setting updated",
		"is_public": privacyStatus,
	})
}

// -------------------- DEACTIVATE ACCOUNT --------------------

func DeactivateAccount(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)

	// Delete sessions first
	sqlite.DB.Exec(`DELETE FROM sessions WHERE user_id = ?`, userID)

	_, err := sqlite.DB.Exec(`DELETE FROM users WHERE id = ?`, userID)
	if err != nil {
		http.Error(w, "Failed to deactivate account", http.StatusInternalServerError)
		return
	}

	// Clear the session cookie
	http.SetCookie(w, &http.Cookie{
		Name:   "session_token",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Account deactivated successfully"})
}
