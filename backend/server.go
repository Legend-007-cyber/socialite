package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"social-network/pkg/db/sqlite"
	"social-network/pkg/handlers"
	"social-network/pkg/middleware"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

// -------------------- TYPES --------------------
type Client struct {
	ID     string
	UserID string
	Conn   *websocket.Conn
	Send   chan []byte
}

type WSMessage struct {
	Type       string `json:"type"`
	SenderID   string `json:"sender_id"`
	ReceiverID string `json:"receiver_id"`
	Content    string `json:"content"`
}

// -------------------- HUB --------------------
type Hub struct {
	Clients    map[string]*Client
	Broadcast  chan WSMessage
	Register   chan *Client
	Unregister chan *Client
	mu         sync.RWMutex
}

var hub = &Hub{
	Clients:    make(map[string]*Client),
	Broadcast:  make(chan WSMessage, 256),
	Register:   make(chan *Client),
	Unregister: make(chan *Client),
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.mu.Lock()
			h.Clients[client.UserID] = client
			h.mu.Unlock()
			log.Printf("Client connected: userID=%s", client.UserID)

		case client := <-h.Unregister:
			h.mu.Lock()
			if _, ok := h.Clients[client.UserID]; ok {
				delete(h.Clients, client.UserID)
				close(client.Send)
			}
			h.mu.Unlock()
			log.Printf("Client disconnected: userID=%s", client.UserID)

		case msg := <-h.Broadcast:
			h.mu.RLock()
			if msg.ReceiverID != "" {
				if target, ok := h.Clients[msg.ReceiverID]; ok {
					select {
					case target.Send <- mustMarshal(msg):
					default:
						close(target.Send)
						delete(h.Clients, target.UserID)
					}
				}
			} else {
				for _, client := range h.Clients {
					select {
					case client.Send <- mustMarshal(msg):
					default:
						close(client.Send)
						delete(h.Clients, client.UserID)
					}
				}
			}
			h.mu.RUnlock()
		}
	}
}

// -------------------- UPGRADER --------------------
var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// -------------------- WEBSOCKET HANDLER --------------------
func HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_token")
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var userID string
	err = sqlite.DB.QueryRow(`SELECT user_id FROM sessions WHERE id = ?`, cookie.Value).Scan(&userID)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket upgrade error:", err)
		return
	}

	client := &Client{
		ID:     uuid.New().String(),
		UserID: userID,
		Conn:   conn,
		Send:   make(chan []byte, 256),
	}

	hub.Register <- client

	go client.writePump()
	go client.readPump()
}

// -------------------- READ PUMP --------------------
func (c *Client) readPump() {
	defer func() {
		hub.Unregister <- c
		c.Conn.Close()
	}()

	for {
		var msg WSMessage
		if err := c.Conn.ReadJSON(&msg); err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket read error for user %s: %v", c.UserID, err)
			}
			break
		}

		msg.SenderID = c.UserID

		switch msg.Type {
		case "message":
			messageID := uuid.New().String()
			_, dbErr := sqlite.DB.Exec(
				`INSERT INTO messages (id, sender_id, receiver_id, content) VALUES (?, ?, ?, ?)`,
				messageID, c.UserID, msg.ReceiverID, msg.Content,
			)
			if dbErr != nil {
				log.Println("Failed to persist message:", dbErr)
				continue
			}

			notifID := uuid.New().String()
			sqlite.DB.Exec(
				`INSERT INTO notifications (id, user_id, content) VALUES (?, ?, ?)`,
				notifID, msg.ReceiverID, "You have a new message.",
			)

			hub.Broadcast <- msg

		case "notification":
			hub.Broadcast <- msg

		case "ping":
			c.Send <- mustMarshal(WSMessage{Type: "pong"})
		}
	}
}

// -------------------- WRITE PUMP --------------------
func (c *Client) writePump() {
	defer c.Conn.Close()

	for {
		data, ok := <-c.Send
		if !ok {
			c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
			return
		}
		if err := c.Conn.WriteMessage(websocket.TextMessage, data); err != nil {
			log.Printf("WebSocket write error for user %s: %v", c.UserID, err)
			return
		}
	}
}

