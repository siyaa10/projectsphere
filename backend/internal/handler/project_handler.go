package handler

import (
	"net/http"

	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/aurex/projectsphere/backend/internal/service"
	"github.com/aurex/projectsphere/backend/internal/util"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ProjectHandler handles project and project membership endpoints.
type ProjectHandler struct {
	projectService service.ProjectService
}

// NewProjectHandler creates a ProjectHandler.
func NewProjectHandler(projectService service.ProjectService) *ProjectHandler {
	return &ProjectHandler{projectService: projectService}
}

// Create creates a new project.
// POST /api/projects
func (h *ProjectHandler) Create(c *gin.Context) {
	var req dto.CreateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondValidationError(c, "Invalid project creation payload", map[string]string{"body": err.Error()})
		return
	}

	created, err := h.projectService.CreateProject(c.Request.Context(), req)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusCreated, "Project created successfully", created)
}

// List returns paginated projects scoped to the caller's organization and permissions.
// GET /api/projects?search=&status=&priority=&manager_id=&page=1&page_size=10&sort_by=created_at&sort_dir=desc
func (h *ProjectHandler) List(c *gin.Context) {
	filter := dto.ProjectFilter{
		Search:   c.Query("search"),
		Status:   c.Query("status"),
		Priority: c.Query("priority"),
	}
	if rawMgr := c.Query("manager_id"); rawMgr != "" {
		mgrID, err := uuid.Parse(rawMgr)
		if err != nil {
			util.RespondError(c, util.NewBadRequestError("INVALID_MANAGER_ID", "Invalid manager_id format"))
			return
		}
		filter.ManagerID = &mgrID
	}

	pg := util.ParsePagination(c, map[string]string{
		"name":       "name",
		"priority":   "priority",
		"status":     "status",
		"end_date":   "end_date",
		"created_at": "created_at",
	}, "created_at")

	res, err := h.projectService.ListProjects(c.Request.Context(), filter, pg)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "Projects retrieved successfully", res)
}

// GetByID returns details of a single project.
// GET /api/projects/:id
func (h *ProjectHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.RespondError(c, util.NewBadRequestError("INVALID_ID", "Invalid project ID"))
		return
	}

	res, err := h.projectService.GetProjectByID(c.Request.Context(), id)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "Project retrieved successfully", res)
}

// Update updates a project.
// PUT /api/projects/:id
func (h *ProjectHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.RespondError(c, util.NewBadRequestError("INVALID_ID", "Invalid project ID"))
		return
	}

	var req dto.UpdateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondValidationError(c, "Invalid project update payload", map[string]string{"body": err.Error()})
		return
	}

	res, err := h.projectService.UpdateProject(c.Request.Context(), id, req)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "Project updated successfully", res)
}

// Delete deletes a project.
// DELETE /api/projects/:id
func (h *ProjectHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.RespondError(c, util.NewBadRequestError("INVALID_ID", "Invalid project ID"))
		return
	}

	if err := h.projectService.DeleteProject(c.Request.Context(), id); err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "Project deleted successfully", nil)
}

// ListMembers returns all members of a project.
// GET /api/projects/:id/members
func (h *ProjectHandler) ListMembers(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.RespondError(c, util.NewBadRequestError("INVALID_ID", "Invalid project ID"))
		return
	}

	res, err := h.projectService.ListMembers(c.Request.Context(), id)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "Project members retrieved successfully", res)
}

// AddMember adds an organization employee to a project.
// POST /api/projects/:id/members
func (h *ProjectHandler) AddMember(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.RespondError(c, util.NewBadRequestError("INVALID_ID", "Invalid project ID"))
		return
	}

	var req dto.AddProjectMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondValidationError(c, "Invalid project member payload", map[string]string{"body": err.Error()})
		return
	}

	res, err := h.projectService.AddMember(c.Request.Context(), id, req)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusCreated, "Project member added successfully", res)
}

// RemoveMember removes an employee from a project.
// DELETE /api/projects/:id/members/:userId
func (h *ProjectHandler) RemoveMember(c *gin.Context) {
	projectID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.RespondError(c, util.NewBadRequestError("INVALID_ID", "Invalid project ID"))
		return
	}
	userID, err := uuid.Parse(c.Param("userId"))
	if err != nil {
		util.RespondError(c, util.NewBadRequestError("INVALID_USER_ID", "Invalid user ID"))
		return
	}

	if err := h.projectService.RemoveMember(c.Request.Context(), projectID, userID); err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "Project member removed successfully", nil)
}
