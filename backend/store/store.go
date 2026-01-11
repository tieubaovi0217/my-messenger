package store

import "bmessenger/models"

// Store defines the interface for all database operations
type Store interface {
	// Group operations
	GetAllGroups() ([]models.ChatGroup, error)
	CreateGroup(name string) (*models.ChatGroup, error)

	// Message operations
	GetMessagesByGroupID(groupID int) ([]models.Message, error)
	CreateMessage(groupID int, userName, message string, fileURL, fileName *string, fileSize *int64) (*models.Message, error)

	// Utility
	Close() error
}
