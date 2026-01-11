package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"

	"bmessenger/models"
	"bmessenger/pubsub"
	"bmessenger/s3client"
	"bmessenger/store"
	"bmessenger/websocket"

	"github.com/gorilla/mux"
	ws "github.com/gorilla/websocket"
)

type Handler struct {
	store    store.Store
	hub      *websocket.Hub
	pubsub   *pubsub.RedisPubSub
	s3Client *s3client.S3Client
	upgrader ws.Upgrader
}

func NewHandler(store store.Store, hub *websocket.Hub, redisPubSub *pubsub.RedisPubSub, s3Client *s3client.S3Client) *Handler {
	return &Handler{
		store:    store,
		hub:      hub,
		pubsub:   redisPubSub,
		s3Client: s3Client,
		upgrader: ws.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow all origins for development
			},
		},
	}
}

func (h *Handler) GetGroups(w http.ResponseWriter, r *http.Request) {
	groups, err := h.store.GetAllGroups()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(groups)
}

func (h *Handler) CreateGroup(w http.ResponseWriter, r *http.Request) {
	var req models.CreateGroupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.Name == "" {
		http.Error(w, "Group name is required", http.StatusBadRequest)
		return
	}

	group, err := h.store.CreateGroup(req.Name)
	if err != nil {
		http.Error(w, "Group name already exists", http.StatusConflict)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(group)
}

func (h *Handler) GetMessages(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	groupID, err := strconv.Atoi(vars["groupId"])
	if err != nil {
		http.Error(w, "Invalid group ID", http.StatusBadRequest)
		return
	}

	messages, err := h.store.GetMessagesByGroupID(groupID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(messages)
}

func (h *Handler) SendMessage(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	groupID, err := strconv.Atoi(vars["groupId"])
	if err != nil {
		http.Error(w, "Invalid group ID", http.StatusBadRequest)
		return
	}

	var req models.SendMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.UserName == "" || req.Message == "" {
		http.Error(w, "User name and message are required", http.StatusBadRequest)
		return
	}

	msg, err := h.store.CreateMessage(groupID, req.UserName, req.Message, nil, nil, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Publish message to all connected WebSocket users
	if h.pubsub != nil {
		// Get all active users from the hub
		users := h.hub.GetConnectedUsers()
		if len(users) > 0 {
			// Publish to each user's personal channel
			for _, userName := range users {
				if err := h.pubsub.PublishToUser(userName, *msg); err != nil {
					log.Printf("Failed to publish to user %s: %v", userName, err)
				}
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(msg)
}

func (h *Handler) UploadFile(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	groupID, err := strconv.Atoi(vars["groupId"])
	if err != nil {
		http.Error(w, "Invalid group ID", http.StatusBadRequest)
		return
	}

	// Parse multipart form with 10MB max size
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "File too large (max 10MB)", http.StatusBadRequest)
		return
	}

	userName := r.FormValue("user_name")
	if userName == "" {
		http.Error(w, "User name is required", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Failed to read file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Read file data
	fileData, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Failed to read file data", http.StatusInternalServerError)
		return
	}

	// Check file size
	if len(fileData) > s3client.MaxFileSize {
		http.Error(w, "File size exceeds 10MB limit", http.StatusBadRequest)
		return
	}

	// Upload to S3
	fileURL, err := h.s3Client.UploadFile(header.Filename, fileData, header.Header.Get("Content-Type"))
	if err != nil {
		log.Printf("Failed to upload file to S3: %v", err)
		http.Error(w, "Failed to upload file", http.StatusInternalServerError)
		return
	}

	// Save message with file attachment to database
	fileSize := int64(len(fileData))
	messageText := fmt.Sprintf("📎 Sent a file: %s", header.Filename)
	msg, err := h.store.CreateMessage(groupID, userName, messageText, &fileURL, &header.Filename, &fileSize)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Publish message to all connected WebSocket users
	if h.pubsub != nil {
		users := h.hub.GetConnectedUsers()
		if len(users) > 0 {
			for _, user := range users {
				if err := h.pubsub.PublishToUser(user, *msg); err != nil {
					log.Printf("Failed to publish to user %s: %v", user, err)
				}
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(msg)
}

func (h *Handler) GetActiveUsers(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	_, err := strconv.Atoi(vars["groupId"])
	if err != nil {
		http.Error(w, "Invalid group ID", http.StatusBadRequest)
		return
	}

	// Return all connected users (client will filter by group if needed)
	users := h.hub.GetConnectedUsers()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func (h *Handler) GetAllActiveUsers(w http.ResponseWriter, r *http.Request) {
	// Get all connected users from the WebSocket hub
	users := h.hub.GetConnectedUsers()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func (h *Handler) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	// Get userName from query parameter
	userName := r.URL.Query().Get("userName")
	if userName == "" {
		http.Error(w, "userName query parameter is required", http.StatusBadRequest)
		return
	}

	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket upgrade error:", err)
		return
	}

	client := &websocket.Client{
		Hub:      h.hub,
		Conn:     conn,
		Send:     make(chan *models.Message, 256),
		UserName: userName,
	}

	client.Hub.Register <- client

	go client.WritePump()
	go client.ReadPump()
}

func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("Request: %s %s", r.Method, r.URL.Path)
		log.Printf("Remote Address: %s", r.RemoteAddr)

		// Log all request headers
		log.Println("Headers:")
		for name, values := range r.Header {
			for _, value := range values {
				log.Printf("  %s: %s", name, value)
			}
		}

		// Log query parameters if present
		if len(r.URL.Query()) > 0 {
			log.Println("Query Parameters:")
			for key, values := range r.URL.Query() {
				for _, value := range values {
					log.Printf("  %s: %s", key, value)
				}
			}
		}

		next.ServeHTTP(w, r)
	})
}

func EnableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
