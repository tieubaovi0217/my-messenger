package store

import (
	"database/sql"
	"log"
	"time"

	"bmessenger/models"

	_ "github.com/lib/pq"
)

type PostgresStore struct {
	db *sql.DB
}

// NewPostgresStore creates a new PostgreSQL store instance
func NewPostgresStore(dsn string) (*PostgresStore, error) {
	var db *sql.DB
	var err error

	// Wait for PostgreSQL to be ready
	for i := 0; i < 30; i++ {
		db, err = sql.Open("postgres", dsn)
		if err == nil {
			err = db.Ping()
			if err == nil {
				log.Println("Connected to PostgreSQL database")
				return &PostgresStore{db: db}, nil
			}
		}
		log.Printf("Waiting for PostgreSQL database... (%d/30)\n", i+1)
		time.Sleep(2 * time.Second)
	}

	return nil, err
}

// GetAllGroups retrieves all chat groups
func (s *PostgresStore) GetAllGroups() ([]models.ChatGroup, error) {
	rows, err := s.db.Query("SELECT id, name, created_at FROM chat_groups ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	groups := []models.ChatGroup{}
	for rows.Next() {
		var group models.ChatGroup
		if err := rows.Scan(&group.ID, &group.Name, &group.CreatedAt); err != nil {
			return nil, err
		}
		groups = append(groups, group)
	}

	return groups, nil
}

// CreateGroup creates a new chat group
func (s *PostgresStore) CreateGroup(name string) (*models.ChatGroup, error) {
	var id int
	var createdAt time.Time

	err := s.db.QueryRow(
		"INSERT INTO chat_groups (name) VALUES ($1) RETURNING id, created_at",
		name,
	).Scan(&id, &createdAt)

	if err != nil {
		return nil, err
	}

	group := &models.ChatGroup{
		ID:        id,
		Name:      name,
		CreatedAt: createdAt,
	}

	return group, nil
}

// GetMessagesByGroupID retrieves all messages for a specific group
func (s *PostgresStore) GetMessagesByGroupID(groupID int) ([]models.Message, error) {
	rows, err := s.db.Query(
		"SELECT id, group_id, user_name, message, file_url, file_name, file_size, created_at FROM messages WHERE group_id = $1 ORDER BY created_at ASC",
		groupID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	messages := []models.Message{}
	for rows.Next() {
		var msg models.Message
		if err := rows.Scan(&msg.ID, &msg.GroupID, &msg.UserName, &msg.Message, &msg.FileURL, &msg.FileName, &msg.FileSize, &msg.CreatedAt); err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}

	return messages, nil
}

// CreateMessage creates a new message in a group
func (s *PostgresStore) CreateMessage(groupID int, userName, message string, fileURL, fileName *string, fileSize *int64) (*models.Message, error) {
	var id int
	var createdAt time.Time

	err := s.db.QueryRow(
		"INSERT INTO messages (group_id, user_name, message, file_url, file_name, file_size) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id, created_at",
		groupID, userName, message, fileURL, fileName, fileSize,
	).Scan(&id, &createdAt)

	if err != nil {
		return nil, err
	}

	msg := &models.Message{
		ID:       id,
		GroupID:  groupID,
		UserName: userName,
		Message:  message,
		FileURL:  fileURL,
		FileName: fileName,
		FileSize: fileSize,
	}

	return msg, nil
}

// Close closes the database connection
func (s *PostgresStore) Close() error {
	return s.db.Close()
}
