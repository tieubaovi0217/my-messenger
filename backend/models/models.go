package models

import "time"

type ChatGroup struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type Message struct {
	ID        int       `json:"id"`
	GroupID   int       `json:"group_id"`
	UserName  string    `json:"user_name"`
	Message   string    `json:"message"`
	FileURL   *string   `json:"file_url,omitempty"`
	FileName  *string   `json:"file_name,omitempty"`
	FileSize  *int64    `json:"file_size,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateGroupRequest struct {
	Name string `json:"name"`
}

type SendMessageRequest struct {
	UserName string `json:"user_name"`
	Message  string `json:"message"`
}
