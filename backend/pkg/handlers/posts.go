package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"social-network/pkg/db/sqlite"

	"github.com/google/uuid"
)

// -------------------- CREATE POST --------------------

type CreatePostRequest struct {
	Content string `json:"content"`
	Privacy string `json:"privacy"` // "public", "private", "almost_private"
}

func CreatePost(w http.ResponseWriter, r *http.Request) {
	var req CreatePostRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	if req.Content == "" {
		http.Error(w, "Content cannot be empty", http.StatusBadRequest)
		return
	}

	if req.Privacy == "" {
		req.Privacy = "public"
	}

	userID := r.Context().Value("userID").(string)
	postID := uuid.New().String()

	_, err := sqlite.DB.Exec(
		`INSERT INTO posts (id, user_id, content, privacy) VALUES (?, ?, ?, ?)`,
		postID, userID, req.Content, req.Privacy,
	)
	if err != nil {
		http.Error(w, "Failed to create post", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Post created successfully",
		"post_id": postID,
	})
}

// -------------------- GET MY POSTS --------------------

func GetMyPosts(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)

	rows, err := sqlite.DB.Query(
		`SELECT id, content, privacy, created_at FROM posts WHERE user_id = ? ORDER BY created_at DESC`, userID,
	)
	if err != nil {
		http.Error(w, "Failed to fetch posts", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var posts []map[string]interface{}
	for rows.Next() {
		var id, content, privacy, createdAt string
		if err := rows.Scan(&id, &content, &privacy, &createdAt); err != nil {
			http.Error(w, "Error reading post data", http.StatusInternalServerError)
			return
		}
		posts = append(posts, map[string]interface{}{
			"id":         id,
			"content":    content,
			"privacy":    privacy,
			"created_at": createdAt,
		})
	}

	if posts == nil {
		posts = []map[string]interface{}{}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(posts)
}

// -------------------- GET FEED --------------------

func GetFeed(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(string)

	rows, err := sqlite.DB.Query(`
		SELECT p.id, p.user_id, p.content, p.privacy, p.created_at
		FROM posts p
		WHERE p.privacy = 'public'
		   OR p.user_id = ?
		   OR (p.privacy = 'private' AND p.user_id IN (
			   SELECT following_id FROM followers WHERE follower_id = ?
		   ))
		ORDER BY p.created_at DESC
		LIMIT 50
	`, userID, userID)
	if err != nil {
		http.Error(w, "Failed to fetch feed", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var posts []map[string]interface{}
	for rows.Next() {
		var id, postUserID, content, privacy, createdAt string
		if err := rows.Scan(&id, &postUserID, &content, &privacy, &createdAt); err != nil {
			http.Error(w, "Error reading feed data", http.StatusInternalServerError)
			return
		}
		posts = append(posts, map[string]interface{}{
			"id":         id,
			"user_id":    postUserID,
			"content":    content,
			"privacy":    privacy,
			"created_at": createdAt,
		})
	}

	if posts == nil {
		posts = []map[string]interface{}{}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(posts)
}

// -------------------- DELETE POST --------------------

func DeletePost(w http.ResponseWriter, r *http.Request) {
	postID := r.URL.Query().Get("id")
	userID := r.Context().Value("userID").(string)

	if postID == "" {
		http.Error(w, "Post ID is required", http.StatusBadRequest)
		return
	}

	// Verify ownership
	var ownerID string
	err := sqlite.DB.QueryRow(`SELECT user_id FROM posts WHERE id = ?`, postID).Scan(&ownerID)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Post not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	if ownerID != userID {
		http.Error(w, "Forbidden: you do not own this post", http.StatusForbidden)
		return
	}

	_, err = sqlite.DB.Exec(`DELETE FROM posts WHERE id = ?`, postID)
	if err != nil {
		http.Error(w, "Failed to delete post", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Post deleted successfully"})
}
