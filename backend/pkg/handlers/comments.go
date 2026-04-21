package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"social-network/pkg/db/sqlite"

	"github.com/google/uuid"
)

// -------------------- CREATE COMMENT --------------------

type CreateCommentRequest struct {
	PostID  string `json:"post_id"`
	Content string `json:"content"`
}

func CreateComment(w http.ResponseWriter, r *http.Request) {
	postID := r.URL.Query().Get("post_id")
	if postID == "" {
		http.Error(w, "post_id is required", http.StatusBadRequest)
		return
	}

	var req CreateCommentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	if req.PostID == "" || req.Content == "" {
		http.Error(w, "post_id and content are required", http.StatusBadRequest)
		return
	}

	userID := r.Context().Value("userID").(string)
	commentID := uuid.New().String()

	_, err := sqlite.DB.Exec(
		`INSERT INTO comments (id, post_id, user_id, content) VALUES (?, ?, ?, ?)`,
		commentID, req.PostID, userID, req.Content,
	)
	if err != nil {
		log.Printf("Failed to create comment: %v", err)
		http.Error(w, "Failed to create comment", http.StatusInternalServerError)
		return
	}

	// Return the created comment with user info
	var comment struct {
		ID        string `json:"id"`
		PostID    string `json:"post_id"`
		UserID    string `json:"user_id"`
		Content   string `json:"content"`
		CreatedAt string `json:"created_at"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Avatar    string `json:"avatar"`
	}

	err = sqlite.DB.QueryRow(`
		SELECT c.id, c.post_id, c.user_id, c.content, c.created_at,
		       u.first_name, u.last_name, COALESCE(u.avatar, '')
		FROM comments c
		JOIN users u ON u.id = c.user_id
		WHERE c.id = ?
	`, commentID).Scan(&comment.ID, &comment.PostID, &comment.UserID, &comment.Content, &comment.CreatedAt, &comment.FirstName, &comment.LastName, &comment.Avatar)

	if err != nil {
		// Still return success, just without the full comment data
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{
			"message":    "Comment created successfully",
			"comment_id": commentID,
		})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(comment)
}

// type CreateCommentRequest struct {
// 	PostID  string `json:"post_id"`
// 	Content string `json:"content"`
// }

// func CreateComment(w http.ResponseWriter, r *http.Request) {
// 	var req CreateCommentRequest
// 	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
// 		http.Error(w, "Invalid input", http.StatusBadRequest)
// 		return
// 	}

// 	if req.PostID == "" || req.Content == "" {
// 		http.Error(w, "post_id and content are required", http.StatusBadRequest)
// 		return
// 	}

// 	userID := r.Context().Value("userID").(string)
// 	commentID := uuid.New().String()

// 	_, err := sqlite.DB.Exec(
// 		`INSERT INTO comments (id, post_id, user_id, content) VALUES (?, ?, ?, ?)`,
// 		commentID, req.PostID, userID, req.Content,
// 	)
// 	if err != nil {
// 		http.Error(w, "Failed to create comment", http.StatusInternalServerError)
// 		return
// 	}

// 	w.WriteHeader(http.StatusCreated)
// 	json.NewEncoder(w).Encode(map[string]string{
// 		"message":    "Comment created successfully",
// 		"comment_id": commentID,
// 	})
// }

// -------------------- GET COMMENTS --------------------

func GetComments(w http.ResponseWriter, r *http.Request) {
	postID := r.URL.Query().Get("post_id")
	if postID == "" {
		http.Error(w, "post_id is required", http.StatusBadRequest)
		return
	}

	rows, err := sqlite.DB.Query(`
		SELECT c.id, c.post_id, c.user_id, c.content, c.created_at,
		       u.first_name, u.last_name, COALESCE(u.avatar, '')
		FROM comments c
		JOIN users u ON u.id = c.user_id
		WHERE c.post_id = ?
		ORDER BY c.created_at ASC
	`, postID)
	if err != nil {
		log.Printf("Failed to fetch comments: %v", err)
		http.Error(w, "Failed to fetch comments", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var comments []map[string]interface{}
	for rows.Next() {
		var id, pID, uID, content, createdAt, firstName, lastName, avatar string
		if err := rows.Scan(&id, &pID, &uID, &content, &createdAt, &firstName, &lastName, &avatar); err != nil {
			log.Printf("Error scanning comment: %v", err)
			continue
		}
		comments = append(comments, map[string]interface{}{
			"id":         id,
			"post_id":    pID,
			"user_id":    uID,
			"content":    content,
			"created_at": createdAt,
			"first_name": firstName,
			"last_name":  lastName,
			"avatar":     avatar,
		})
	}

	if comments == nil {
		comments = []map[string]interface{}{}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(comments)
}

// func GetComments(w http.ResponseWriter, r *http.Request) {
// 	postID := r.URL.Query().Get("post_id")
// 	if postID == "" {
// 		http.Error(w, "post_id is required", http.StatusBadRequest)
// 		return
// 	}

// 	rows, err := sqlite.DB.Query(`
// 		SELECT c.id, c.post_id, c.user_id, c.content, c.created_at,
// 		       u.first_name, u.last_name, u.avatar
// 		FROM comments c
// 		JOIN users u ON u.id = c.user_id
// 		WHERE c.post_id = ?
// 		ORDER BY c.created_at ASC
// 	`, postID)
// 	if err != nil {
// 		http.Error(w, "Failed to fetch comments", http.StatusInternalServerError)
// 		return
// 	}
// 	defer rows.Close()

// 	var comments []map[string]interface{}
// 	for rows.Next() {
// 		var id, pID, uID, content, createdAt, firstName, lastName string
// 		var avatar *string
// 		if err := rows.Scan(&id, &pID, &uID, &content, &createdAt, &firstName, &lastName, &avatar); err != nil {
// 			http.Error(w, "Error reading comment data", http.StatusInternalServerError)
// 			return
// 		}
// 		avatarStr := ""
// 		if avatar != nil {
// 			avatarStr = *avatar
// 		}
// 		comments = append(comments, map[string]interface{}{
// 			"id":         id,
// 			"post_id":    pID,
// 			"user_id":    uID,
// 			"content":    content,
// 			"created_at": createdAt,
// 			"first_name": firstName,
// 			"last_name":  lastName,
// 			"avatar":     avatarStr,
// 		})
// 	}

// 	if comments == nil {
// 		comments = []map[string]interface{}{}
// 	}

// 	w.WriteHeader(http.StatusOK)
// 	json.NewEncoder(w).Encode(comments)
// }
