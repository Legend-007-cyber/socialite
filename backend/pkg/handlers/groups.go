package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"social-network/pkg/db/sqlite"

	"github.com/google/uuid"
)

// -------------------- CREATE GROUP --------------------

type CreateGroupRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func CreateGroup(w http.ResponseWriter, r *http.Request) {
	var req CreateGroupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	if req.Name == "" {
		http.Error(w, "Group name is required", http.StatusBadRequest)
		return
	}

	userID := r.Context().Value("userID").(string)
	groupID := uuid.New().String()

	_, err := sqlite.DB.Exec(
		`INSERT INTO groups (id, name, description, admin_id) VALUES (?, ?, ?, ?)`,
		groupID, req.Name, req.Description, userID,
	)
	if err != nil {
		http.Error(w, "Failed to create group", http.StatusInternalServerError)
		return
	}

	// Automatically add creator as a member
	_, err = sqlite.DB.Exec(
		`INSERT INTO group_membership (group_id, user_id) VALUES (?, ?)`, groupID, userID,
	)
	if err != nil {
		http.Error(w, "Failed to add admin as member", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"message":  "Group created successfully",
		"group_id": groupID,
	})
}

// -------------------- GET GROUP DETAILS --------------------

func GetGroupDetails(w http.ResponseWriter, r *http.Request) {
	groupID := r.URL.Query().Get("id")

	if groupID == "" {
		http.Error(w, "Group ID is required", http.StatusBadRequest)
		return
	}

	var group struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		Description string `json:"description"`
		AdminID     string `json:"admin_id"`
		CreatedAt   string `json:"created_at"`
	}

	err := sqlite.DB.QueryRow(
		`SELECT id, name, description, admin_id, created_at FROM groups WHERE id = ?`, groupID,
	).Scan(&group.ID, &group.Name, &group.Description, &group.AdminID, &group.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Group not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(group)
}

// -------------------- GET ALL GROUPS --------------------

