package dto

import (
	"time"

	"github.com/google/uuid"
)

// CreateProjectRequest represents the payload to create a project.
type CreateProjectRequest struct {
	Name        string     `json:"name" binding:"required,min=2,max=150"`
	Description string     `json:"description" binding:"omitempty,max=2000"`
	StartDate   *time.Time `json:"start_date"`
	EndDate     *time.Time `json:"end_date"`
	Priority    string     `json:"priority" binding:"omitempty,oneof=LOW MEDIUM HIGH CRITICAL"`
	Status      string     `json:"status" binding:"omitempty,oneof=PLANNING ACTIVE ON_HOLD COMPLETED ARCHIVED"`
	ManagerID   *uuid.UUID `json:"manager_id"`
}

// UpdateProjectRequest represents the payload to update a project.
type UpdateProjectRequest struct {
	Name        string     `json:"name" binding:"required,min=2,max=150"`
	Description string     `json:"description" binding:"omitempty,max=2000"`
	StartDate   *time.Time `json:"start_date"`
	EndDate     *time.Time `json:"end_date"`
	Priority    string     `json:"priority" binding:"omitempty,oneof=LOW MEDIUM HIGH CRITICAL"`
	Status      string     `json:"status" binding:"omitempty,oneof=PLANNING ACTIVE ON_HOLD COMPLETED ARCHIVED"`
	ManagerID   *uuid.UUID `json:"manager_id"`
}

// ProjectFilter holds search and filter criteria for listing projects.
type ProjectFilter struct {
	Search    string
	Status    string
	Priority  string
	ManagerID *uuid.UUID
}

// ProjectResponse represents a project returned by the API.
type ProjectResponse struct {
	ID             uuid.UUID  `json:"id"`
	OrganizationID uuid.UUID  `json:"organization_id"`
	Name           string     `json:"name"`
	Description    string     `json:"description,omitempty"`
	StartDate      *time.Time `json:"start_date,omitempty"`
	EndDate        *time.Time `json:"end_date,omitempty"`
	Priority       string     `json:"priority"`
	Status         string     `json:"status"`
	ManagerID      *uuid.UUID `json:"manager_id,omitempty"`
	ManagerName    string     `json:"manager_name,omitempty"`
	MemberCount    int        `json:"member_count"`
	TaskCount      int        `json:"task_count"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// AddProjectMemberRequest represents the payload to add an employee to a project.
type AddProjectMemberRequest struct {
	UserID      uuid.UUID `json:"user_id" binding:"required"`
	ProjectRole string    `json:"project_role" binding:"omitempty,oneof=MANAGER MEMBER"`
}

// ProjectMemberResponse represents a project membership record.
type ProjectMemberResponse struct {
	ID          uuid.UUID `json:"id"`
	ProjectID   uuid.UUID `json:"project_id"`
	UserID      uuid.UUID `json:"user_id"`
	FullName    string    `json:"full_name"`
	Email       string    `json:"email"`
	UserRole    string    `json:"user_role"`
	ProjectRole string    `json:"project_role"`
	CreatedAt   time.Time `json:"created_at"`
}
