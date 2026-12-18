package handler

import (
	"net/http"

	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/aurex/projectsphere/backend/internal/service"
	"github.com/aurex/projectsphere/backend/internal/util"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// UserHandler handles organization-scoped employee management endpoints (ORGANIZATION_ADMIN only).
type UserHandler struct {
	userService service.UserService
}

// NewUserHandler creates a new UserHandler.
func NewUserHandler(userService service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

// Create adds a new employee to the authenticated admin's organization.
// POST /api/users
func (h *UserHandler) Create(c *gin.Context) {
	var req dto.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondValidationError(c, "Invalid employee creation payload", map[string]string{"body": err.Error()})
		return
	}

	created, err := h.userService.CreateEmployee(c.Request.Context(), req)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusCreated, "Employee created successfully", created)
}

// List returns employees belonging to the authenticated admin's organization.
// GET /api/users?search=&role=&status=
func (h *UserHandler) List(c *gin.Context) {
	filter := dto.UserFilter{
		Search: c.Query("search"),
		Role:   c.Query("role"),
		Status: c.Query("status"),
	}

	users, err := h.userService.ListEmployees(c.Request.Context(), filter)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "Employees retrieved successfully", users)
}

// GetByID returns a single employee belonging to the authenticated admin's organization.
// GET /api/users/:id
func (h *UserHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.RespondError(c, util.NewBadRequestError("INVALID_ID", "Invalid user ID format"))
		return
	}

	employee, err := h.userService.GetEmployeeByID(c.Request.Context(), id)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "Employee retrieved successfully", employee)
}

// Update updates an employee belonging to the authenticated admin's organization.
// PUT /api/users/:id
func (h *UserHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.RespondError(c, util.NewBadRequestError("INVALID_ID", "Invalid user ID format"))
		return
	}

	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondValidationError(c, "Invalid employee update payload", map[string]string{"body": err.Error()})
		return
	}

	updated, err := h.userService.UpdateEmployee(c.Request.Context(), id, req)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "Employee updated successfully", updated)
}

// UpdateStatus activates or deactivates an employee belonging to the authenticated admin's organization.
// PATCH /api/users/:id/status
func (h *UserHandler) UpdateStatus(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.RespondError(c, util.NewBadRequestError("INVALID_ID", "Invalid user ID format"))
		return
	}

	var req dto.UpdateUserStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondValidationError(c, "Invalid status update payload", map[string]string{"body": err.Error()})
		return
	}

	updated, err := h.userService.UpdateEmployeeStatus(c.Request.Context(), id, req.Status)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "Employee status updated successfully", updated)
}
