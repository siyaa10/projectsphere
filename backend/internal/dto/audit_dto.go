package dto

import (
	"time"

	"github.com/google/uuid"
)

// AuditLogFilter holds query parameters for filtering audit logs.
type AuditLogFilter struct {
	Search     string
	Action     string
	EntityType string
}

// AuditLogResponse represents an immutable audit log entry.
type AuditLogResponse struct {
	ID             uuid.UUID  `json:"id"`
	OrganizationID *uuid.UUID `json:"organization_id,omitempty"`
	ActorID        uuid.UUID  `json:"actor_id"`
	ActorName      string     `json:"actor_name,omitempty"`
	ActorEmail     string     `json:"actor_email,omitempty"`
	Action         string     `json:"action"`
	EntityType     string     `json:"entity_type"`
	EntityID       *uuid.UUID `json:"entity_id,omitempty"`
	Details        string     `json:"details,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}
