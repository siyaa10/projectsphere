package handler

import (
	"net/http"

	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/aurex/projectsphere/backend/internal/service"
	"github.com/aurex/projectsphere/backend/internal/util"
	"github.com/gin-gonic/gin"
)

// InvitationHandler handles public onboarding invitation validation and acceptance.
type InvitationHandler struct {
	invService service.InvitationService
}

// NewInvitationHandler creates an InvitationHandler.
func NewInvitationHandler(invService service.InvitationService) *InvitationHandler {
	return &InvitationHandler{invService: invService}
}

// Validate checks an invitation token and returns safe onboarding metadata.
// GET /api/invitations/validate?token=...
func (h *InvitationHandler) Validate(c *gin.Context) {
	token := c.Query("token")
	res, err := h.invService.ValidateInvitation(c.Request.Context(), token)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "Invitation is valid", res)
}

// Accept consumes a one-time invitation token, sets the admin password, and activates the account.
// POST /api/invitations/accept
func (h *InvitationHandler) Accept(c *gin.Context) {
	var req dto.AcceptInvitationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondValidationError(c, "Invalid invitation acceptance payload", map[string]string{"body": err.Error()})
		return
	}

	res, err := h.invService.AcceptInvitation(c.Request.Context(), req)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "Account activated successfully. You may now sign in.", res)
}
