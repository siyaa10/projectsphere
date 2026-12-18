package handler

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/aurex/projectsphere/backend/internal/service"
	"github.com/aurex/projectsphere/backend/internal/util"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// TaskHandler handles tasks, task comments, and file attachment endpoints.
type TaskHandler struct {
	taskService service.TaskService
}

// NewTaskHandler creates a TaskHandler.
func NewTaskHandler(taskService service.TaskService) *TaskHandler {
	return &TaskHandler{taskService: taskService}
}

// Create creates a new task.
// POST /api/tasks
func (h *TaskHandler) Create(c *gin.Context) {
	var req dto.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondValidationError(c, "Invalid task creation payload", map[string]string{"body": err.Error()})
		return
	}

	res, err := h.taskService.CreateTask(c.Request.Context(), req)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusCreated, "Task created successfully", res)
}

// List returns paginated tasks scoped to the caller's role and organization.
// GET /api/tasks
func (h *TaskHandler) List(c *gin.Context) {
	h.listTasks(c, false)
}

// MyTasks returns paginated tasks assigned to the authenticated user.
// GET /api/tasks/my
func (h *TaskHandler) MyTasks(c *gin.Context) {
	h.listTasks(c, true)
}

func (h *TaskHandler) listTasks(c *gin.Context, mineOnly bool) {
	filter := dto.TaskFilter{
		Search:      c.Query("search"),
		Status:      c.Query("status"),
		Priority:    c.Query("priority"),
		OverdueOnly: strings.EqualFold(c.Query("overdue"), "true"),
	}
	if rawProj := c.Query("project_id"); rawProj != "" {
		pid, err := uuid.Parse(rawProj)
		if err != nil {
			util.RespondError(c, util.NewBadRequestError("INVALID_PROJECT_ID", "Invalid project_id format"))
			return
		}
		filter.ProjectID = &pid
	}
	if rawAssignee := c.Query("assignee_id"); rawAssignee != "" {
		aid, err := uuid.Parse(rawAssignee)
		if err != nil {
			util.RespondError(c, util.NewBadRequestError("INVALID_ASSIGNEE_ID", "Invalid assignee_id format"))
			return
		}
		filter.AssigneeID = &aid
	}

	pg := util.ParsePagination(c, map[string]string{
		"title":      "title",
		"priority":   "priority",
		"status":     "status",
		"due_date":   "due_date",
		"created_at": "created_at",
	}, "created_at")

	res, err := h.taskService.ListTasks(c.Request.Context(), filter, pg, mineOnly)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "Tasks retrieved successfully", res)
}

// GetByID returns details of a single task.
// GET /api/tasks/:id
func (h *TaskHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.RespondError(c, util.NewBadRequestError("INVALID_ID", "Invalid task ID"))
		return
	}

	res, err := h.taskService.GetTaskByID(c.Request.Context(), id)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "Task retrieved successfully", res)
}

// Update updates a task.
// PUT /api/tasks/:id
func (h *TaskHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.RespondError(c, util.NewBadRequestError("INVALID_ID", "Invalid task ID"))
		return
	}

	var req dto.UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondValidationError(c, "Invalid task update payload", map[string]string{"body": err.Error()})
		return
	}

	res, err := h.taskService.UpdateTask(c.Request.Context(), id, req)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "Task updated successfully", res)
}

// UpdateStatus updates task status (available to managers, admins, and assigned team members).
// PATCH /api/tasks/:id/status
func (h *TaskHandler) UpdateStatus(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.RespondError(c, util.NewBadRequestError("INVALID_ID", "Invalid task ID"))
		return
	}

	var req dto.UpdateTaskStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondValidationError(c, "Invalid task status payload", map[string]string{"body": err.Error()})
		return
	}

	res, err := h.taskService.UpdateTaskStatus(c.Request.Context(), id, req.Status)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "Task status updated successfully", res)
}

// Delete deletes a task.
// DELETE /api/tasks/:id
func (h *TaskHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.RespondError(c, util.NewBadRequestError("INVALID_ID", "Invalid task ID"))
		return
	}

	if err := h.taskService.DeleteTask(c.Request.Context(), id); err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "Task deleted successfully", nil)
}

// ListComments lists comments on a task.
// GET /api/tasks/:id/comments
func (h *TaskHandler) ListComments(c *gin.Context) {
	taskID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.RespondError(c, util.NewBadRequestError("INVALID_ID", "Invalid task ID"))
		return
	}

	res, err := h.taskService.ListComments(c.Request.Context(), taskID)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "Comments retrieved successfully", res)
}

// AddComment posts a comment on a task.
// POST /api/tasks/:id/comments
func (h *TaskHandler) AddComment(c *gin.Context) {
	taskID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.RespondError(c, util.NewBadRequestError("INVALID_ID", "Invalid task ID"))
		return
	}

	var req dto.CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondValidationError(c, "Invalid comment payload", map[string]string{"body": err.Error()})
		return
	}

	res, err := h.taskService.AddComment(c.Request.Context(), taskID, req)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusCreated, "Comment added successfully", res)
}

// DeleteComment deletes a comment.
// DELETE /api/tasks/:id/comments/:commentId
func (h *TaskHandler) DeleteComment(c *gin.Context) {
	taskID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.RespondError(c, util.NewBadRequestError("INVALID_ID", "Invalid task ID"))
		return
	}
	commentID, err := uuid.Parse(c.Param("commentId"))
	if err != nil {
		util.RespondError(c, util.NewBadRequestError("INVALID_COMMENT_ID", "Invalid comment ID"))
		return
	}

	if err := h.taskService.DeleteComment(c.Request.Context(), taskID, commentID); err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "Comment deleted successfully", nil)
}

// ListAttachments lists file attachments for a task.
// GET /api/tasks/:id/attachments
func (h *TaskHandler) ListAttachments(c *gin.Context) {
	taskID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.RespondError(c, util.NewBadRequestError("INVALID_ID", "Invalid task ID"))
		return
	}

	res, err := h.taskService.ListAttachments(c.Request.Context(), taskID)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "Attachments retrieved successfully", res)
}

// UploadAttachment uploads a deliverable file to a task.
// POST /api/tasks/:id/attachments
func (h *TaskHandler) UploadAttachment(c *gin.Context) {
	taskID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.RespondError(c, util.NewBadRequestError("INVALID_ID", "Invalid task ID"))
		return
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		util.RespondError(c, util.NewBadRequestError("FILE_REQUIRED", "Multipart 'file' field is required"))
		return
	}

	res, err := h.taskService.UploadAttachment(c.Request.Context(), taskID, fileHeader)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusCreated, "File uploaded successfully", res)
}

// DownloadAttachment downloads an authorized attachment.
// GET /api/attachments/:attachmentId/download
func (h *TaskHandler) DownloadAttachment(c *gin.Context) {
	attID, err := uuid.Parse(c.Param("attachmentId"))
	if err != nil {
		util.RespondError(c, util.NewBadRequestError("INVALID_ID", "Invalid attachment ID"))
		return
	}

	att, fullPath, err := h.taskService.GetAttachmentForDownload(c.Request.Context(), attID)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", att.OriginalFilename))
	c.Header("Content-Type", att.ContentType)
	c.File(fullPath)
}
