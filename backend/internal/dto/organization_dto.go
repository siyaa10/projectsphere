package dto

import (
	"time"

	"github.com/google/uuid"
)

// CreateOrganizationRequest represents the payload to register a new tenant organization.
type CreateOrganizationRequest struct {
	Name         string `json:"name" binding:"required,min=2,max=150"`
	ContactEmail string `json:"contact_email" binding:"required,email,max=255"`
	ContactPhone string `json:"contact_phone" binding:"omitempty,max=32"`
	Address      string `json:"address" binding:"omitempty,max=500"`
}

// UpdateOrganizationRequest represents the payload to update organization details.
type UpdateOrganizationRequest struct {
	Name         string `json:"name" binding:"required,min=2,max=150"`
	ContactEmail string `json:"contact_email" binding:"required,email,max=255"`
	ContactPhone string `json:"contact_phone" binding:"omitempty,max=32"`
	Address      string `json:"address" binding:"omitempty,max=500"`
}

// UpdateOrganizationStatusRequest represents the payload to activate or deactivate an organization.
type UpdateOrganizationStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=ACTIVE INACTIVE"`
}

// OrganizationFilter holds search and filter criteria for listing organizations.
type OrganizationFilter struct {
	Search string
	Status string
}

// OrganizationResponse represents an organization returned by the API.
type OrganizationResponse struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Code         string    `json:"code"`
	ContactEmail string    `json:"contact_email"`
	ContactPhone string    `json:"contact_phone,omitempty"`
	Address      string    `json:"address,omitempty"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
