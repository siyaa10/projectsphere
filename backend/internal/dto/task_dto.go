package dto

import (
	"time"

	"github.com/google/uuid"
)

// CreateTaskRequest represents the payload to create a task within a project.
type CreateTaskRequest struct {
	ProjectID   uuid.UUID  `json:"project_id" binding:"required"`
	Title       string     `json:"title" binding:"required,min=2,max=200"`
	Description string     `json:"description" binding:"omitempty,max=4000"`
	AssigneeID  *uuid.UUID `json:"assignee_id"`
	Priority    string     `json:"priority" binding:"omitempty,oneof=LOW MEDIUM HIGH CRITICAL"`
	Status      string     `json:"status" binding:"omitempty,oneof=TODO IN_PROGRESS IN_REVIEW COMPLETED"`
	DueDate     *time.Time `json:"due_date"`
}

// UpdateTaskRequest represents the payload to update a task.
type UpdateTaskRequest struct {
	Title       string     `json:"title" binding:"required,min=2,max=200"`
	Description string     `json:"description" binding:"omitempty,max=4000"`
	AssigneeID  *uuid.UUID `json:"assignee_id"`
	Priority    string     `json:"priority" binding:"omitempty,oneof=LOW MEDIUM HIGH CRITICAL"`
	Status      string     `json:"status" binding:"omitempty,oneof=TODO IN_PROGRESS IN_REVIEW COMPLETED"`
	DueDate     *time.Time `json:"due_date"`
}

// UpdateTaskStatusRequest represents a status-only update (permitted for assigned team members).
type UpdateTaskStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=TODO IN_PROGRESS IN_REVIEW COMPLETED"`
}

// TaskFilter holds search and filter criteria for listing tasks.
type TaskFilter struct {
	Search      string
	Status      string
	Priority    string
	AssigneeID  *uuid.UUID
	ProjectID   *uuid.UUID
	OverdueOnly bool
}

// TaskResponse represents a task returned by the API.
type TaskResponse struct {
	ID              uuid.UUID  `json:"id"`
	OrganizationID  uuid.UUID  `json:"organization_id"`
	ProjectID       uuid.UUID  `json:"project_id"`
	ProjectName     string     `json:"project_name,omitempty"`
	Title           string     `json:"title"`
	Description     string     `json:"description,omitempty"`
	AssigneeID      *uuid.UUID `json:"assignee_id,omitempty"`
	AssigneeName    string     `json:"assignee_name,omitempty"`
	CreatedByID     uuid.UUID  `json:"created_by_id"`
	CreatedByName   string     `json:"created_by_name,omitempty"`
	Priority        string     `json:"priority"`
	Status          string     `json:"status"`
	DueDate         *time.Time `json:"due_date,omitempty"`
	IsOverdue       bool       `json:"is_overdue"`
	CommentCount    int        `json:"comment_count"`
	AttachmentCount int        `json:"attachment_count"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// CreateCommentRequest represents a comment submission on a task.
type CreateCommentRequest struct {
	Content string `json:"content" binding:"required,min=1,max=2000"`
}

// CommentResponse represents a persisted task comment.
type CommentResponse struct {
	ID          uuid.UUID `json:"id"`
	TaskID      uuid.UUID `json:"task_id"`
	AuthorID    uuid.UUID `json:"author_id"`
	AuthorName  string    `json:"author_name,omitempty"`
	AuthorEmail string    `json:"author_email,omitempty"`
	Content     string    `json:"content"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// AttachmentResponse represents metadata for an uploaded task deliverable.
type AttachmentResponse struct {
	ID               uuid.UUID `json:"id"`
	TaskID           uuid.UUID `json:"task_id"`
	UploadedByID     uuid.UUID `json:"uploaded_by_id"`
	UploaderName     string    `json:"uploader_name,omitempty"`
	OriginalFilename string    `json:"original_filename"`
	ContentType      string    `json:"content_type"`
	FileSize         int64     `json:"file_size"`
	CreatedAt        time.Time `json:"created_at"`
}
