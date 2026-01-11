package pubsub

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"bmessenger/models"

	"github.com/redis/go-redis/v9"
)

type RedisPubSub struct {
	client *redis.Client
	ctx    context.Context
}

// NewRedisPubSub creates a new Redis pub/sub client
func NewRedisPubSub(addr, password string, db int) (*RedisPubSub, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	ctx := context.Background()

	// Test connection
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	log.Println("Connected to Redis")

	return &RedisPubSub{
		client: client,
		ctx:    ctx,
	}, nil
}

// PublishToUser publishes a message to a specific user's channel
func (r *RedisPubSub) PublishToUser(userName string, message models.Message) error {
	channel := fmt.Sprintf("chat:user:%s", userName)

	data, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	return r.client.Publish(r.ctx, channel, data).Err()
}

// SubscribeToUser subscribes to a specific user's channel
func (r *RedisPubSub) SubscribeToUser(userName string, handler func(*models.Message)) error {
	channel := fmt.Sprintf("chat:user:%s", userName)

	pubsub := r.client.Subscribe(r.ctx, channel)
	defer pubsub.Close()

	ch := pubsub.Channel()

	log.Printf("User %s subscribed to Redis channel: %s", userName, channel)

	for msg := range ch {
		var message models.Message
		if err := json.Unmarshal([]byte(msg.Payload), &message); err != nil {
			log.Printf("Error unmarshaling message: %v", err)
			continue
		}

		handler(&message)
	}

	return nil
}

// AddUserToGroup adds a user to a group's active users set
func (r *RedisPubSub) AddUserToGroup(groupID int, userName string) error {
	key := fmt.Sprintf("group:%d:users", groupID)
	return r.client.SAdd(r.ctx, key, userName).Err()
}

// RemoveUserFromGroup removes a user from a group's active users set
func (r *RedisPubSub) RemoveUserFromGroup(groupID int, userName string) error {
	key := fmt.Sprintf("group:%d:users", groupID)
	return r.client.SRem(r.ctx, key, userName).Err()
}

// GetGroupUsers retrieves all active users in a group
func (r *RedisPubSub) GetGroupUsers(groupID int) ([]string, error) {
	key := fmt.Sprintf("group:%d:users", groupID)
	return r.client.SMembers(r.ctx, key).Result()
}

// GetAllActiveUsers retrieves all active users across all groups
func (r *RedisPubSub) GetAllActiveUsers() ([]string, error) {
	// Get all group keys
	keys, err := r.client.Keys(r.ctx, "group:*:users").Result()
	if err != nil {
		return nil, err
	}

	// Use a map to deduplicate users
	userMap := make(map[string]bool)
	for _, key := range keys {
		users, err := r.client.SMembers(r.ctx, key).Result()
		if err != nil {
			continue
		}
		for _, user := range users {
			userMap[user] = true
		}
	}

	// Convert map to slice
	var result []string
	for user := range userMap {
		result = append(result, user)
	}
	return result, nil
}

// Close closes the Redis connection
func (r *RedisPubSub) Close() error {
	return r.client.Close()
}
