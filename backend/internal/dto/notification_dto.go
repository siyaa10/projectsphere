package dto

import (
	"time"

	"github.com/google/uuid"
)

// NotificationResponse represents a notification returned to its recipient.
type NotificationResponse struct {
	ID         uuid.UUID  `json:"id"`
	UserID     uuid.UUID  `json:"user_id"`
	Type       string     `json:"type"`
	Title      string     `json:"title"`
	Message    string     `json:"message"`
	EntityType string     `json:"entity_type,omitempty"`
	EntityID   *uuid.UUID `json:"entity_id,omitempty"`
	IsRead     bool       `json:"is_read"`
	ReadAt     *time.Time `json:"read_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

// UnreadCountResponse returns the unread notification count for the authenticated user.
type UnreadCountResponse struct {
	UnreadCount int `json:"unread_count"`
}