// -------------------- SERVER STARTUP --------------------
func StartServer() {
	sqlite.InitDB("./social-network.db")

	go hub.Run()

	mux := http.NewServeMux()

	// -------------------- AUTH ROUTES --------------------
	mux.HandleFunc("/api/auth/register", withMethod("POST", handlers.Register))
	mux.HandleFunc("/api/auth/login", withMethod("POST", handlers.Login))
	mux.HandleFunc("/api/auth/logout", withMethod("POST", middleware.Auth(handlers.Logout)))

	// -------------------- PROFILE ROUTES --------------------
	mux.HandleFunc("/api/profile", middleware.Auth(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handlers.GetProfile(w, r)
		case http.MethodPatch:
			handlers.UpdateProfile(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	// -------------------- POST ROUTES --------------------
	mux.HandleFunc("/api/posts", middleware.Auth(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			handlers.CreatePost(w, r)
		case http.MethodGet:
			handlers.GetMyPosts(w, r)
		case http.MethodDelete:
			handlers.DeletePost(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))
	mux.HandleFunc("/api/posts/feed", withMethod("GET", middleware.Auth(handlers.GetFeed)))

	// -------------------- GROUP ROUTES --------------------
	mux.HandleFunc("/api/groups", middleware.Auth(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			handlers.CreateGroup(w, r)
		case http.MethodGet:
			handlers.GetAllGroups(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))
	mux.HandleFunc("/api/groups/details", withMethod("GET", middleware.Auth(handlers.GetGroupDetails)))
	mux.HandleFunc("/api/groups/join", withMethod("POST", middleware.Auth(handlers.JoinGroup)))
	mux.HandleFunc("/api/groups/leave", withMethod("POST", middleware.Auth(handlers.LeaveGroup)))

	// -------------------- EVENT ROUTES --------------------
	mux.HandleFunc("/api/events", middleware.Auth(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			handlers.CreateEvent(w, r)
		case http.MethodGet:
			handlers.GetGroupEvents(w, r)
		case http.MethodDelete:
			handlers.DeleteEvent(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	// -------------------- MESSAGE ROUTES --------------------
	mux.HandleFunc("/api/messages", middleware.Auth(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			handlers.SendMessage(w, r)
		case http.MethodGet:
			handlers.GetMessages(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	// -------------------- NOTIFICATION ROUTES --------------------
	mux.HandleFunc("/api/notifications", middleware.Auth(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handlers.GetNotifications(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))
	mux.HandleFunc("/api/notifications/read", withMethod("POST", middleware.Auth(handlers.MarkNotificationAsRead)))
	mux.HandleFunc("/api/notifications/read-all", withMethod("POST", middleware.Auth(handlers.MarkAllNotificationsAsRead)))

	// -------------------- FOLLOWER ROUTES --------------------
	mux.HandleFunc("/api/follow", withMethod("POST", middleware.Auth(handlers.SendFollowRequest)))
	mux.HandleFunc("/api/follow/respond", withMethod("POST", middleware.Auth(handlers.RespondToFollowRequest)))
	mux.HandleFunc("/api/unfollow", withMethod("DELETE", middleware.Auth(handlers.UnfollowUser)))
	mux.HandleFunc("/api/followers", withMethod("GET", middleware.Auth(handlers.GetFollowers)))
	mux.HandleFunc("/api/following", withMethod("GET", middleware.Auth(handlers.GetFollowing)))

	// -------------------- SETTINGS ROUTES --------------------
	mux.HandleFunc("/api/settings/password", withMethod("PATCH", middleware.Auth(handlers.ChangePassword)))
	mux.HandleFunc("/api/settings/privacy", withMethod("PATCH", middleware.Auth(handlers.TogglePrivacy)))
	mux.HandleFunc("/api/settings/deactivate", withMethod("DELETE", middleware.Auth(handlers.DeactivateAccount)))

	// -------------------- COMMENT ROUTES --------------------

	mux.HandleFunc("/api/posts/comments", middleware.Auth(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handlers.GetComments(w, r)
		case http.MethodPost:
			handlers.CreateComment(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))
	// mux.HandleFunc("/api/comments", middleware.Auth(func(w http.ResponseWriter, r *http.Request) {
	// 	switch r.Method {
	// 	case http.MethodPost:
	// 		handlers.CreateComment(w, r)
	// 	case http.MethodGet:
	// 		handlers.GetComments(w, r)
	// 	default:
	// 		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	// 	}
	// }))

	// -------------------- EVENT RSVP ROUTE --------------------
	mux.HandleFunc("/api/events/rsvp", withMethod("POST", middleware.Auth(handlers.RSVPEvent)))

	// -------------------- GROUP INVITE ROUTES --------------------
	mux.HandleFunc("/api/groups/invite", withMethod("POST", middleware.Auth(handlers.InviteToGroup)))
	mux.HandleFunc("/api/groups/invite/respond", withMethod("POST", middleware.Auth(handlers.RespondGroupInvite)))
	mux.HandleFunc("/api/groups/members", withMethod("GET", middleware.Auth(handlers.GetGroupMembers)))

	// -------------------- WEBSOCKET ROUTE --------------------
	mux.HandleFunc("/ws", HandleWebSocket)

	log.Println("Server running on http://localhost:8080")
	if err := http.ListenAndServe(":8080", corsMiddleware(mux)); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

// -------------------- HELPERS --------------------

// withMethod wraps a handler to only allow a specific HTTP method
func withMethod(method string, handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		handler(w, r)
	}
}

// corsMiddleware adds CORS headers for frontend integration
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// -------------------- HELPERS --------------------
func mustMarshal(v interface{}) []byte {
	data, err := json.Marshal(v)
	if err != nil {
		log.Printf("Failed to marshal JSON: %v", err)
		return nil
	}
	return data
}
