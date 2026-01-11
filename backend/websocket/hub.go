package websocket

import (
	"log"
	"sync"

	"bmessenger/models"
	"bmessenger/pubsub"
)

type Hub struct {
	Clients    map[string]*Client // userName -> client
	Register   chan *Client
	Unregister chan *Client
	mutex      sync.RWMutex
	pubsub     *pubsub.RedisPubSub
}

func NewHub(redisPubSub *pubsub.RedisPubSub) *Hub {
	return &Hub{
		Clients:    make(map[string]*Client),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
		pubsub:     redisPubSub,
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.mutex.Lock()
			h.Clients[client.UserName] = client
			h.mutex.Unlock()

			log.Printf("User %s connected via WebSocket", client.UserName)

			// Start Redis subscriber for this user
			if h.pubsub != nil {
				go h.subscribeToUserChannel(client.UserName)
			}

		case client := <-h.Unregister:
			h.mutex.Lock()
			if _, ok := h.Clients[client.UserName]; ok {
				delete(h.Clients, client.UserName)
				close(client.Send)
				log.Printf("User %s disconnected from WebSocket", client.UserName)
			}
			h.mutex.Unlock()
		}
	}
}

func (h *Hub) subscribeToUserChannel(userName string) {
	handler := func(message *models.Message) {
		h.mutex.RLock()
		client, ok := h.Clients[userName]
		h.mutex.RUnlock()

		if ok {
			select {
			case client.Send <- message:
			default:
				log.Printf("Failed to send message to user %s, buffer full", userName)
			}
		}
	}

	if err := h.pubsub.SubscribeToUser(userName, handler); err != nil {
		log.Printf("Redis subscription error for user %s: %v", userName, err)
	}
}

// GetConnectedUsers returns a list of all currently connected users
func (h *Hub) GetConnectedUsers() []string {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	users := make([]string, 0, len(h.Clients))
	for userName := range h.Clients {
		users = append(users, userName)
	}
	return users
}
