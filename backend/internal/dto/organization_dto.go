package dto

import (
	"time"

	"github.com/google/uuid"
)

// CreateOrganizationRequest represents the payload to register a new tenant organization
// along with its initial Organization Admin account.
type CreateOrganizationRequest struct {
	Name          string `json:"name" binding:"required,min=2,max=150"`
	ContactEmail  string `json:"contact_email" binding:"required,email,max=255"`
	ContactPhone  string `json:"contact_phone" binding:"omitempty,max=32"`
	Address       string `json:"address" binding:"omitempty,max=500"`
	AdminFullName string `json:"admin_full_name" binding:"required,min=2,max=150"`
	AdminEmail    string `json:"admin_email" binding:"required,email,max=255"`
}

// OnboardingInfo communicates invitation delivery status without exposing tokens in production.
type OnboardingInfo struct {
	AdminUserID        uuid.UUID `json:"admin_user_id"`
	AdminFullName      string    `json:"admin_full_name"`
	AdminEmail         string    `json:"admin_email"`
	AdminStatus        string    `json:"admin_status"`
	ExpiresAt          time.Time `json:"expires_at"`
	EmailConfigured    bool      `json:"email_configured"`
	EmailSent          bool      `json:"email_sent"`
	Message            string    `json:"message"`
	DevInvitationToken string    `json:"dev_invitation_token,omitempty"`
	DevInvitationPath  string    `json:"dev_invitation_path,omitempty"`
}

// OrganizationRegistrationResponse is returned when Super Admin registers an organization.
type OrganizationRegistrationResponse struct {
	OrganizationResponse
	Onboarding OnboardingInfo `json:"onboarding"`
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
