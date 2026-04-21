package middleware

import (
	"context"
	"database/sql"
	"net/http"
	"social-network/pkg/db/sqlite"
)

func Auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_token")
		if err != nil {
			http.Error(w, "Unauthorized: missing session cookie", http.StatusUnauthorized)
			return
		}

		sessionToken := cookie.Value

		var userID string
		err = sqlite.DB.QueryRow(`SELECT user_id FROM sessions WHERE id = ?`, sessionToken).Scan(&userID)
		if err != nil {
			if err == sql.ErrNoRows {
				http.Error(w, "Unauthorized: invalid or expired session", http.StatusUnauthorized)
				return
			}
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		ctx := context.WithValue(r.Context(), "userID", userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}
