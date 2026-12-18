package handler

import (
	"net/http"

	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/aurex/projectsphere/backend/internal/service"
	"github.com/aurex/projectsphere/backend/internal/util"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// OrganizationHandler handles platform-level and tenant-self organization endpoints.
type OrganizationHandler struct {
	orgService service.OrganizationService
}

// NewOrganizationHandler creates a new OrganizationHandler.
func NewOrganizationHandler(orgService service.OrganizationService) *OrganizationHandler {
	return &OrganizationHandler{orgService: orgService}
}

// Create registers a new organization (SUPER_ADMIN only).
// POST /api/organizations
func (h *OrganizationHandler) Create(c *gin.Context) {
	var req dto.CreateOrganizationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondValidationError(c, "Invalid organization registration payload", map[string]string{"body": err.Error()})
		return
	}

	created, err := h.orgService.CreateOrganization(c.Request.Context(), req)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusCreated, "Organization registered successfully", created)
}

// List returns registered organizations with optional search and status filter (SUPER_ADMIN only).
// GET /api/organizations?search=&status=
func (h *OrganizationHandler) List(c *gin.Context) {
	filter := dto.OrganizationFilter{
		Search: c.Query("search"),
		Status: c.Query("status"),
	}

	orgs, err := h.orgService.ListOrganizations(c.Request.Context(), filter)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "Organizations retrieved successfully", orgs)
}

// GetByID returns details of a single organization (SUPER_ADMIN only).
// GET /api/organizations/:id
func (h *OrganizationHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.RespondError(c, util.NewBadRequestError("INVALID_ID", "Invalid organization ID format"))
		return
	}

	org, err := h.orgService.GetOrganizationByID(c.Request.Context(), id)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "Organization retrieved successfully", org)
}

// Update updates organization information (SUPER_ADMIN only).
// PUT /api/organizations/:id
func (h *OrganizationHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.RespondError(c, util.NewBadRequestError("INVALID_ID", "Invalid organization ID format"))
		return
	}

	var req dto.UpdateOrganizationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondValidationError(c, "Invalid organization update payload", map[string]string{"body": err.Error()})
		return
	}

	updated, err := h.orgService.UpdateOrganization(c.Request.Context(), id, req)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "Organization updated successfully", updated)
}

// UpdateStatus activates or deactivates an organization (SUPER_ADMIN only).
// PATCH /api/organizations/:id/status
func (h *OrganizationHandler) UpdateStatus(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.RespondError(c, util.NewBadRequestError("INVALID_ID", "Invalid organization ID format"))
		return
	}

	var req dto.UpdateOrganizationStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondValidationError(c, "Invalid status update payload", map[string]string{"body": err.Error()})
		return
	}

	updated, err := h.orgService.UpdateOrganizationStatus(c.Request.Context(), id, req.Status)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "Organization status updated successfully", updated)
}

// GetMine returns the authenticated Organization Admin's own organization profile.
// GET /api/organizations/me
func (h *OrganizationHandler) GetMine(c *gin.Context) {
	org, err := h.orgService.GetMyOrganization(c.Request.Context())
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "Organization profile retrieved successfully", org)
}

// UpdateMine updates permitted details of the authenticated Organization Admin's own organization.
// PUT /api/organizations/me
func (h *OrganizationHandler) UpdateMine(c *gin.Context) {
	var req dto.UpdateOrganizationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondValidationError(c, "Invalid organization update payload", map[string]string{"body": err.Error()})
		return
	}

	updated, err := h.orgService.UpdateMyOrganization(c.Request.Context(), req)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "Organization profile updated successfully", updated)
}
