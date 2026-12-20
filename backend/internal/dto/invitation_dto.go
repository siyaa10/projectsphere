package dto

import (
	"time"

	"github.com/google/uuid"
)

// ValidateInvitationResponse returns safe metadata about a pending onboarding invitation.
type ValidateInvitationResponse struct {
	OrganizationName string    `json:"organization_name"`
	OrganizationCode string    `json:"organization_code"`
	AdminFullName    string    `json:"admin_full_name"`
	AdminEmail       string    `json:"admin_email"`
	ExpiresAt        time.Time `json:"expires_at"`
}

// AcceptInvitationRequest represents the payload to set an invited admin's password.
type AcceptInvitationRequest struct {
	Token    string `json:"token" binding:"required,min=16,max=256"`
	Password string `json:"password" binding:"required,min=8,max=72"`
}

// AcceptInvitationResponse confirms account activation.
type AcceptInvitationResponse struct {
	UserID         uuid.UUID `json:"user_id"`
	OrganizationID uuid.UUID `json:"organization_id"`
	Email          string    `json:"email"`
	Status         string    `json:"status"`
}