func GetAllGroups(w http.ResponseWriter, r *http.Request) {
	rows, err := sqlite.DB.Query(
		`SELECT id, name, description, admin_id, created_at FROM groups ORDER BY created_at DESC`,
	)
	if err != nil {
		http.Error(w, "Failed to fetch groups", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var groups []map[string]interface{}
	for rows.Next() {
		var id, name, description, adminID, createdAt string
		if err := rows.Scan(&id, &name, &description, &adminID, &createdAt); err != nil {
			http.Error(w, "Error reading group data", http.StatusInternalServerError)
			return
		}
		groups = append(groups, map[string]interface{}{
			"id":          id,
			"name":        name,
			"description": description,
			"admin_id":    adminID,
			"created_at":  createdAt,
		})
	}

	if groups == nil {
		groups = []map[string]interface{}{}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(groups)
}

// -------------------- JOIN GROUP --------------------

func JoinGroup(w http.ResponseWriter, r *http.Request) {
	groupID := r.URL.Query().Get("id")
	userID := r.Context().Value("userID").(string)

	if groupID == "" {
		http.Error(w, "Group ID is required", http.StatusBadRequest)
		return
	}

	// Check if group exists
	var count int
	sqlite.DB.QueryRow(`SELECT COUNT(*) FROM groups WHERE id = ?`, groupID).Scan(&count)
	if count == 0 {
		http.Error(w, "Group not found", http.StatusNotFound)
		return
	}

	_, err := sqlite.DB.Exec(
		`INSERT OR IGNORE INTO group_membership (group_id, user_id) VALUES (?, ?)`, groupID, userID,
	)
	if err != nil {
		http.Error(w, "Failed to join group", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Joined group successfully"})
}

// -------------------- LEAVE GROUP --------------------

func LeaveGroup(w http.ResponseWriter, r *http.Request) {
	groupID := r.URL.Query().Get("id")
	userID := r.Context().Value("userID").(string)

	if groupID == "" {
		http.Error(w, "Group ID is required", http.StatusBadRequest)
		return
	}

	_, err := sqlite.DB.Exec(
		`DELETE FROM group_membership WHERE group_id = ? AND user_id = ?`, groupID, userID,
	)
	if err != nil {
		http.Error(w, "Failed to leave group", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Left group successfully"})
}

// -------------------- INVITE TO GROUP --------------------

type InviteToGroupRequest struct {
	GroupID string `json:"group_id"`
	UserID  string `json:"user_id"`
}

func InviteToGroup(w http.ResponseWriter, r *http.Request) {
	var req InviteToGroupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	if req.GroupID == "" || req.UserID == "" {
		http.Error(w, "group_id and user_id are required", http.StatusBadRequest)
		return
	}

	inviterID := r.Context().Value("userID").(string)

	// Check that inviter is a member
	var count int
	sqlite.DB.QueryRow(`SELECT COUNT(*) FROM group_membership WHERE group_id = ? AND user_id = ?`, req.GroupID, inviterID).Scan(&count)
	if count == 0 {
		http.Error(w, "You must be a member to invite others", http.StatusForbidden)
		return
	}

	// Check if already a member
	sqlite.DB.QueryRow(`SELECT COUNT(*) FROM group_membership WHERE group_id = ? AND user_id = ?`, req.GroupID, req.UserID).Scan(&count)
	if count > 0 {
		http.Error(w, "User is already a member", http.StatusConflict)
		return
	}

	inviteID := uuid.New().String()
	_, err := sqlite.DB.Exec(
		`INSERT OR IGNORE INTO group_invites (id, group_id, inviter_id, invitee_id) VALUES (?, ?, ?, ?)`,
		inviteID, req.GroupID, inviterID, req.UserID,
	)
	if err != nil {
		http.Error(w, "Failed to send invitation", http.StatusInternalServerError)
		return
	}

	// Create notification for the invitee
	notifID := uuid.New().String()
	sqlite.DB.Exec(
		`INSERT INTO notifications (id, user_id, content) VALUES (?, ?, ?)`,
		notifID, req.UserID, "You have been invited to join a group.",
	)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "Invitation sent"})
}

// -------------------- RESPOND TO GROUP INVITE --------------------

type RespondGroupInviteRequest struct {
	InviteID string `json:"invite_id"`
	Action   string `json:"action"` // "accept" | "decline"
}

func RespondGroupInvite(w http.ResponseWriter, r *http.Request) {
	var req RespondGroupInviteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	if req.InviteID == "" || (req.Action != "accept" && req.Action != "decline") {
		http.Error(w, "invite_id and valid action (accept/decline) are required", http.StatusBadRequest)
		return
	}

	userID := r.Context().Value("userID").(string)

	// Get the invite
	var groupID, inviteeID string
	err := sqlite.DB.QueryRow(
		`SELECT group_id, invitee_id FROM group_invites WHERE id = ?`, req.InviteID,
	).Scan(&groupID, &inviteeID)
	if err != nil {
		http.Error(w, "Invite not found", http.StatusNotFound)
		return
	}

	if inviteeID != userID {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	status := "declined"
	if req.Action == "accept" {
		status = "accepted"
		// Add to group membership
		sqlite.DB.Exec(
			`INSERT OR IGNORE INTO group_membership (group_id, user_id) VALUES (?, ?)`, groupID, userID,
		)
	}

	sqlite.DB.Exec(`UPDATE group_invites SET status = ? WHERE id = ?`, status, req.InviteID)

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Invite " + status})
}

// -------------------- GET GROUP MEMBERS --------------------

func GetGroupMembers(w http.ResponseWriter, r *http.Request) {
	groupID := r.URL.Query().Get("id")
	if groupID == "" {
		http.Error(w, "Group ID is required", http.StatusBadRequest)
		return
	}

	rows, err := sqlite.DB.Query(`
		SELECT u.id, u.first_name, u.last_name, u.avatar, u.nickname
		FROM group_membership gm
		JOIN users u ON u.id = gm.user_id
		WHERE gm.group_id = ?
	`, groupID)
	if err != nil {
		http.Error(w, "Failed to fetch members", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var members []map[string]interface{}
	for rows.Next() {
		var id, firstName, lastName string
		var avatar, nickname *string
		if err := rows.Scan(&id, &firstName, &lastName, &avatar, &nickname); err != nil {
			http.Error(w, "Error reading member data", http.StatusInternalServerError)
			return
		}
		avatarStr := ""
		if avatar != nil {
			avatarStr = *avatar
		}
		nicknameStr := ""
		if nickname != nil {
			nicknameStr = *nickname
		}
		members = append(members, map[string]interface{}{
			"id":         id,
			"first_name": firstName,
			"last_name":  lastName,
			"avatar":     avatarStr,
			"nickname":   nicknameStr,
		})
	}

	if members == nil {
		members = []map[string]interface{}{}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(members)
}
