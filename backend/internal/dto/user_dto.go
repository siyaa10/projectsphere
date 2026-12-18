package dto

import (
	"time"

	"github.com/google/uuid"
)

// CreateUserRequest represents the payload to create an employee within the authenticated organization.
// OrganizationID is intentionally excluded and always resolved from the server-side tenant context.
type CreateUserRequest struct {
	FullName string `json:"full_name" binding:"required,min=2,max=150"`
	Email    string `json:"email" binding:"required,email,max=255"`
	Password string `json:"password" binding:"required,min=8,max=72"`
	Role     string `json:"role" binding:"required"`
}

// UpdateUserRequest represents the payload to update an employee within the authenticated organization.
type UpdateUserRequest struct {
	FullName string `json:"full_name" binding:"required,min=2,max=150"`
	Email    string `json:"email" binding:"required,email,max=255"`
	Role     string `json:"role" binding:"required"`
}

// UpdateUserStatusRequest represents the payload to activate or deactivate an employee account.
type UpdateUserStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=ACTIVE INACTIVE"`
}

// UserFilter holds search and filter criteria for listing organization employees.
type UserFilter struct {
	Search string
	Role   string
	Status string
}

// UserResponse represents a tenant user/employee returned by the API (never includes password_hash).
type UserResponse struct {
	ID             uuid.UUID  `json:"id"`
	OrganizationID *uuid.UUID `json:"organization_id,omitempty"`
	FullName       string     `json:"full_name"`
	Email          string     `json:"email"`
	Role           string     `json:"role"`
	Status         string     `json:"status"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}
