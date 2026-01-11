package main

import (
	"log"
	"net/http"
	"os"

	"bmessenger/handler"
	"bmessenger/pubsub"
	"bmessenger/s3client"
	"bmessenger/store"
	"bmessenger/websocket"

	"github.com/gorilla/mux"
)

func main() {
	// Get PostgreSQL DSN from environment variable or use default
	dsn := os.Getenv("POSTGRES_DSN")
	if dsn == "" {
		dsn = "host=localhost port=5432 user=chatuser password=chatpassword dbname=chatdb sslmode=disable"
	}

	// Initialize PostgreSQL database store
	db, err := store.NewPostgresStore(dsn)
	if err != nil {
		log.Fatal("Could not connect to PostgreSQL database:", err)
	}
	defer db.Close()

	// Initialize Redis pub/sub (optional - will work without Redis)
	redisPubSub, err := pubsub.NewRedisPubSub("localhost:6379", "", 0)
	if err != nil {
		log.Printf("Warning: Could not connect to Redis: %v", err)
		log.Println("Running without Redis pub/sub (single server mode)")
		redisPubSub = nil
	}

	// Initialize WebSocket hub with Redis pub/sub
	hub := websocket.NewHub(redisPubSub)
	go hub.Run()

	// Initialize S3 client
	s3Endpoint := os.Getenv("S3_ENDPOINT")
	if s3Endpoint == "" {
		s3Endpoint = "http://localhost:4566"
	}
	s3Client, err := s3client.NewS3Client(s3Endpoint)
	if err != nil {
		log.Printf("Warning: Could not initialize S3 client: %v", err)
		log.Println("File upload feature will not be available")
		s3Client = nil
	}

	// Initialize handler
	h := handler.NewHandler(db, hub, redisPubSub, s3Client)

	// Setup routes
	router := mux.NewRouter()
	router.HandleFunc("/api/groups", h.GetGroups).Methods("GET")
	router.HandleFunc("/api/groups", h.CreateGroup).Methods("POST")
	router.HandleFunc("/api/groups/{groupId}/messages", h.GetMessages).Methods("GET")
	router.HandleFunc("/api/groups/{groupId}/messages", h.SendMessage).Methods("POST")
	router.HandleFunc("/api/groups/{groupId}/upload", h.UploadFile).Methods("POST")
	router.HandleFunc("/api/groups/{groupId}/users", h.GetActiveUsers).Methods("GET")
	router.HandleFunc("/api/users/active", h.GetAllActiveUsers).Methods("GET")
	router.HandleFunc("/ws", h.HandleWebSocket)

	// Apply logging middleware and CORS
	// handlerWithMiddleware := handler.LoggingMiddleware(router)
	handlerWithCORS := handler.EnableCORS(router)

	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", handlerWithCORS))
}
