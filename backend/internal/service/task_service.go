package service

import (
	"context"
	"fmt"
	"log/slog"
	"mime/multipart"
	"time"

	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/ent/task"
	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/aurex/projectsphere/backend/internal/repository"
	"github.com/aurex/projectsphere/backend/internal/util"
	"github.com/google/uuid"
)

// TaskService handles tenant-scoped tasks, comments, and file attachments.
type TaskService interface {
	CreateTask(ctx context.Context, req dto.CreateTaskRequest) (*dto.TaskResponse, error)
	ListTasks(ctx context.Context, filter dto.TaskFilter, pg util.PaginationParams, mineOnly bool) (util.PaginatedResponse[dto.TaskResponse], error)
	GetTaskByID(ctx context.Context, id uuid.UUID) (*dto.TaskResponse, error)
	UpdateTask(ctx context.Context, id uuid.UUID, req dto.UpdateTaskRequest) (*dto.TaskResponse, error)
	UpdateTaskStatus(ctx context.Context, id uuid.UUID, status string) (*dto.TaskResponse, error)
	DeleteTask(ctx context.Context, id uuid.UUID) error

	ListComments(ctx context.Context, taskID uuid.UUID) ([]dto.CommentResponse, error)
	AddComment(ctx context.Context, taskID uuid.UUID, req dto.CreateCommentRequest) (*dto.CommentResponse, error)
	DeleteComment(ctx context.Context, taskID, commentID uuid.UUID) error

	ListAttachments(ctx context.Context, taskID uuid.UUID) ([]dto.AttachmentResponse, error)
	UploadAttachment(ctx context.Context, taskID uuid.UUID, fileHeader *multipart.FileHeader) (*dto.AttachmentResponse, error)
	GetAttachmentForDownload(ctx context.Context, attachmentID uuid.UUID) (*ent.Attachment, string, error)
}

type taskService struct {
	taskRepo    repository.TaskRepository
	projectRepo repository.ProjectRepository
	userRepo    repository.UserRepository
	storage     *util.LocalFileStorage
	notifSvc    NotificationService
	auditSvc    AuditService
	logger      *slog.Logger
}

// NewTaskService creates a TaskService.
func NewTaskService(
	taskRepo repository.TaskRepository,
	projectRepo repository.ProjectRepository,
	userRepo repository.UserRepository,
	storage *util.LocalFileStorage,
	notifSvc NotificationService,
	auditSvc AuditService,
	logger *slog.Logger,
) TaskService {
	return &taskService{
		taskRepo:    taskRepo,
		projectRepo: projectRepo,
		userRepo:    userRepo,
		storage:     storage,
		notifSvc:    notifSvc,
		auditSvc:    auditSvc,
		logger:      logger,
	}
}

func (s *taskService) CreateTask(ctx context.Context, req dto.CreateTaskRequest) (*dto.TaskResponse, error) {
	orgID, err := util.RequireTenantOrganizationID(ctx)
	if err != nil {
		return nil, err
	}
	tc, _ := util.TenantFromContext(ctx)

	p, err := s.projectRepo.GetByIDScoped(ctx, req.ProjectID)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, util.NewNotFoundError("PROJECT_NOT_FOUND", "Project not found")
		}
		return nil, util.AsAppError(err)
	}

	if err := s.ensureCanManageProjectTasks(p, tc); err != nil {
		return nil, err
	}

	if req.AssigneeID != nil {
		if err := s.validateProjectAssignee(ctx, p, *req.AssigneeID); err != nil {
			return nil, err
		}
	}

	priority := task.PriorityMEDIUM
	if req.Priority != "" {
		priority = task.Priority(req.Priority)
	}
	status := task.StatusTODO
	if req.Status != "" {
		status = task.Status(req.Status)
	}

	created, err := s.taskRepo.Create(ctx, repository.CreateTaskParams{
		OrganizationID: orgID,
		ProjectID:      p.ID,
		Title:          req.Title,
		Description:    req.Description,
		AssigneeID:     req.AssigneeID,
		CreatedByID:    tc.UserID,
		Priority:       priority,
		Status:         status,
		DueDate:        req.DueDate,
	})
	if err != nil {
		return nil, util.NewInternalError(err)
	}

	if req.AssigneeID != nil && *req.AssigneeID != tc.UserID {
		s.notifSvc.Notify(ctx, repository.CreateNotificationParams{
			OrganizationID: &orgID,
			UserID:         *req.AssigneeID,
			Type:           "TASK_ASSIGNED",
			Title:          "New Task Assigned",
			Message:        fmt.Sprintf("You were assigned task '%s' in project '%s'.", created.Title, p.Name),
			EntityType:     "TASK",
			EntityID:       &created.ID,
		})
	}

	s.auditSvc.Record(ctx, &orgID, tc.UserID, "TASK_CREATED", "TASK", &created.ID, fmt.Sprintf("Created task '%s' in project '%s'", created.Title, p.Name))

	resp := toTaskResponse(created)
	return &resp, nil
}

func (s *taskService) ListTasks(ctx context.Context, filter dto.TaskFilter, pg util.PaginationParams, mineOnly bool) (util.PaginatedResponse[dto.TaskResponse], error) {
	if _, err := util.RequireTenantOrganizationID(ctx); err != nil {
		return util.PaginatedResponse[dto.TaskResponse]{}, err
	}
	tc, _ := util.TenantFromContext(ctx)

	var restrictAssignee *uuid.UUID
	var restrictManagerProjects *uuid.UUID

	if mineOnly || tc.Role == util.RoleTeamMember {
		restrictAssignee = &tc.UserID
	} else if tc.Role == util.RoleProjectManager {
		restrictManagerProjects = &tc.UserID
	}

	items, total, err := s.taskRepo.ListScoped(ctx, filter, pg, restrictAssignee, restrictManagerProjects)
	if err != nil {
		return util.PaginatedResponse[dto.TaskResponse]{}, util.NewInternalError(err)
	}

	results := make([]dto.TaskResponse, 0, len(items))
	for _, t := range items {
		results = append(results, toTaskResponse(t))
	}
	return util.NewPaginatedResponse(results, total, pg.Page, pg.PageSize), nil
}

func (s *taskService) GetTaskByID(ctx context.Context, id uuid.UUID) (*dto.TaskResponse, error) {
	t, err := s.taskRepo.GetByIDScoped(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, util.NewNotFoundError("TASK_NOT_FOUND", "Task not found")
		}
		return nil, util.AsAppError(err)
	}

	tc, _ := util.TenantFromContext(ctx)
	if err := s.ensureCanAccessTask(ctx, t, tc); err != nil {
		return nil, err
	}

	resp := toTaskResponse(t)
	return &resp, nil
}

func (s *taskService) UpdateTask(ctx context.Context, id uuid.UUID, req dto.UpdateTaskRequest) (*dto.TaskResponse, error) {
	orgID, err := util.RequireTenantOrganizationID(ctx)
	if err != nil {
		return nil, err
	}
	tc, _ := util.TenantFromContext(ctx)

	existing, err := s.taskRepo.GetByIDScoped(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, util.NewNotFoundError("TASK_NOT_FOUND", "Task not found")
		}
		return nil, util.AsAppError(err)
	}

	if err := s.ensureCanManageProjectTasks(existing.Edges.Project, tc); err != nil {
		return nil, err
	}

	if req.AssigneeID != nil {
		if err := s.validateProjectAssignee(ctx, existing.Edges.Project, *req.AssigneeID); err != nil {
			return nil, err
		}
	}

	priority := existing.Priority
	if req.Priority != "" {
		priority = task.Priority(req.Priority)
	}
	status := existing.Status
	if req.Status != "" {
		status = task.Status(req.Status)
	}

	updated, err := s.taskRepo.UpdateScoped(ctx, id, repository.UpdateTaskParams{
		Title:           req.Title,
		Description:     req.Description,
		AssigneeID:      req.AssigneeID,
		ClearAssigneeID: req.AssigneeID == nil,
		Priority:        priority,
		Status:          status,
		DueDate:         req.DueDate,
	})
	if err != nil {
		return nil, util.AsAppError(err)
	}

	if req.AssigneeID != nil && (existing.AssigneeID == nil || *existing.AssigneeID != *req.AssigneeID) && *req.AssigneeID != tc.UserID {
		s.notifSvc.Notify(ctx, repository.CreateNotificationParams{
			OrganizationID: &orgID,
			UserID:         *req.AssigneeID,
			Type:           "TASK_ASSIGNED",
			Title:          "Task Assigned",
			Message:        fmt.Sprintf("You have been assigned to task '%s'.", updated.Title),
			EntityType:     "TASK",
			EntityID:       &updated.ID,
		})
	}

	s.auditSvc.Record(ctx, &orgID, tc.UserID, "TASK_UPDATED", "TASK", &updated.ID, fmt.Sprintf("Updated task '%s' (status: %s, priority: %s)", updated.Title, updated.Status, updated.Priority))

	resp := toTaskResponse(updated)
	return &resp, nil
}

func (s *taskService) UpdateTaskStatus(ctx context.Context, id uuid.UUID, statusStr string) (*dto.TaskResponse, error) {
	orgID, err := util.RequireTenantOrganizationID(ctx)
	if err != nil {
		return nil, err
	}
	tc, _ := util.TenantFromContext(ctx)

	existing, err := s.taskRepo.GetByIDScoped(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, util.NewNotFoundError("TASK_NOT_FOUND", "Task not found")
		}
		return nil, util.AsAppError(err)
	}

	isAssignee := existing.AssigneeID != nil && *existing.AssigneeID == tc.UserID
	if isAssignee {
		if err := s.ensureCanAccessTask(ctx, existing, tc); err != nil {
			return nil, err
		}
	} else {
		if err := s.ensureCanManageProjectTasks(existing.Edges.Project, tc); err != nil {
			return nil, err
		}
	}

	updated, err := s.taskRepo.UpdateStatusScoped(ctx, id, task.Status(statusStr))
	if err != nil {
		return nil, util.AsAppError(err)
	}

	if existing.CreatedByID != tc.UserID {
		s.notifSvc.Notify(ctx, repository.CreateNotificationParams{
			OrganizationID: &orgID,
			UserID:         existing.CreatedByID,
			Type:           "TASK_STATUS_CHANGED",
			Title:          "Task Status Updated",
			Message:        fmt.Sprintf("Task '%s' status changed to %s.", updated.Title, updated.Status),
			EntityType:     "TASK",
			EntityID:       &updated.ID,
		})
	}

	s.auditSvc.Record(ctx, &orgID, tc.UserID, "TASK_STATUS_UPDATED", "TASK", &updated.ID, fmt.Sprintf("Task '%s' status changed to %s", updated.Title, updated.Status))

	resp := toTaskResponse(updated)
	return &resp, nil
}

func (s *taskService) DeleteTask(ctx context.Context, id uuid.UUID) error {
	orgID, err := util.RequireTenantOrganizationID(ctx)
	if err != nil {
		return err
	}
	tc, _ := util.TenantFromContext(ctx)

	existing, err := s.taskRepo.GetByIDScoped(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return util.NewNotFoundError("TASK_NOT_FOUND", "Task not found")
		}
		return util.AsAppError(err)
	}

	if err := s.ensureCanManageProjectTasks(existing.Edges.Project, tc); err != nil {
		return err
	}

	storedFilenames, err := s.taskRepo.DeleteScoped(ctx, id)
	if err != nil {
		return util.AsAppError(err)
	}

	if s.storage != nil {
		for _, filename := range storedFilenames {
			if delErr := s.storage.Delete(filename); delErr != nil {
				s.logger.Warn("failed to remove attachment file after task deletion",
					slog.String("task_id", id.String()),
					slog.String("stored_filename", filename),
					slog.String("error", delErr.Error()),
				)
			}
		}
	}

	s.auditSvc.Record(ctx, &orgID, tc.UserID, "TASK_DELETED", "TASK", &id, fmt.Sprintf("Deleted task '%s'", existing.Title))
	return nil
}

func (s *taskService) ListComments(ctx context.Context, taskID uuid.UUID) ([]dto.CommentResponse, error) {
	orgID, err := util.RequireTenantOrganizationID(ctx)
	if err != nil {
		return nil, err
	}
	tc, _ := util.TenantFromContext(ctx)

	t, err := s.taskRepo.GetByIDScoped(ctx, taskID)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, util.NewNotFoundError("TASK_NOT_FOUND", "Task not found")
		}
		return nil, util.AsAppError(err)
	}

	if err := s.ensureCanAccessTask(ctx, t, tc); err != nil {
		return nil, err
	}

	comments, err := s.taskRepo.ListComments(ctx, orgID, taskID)
	if err != nil {
		return nil, util.NewInternalError(err)
	}

	results := make([]dto.CommentResponse, 0, len(comments))
	for _, c := range comments {
		results = append(results, toCommentResponse(c))
	}
	return results, nil
}

func (s *taskService) AddComment(ctx context.Context, taskID uuid.UUID, req dto.CreateCommentRequest) (*dto.CommentResponse, error) {
	orgID, err := util.RequireTenantOrganizationID(ctx)
	if err != nil {
		return nil, err
	}
	tc, _ := util.TenantFromContext(ctx)

	t, err := s.taskRepo.GetByIDScoped(ctx, taskID)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, util.NewNotFoundError("TASK_NOT_FOUND", "Task not found")
		}
		return nil, util.AsAppError(err)
	}

	if err := s.ensureCanAccessTask(ctx, t, tc); err != nil {
		return nil, err
	}

	created, err := s.taskRepo.CreateComment(ctx, orgID, taskID, tc.UserID, req.Content)
	if err != nil {
		return nil, util.NewInternalError(err)
	}

	if t.AssigneeID != nil && *t.AssigneeID != tc.UserID {
		s.notifSvc.Notify(ctx, repository.CreateNotificationParams{
			OrganizationID: &orgID,
			UserID:         *t.AssigneeID,
			Type:           "TASK_COMMENT",
			Title:          "New Comment on Task",
			Message:        fmt.Sprintf("A new comment was posted on task '%s'.", t.Title),
			EntityType:     "TASK",
			EntityID:       &t.ID,
		})
	} else if t.CreatedByID != tc.UserID {
		s.notifSvc.Notify(ctx, repository.CreateNotificationParams{
			OrganizationID: &orgID,
			UserID:         t.CreatedByID,
			Type:           "TASK_COMMENT",
			Title:          "New Comment on Task",
			Message:        fmt.Sprintf("A new comment was posted on task '%s'.", t.Title),
			EntityType:     "TASK",
			EntityID:       &t.ID,
		})
	}

	s.auditSvc.Record(ctx, &orgID, tc.UserID, "COMMENT_CREATED", "TASK_COMMENT", &created.ID, fmt.Sprintf("Commented on task '%s'", t.Title))

	resp := toCommentResponse(created)
	return &resp, nil
}

func (s *taskService) DeleteComment(ctx context.Context, taskID, commentID uuid.UUID) error {
	orgID, err := util.RequireTenantOrganizationID(ctx)
	if err != nil {
		return err
	}
	tc, _ := util.TenantFromContext(ctx)

	t, err := s.taskRepo.GetByIDScoped(ctx, taskID)
	if err != nil {
		if ent.IsNotFound(err) {
			return util.NewNotFoundError("TASK_NOT_FOUND", "Task not found")
		}
		return util.AsAppError(err)
	}

	c, err := s.taskRepo.GetCommentByIDScoped(ctx, orgID, commentID)
	if err != nil {
		if ent.IsNotFound(err) {
			return util.NewNotFoundError("COMMENT_NOT_FOUND", "Comment not found")
		}
		return util.NewInternalError(err)
	}

	isAuthor := c.AuthorID == tc.UserID
	if isAuthor {
		if err := s.ensureCanAccessTask(ctx, t, tc); err != nil {
			return err
		}
	} else {
		if err := s.ensureCanManageProjectTasks(t.Edges.Project, tc); err != nil {
			return util.NewForbiddenError("COMMENT_DELETE_DENIED", "You do not have permission to delete this comment")
		}
	}

	return s.taskRepo.DeleteComment(ctx, c.ID)
}

func (s *taskService) ListAttachments(ctx context.Context, taskID uuid.UUID) ([]dto.AttachmentResponse, error) {
	orgID, err := util.RequireTenantOrganizationID(ctx)
	if err != nil {
		return nil, err
	}
	tc, _ := util.TenantFromContext(ctx)

	t, err := s.taskRepo.GetByIDScoped(ctx, taskID)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, util.NewNotFoundError("TASK_NOT_FOUND", "Task not found")
		}
		return nil, util.AsAppError(err)
	}

	if err := s.ensureCanAccessTask(ctx, t, tc); err != nil {
		return nil, err
	}

	atts, err := s.taskRepo.ListAttachments(ctx, orgID, taskID)
	if err != nil {
		return nil, util.NewInternalError(err)
	}

	results := make([]dto.AttachmentResponse, 0, len(atts))
	for _, a := range atts {
		results = append(results, toAttachmentResponse(a))
	}
	return results, nil
}

func (s *taskService) UploadAttachment(ctx context.Context, taskID uuid.UUID, fileHeader *multipart.FileHeader) (*dto.AttachmentResponse, error) {
	orgID, err := util.RequireTenantOrganizationID(ctx)
	if err != nil {
		return nil, err
	}
	tc, _ := util.TenantFromContext(ctx)

	t, err := s.taskRepo.GetByIDScoped(ctx, taskID)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, util.NewNotFoundError("TASK_NOT_FOUND", "Task not found")
		}
		return nil, util.AsAppError(err)
	}

	if err := s.ensureCanAccessTask(ctx, t, tc); err != nil {
		return nil, err
	}

	origName, storedName, contentType, size, err := s.storage.Save(fileHeader)
	if err != nil {
		return nil, err
	}

	created, err := s.taskRepo.CreateAttachment(ctx, repository.CreateAttachmentParams{
		OrganizationID:   orgID,
		TaskID:           t.ID,
		UploadedByID:     tc.UserID,
		OriginalFilename: origName,
		StoredFilename:   storedName,
		ContentType:      contentType,
		FileSize:         size,
	})
	if err != nil {
		return nil, util.NewInternalError(err)
	}

	s.auditSvc.Record(ctx, &orgID, tc.UserID, "ATTACHMENT_UPLOADED", "ATTACHMENT", &created.ID, fmt.Sprintf("Uploaded '%s' to task '%s'", origName, t.Title))

	resp := toAttachmentResponse(created)
	return &resp, nil
}

func (s *taskService) GetAttachmentForDownload(ctx context.Context, attachmentID uuid.UUID) (*ent.Attachment, string, error) {
	if _, err := util.RequireTenantOrganizationID(ctx); err != nil {
		return nil, "", err
	}
	tc, _ := util.TenantFromContext(ctx)

	att, err := s.taskRepo.GetAttachmentByIDScoped(ctx, attachmentID)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, "", util.NewNotFoundError("ATTACHMENT_NOT_FOUND", "Attachment not found")
		}
		return nil, "", util.AsAppError(err)
	}

	if err := s.ensureCanAccessTask(ctx, att.Edges.Task, tc); err != nil {
		return nil, "", err
	}

	fullPath, err := s.storage.ResolvePath(att.StoredFilename)
	if err != nil {
		return nil, "", err
	}

	return att, fullPath, nil
}

func (s *taskService) validateProjectAssignee(ctx context.Context, p *ent.Project, assigneeID uuid.UUID) error {
	if _, err := s.userRepo.GetByIDScoped(ctx, assigneeID); err != nil {
		if ent.IsNotFound(err) {
			return util.NewBadRequestError("INVALID_ASSIGNEE", "Assignee does not belong to your organization")
		}
		return util.AsAppError(err)
	}
	if p != nil && p.ManagerID != nil && *p.ManagerID == assigneeID {
		return nil
	}
	isMem, err := s.projectRepo.ExistsMember(ctx, p.ID, assigneeID)
	if err != nil {
		return util.NewInternalError(err)
	}
	if !isMem {
		return util.NewBadRequestError("ASSIGNEE_NOT_PROJECT_MEMBER", "Assignee must be a member of the project")
	}
	return nil
}

func (s *taskService) ensureCanManageProjectTasks(p *ent.Project, tc util.TenantContext) error {
	if tc.Role == util.RoleOrganizationAdmin {
		return nil
	}
	if tc.Role == util.RoleProjectManager && p != nil && p.ManagerID != nil && *p.ManagerID == tc.UserID {
		return nil
	}
	return util.NewForbiddenError("TASK_MANAGE_DENIED", "You do not have permission to manage tasks in this project")
}

func (s *taskService) ensureCanAccessTask(ctx context.Context, t *ent.Task, tc util.TenantContext) error {
	if tc.Role == util.RoleOrganizationAdmin {
		return nil
	}
	if t.Edges.Project != nil && t.Edges.Project.ManagerID != nil && *t.Edges.Project.ManagerID == tc.UserID {
		return nil
	}
	isMem, err := s.projectRepo.ExistsMember(ctx, t.ProjectID, tc.UserID)
	if err != nil {
		return util.NewInternalError(err)
	}
	if !isMem {
		return util.NewForbiddenError("TASK_ACCESS_DENIED", "You do not have access to this task")
	}
	return nil
}

func toTaskResponse(t *ent.Task) dto.TaskResponse {
	isOverdue := t.DueDate != nil && t.Status != task.StatusCOMPLETED && t.DueDate.Before(time.Now().UTC())
	resp := dto.TaskResponse{
		ID:              t.ID,
		OrganizationID:  t.OrganizationID,
		ProjectID:       t.ProjectID,
		Title:           t.Title,
		Description:     t.Description,
		AssigneeID:      t.AssigneeID,
		CreatedByID:     t.CreatedByID,
		Priority:        string(t.Priority),
		Status:          string(t.Status),
		DueDate:         t.DueDate,
		IsOverdue:       isOverdue,
		CommentCount:    len(t.Edges.Comments),
		AttachmentCount: len(t.Edges.Attachments),
		CreatedAt:       t.CreatedAt,
		UpdatedAt:       t.UpdatedAt,
	}
	if t.Edges.Project != nil {
		resp.ProjectName = t.Edges.Project.Name
	}
	if t.Edges.Assignee != nil {
		resp.AssigneeName = t.Edges.Assignee.FullName
	}
	if t.Edges.Creator != nil {
		resp.CreatedByName = t.Edges.Creator.FullName
	}
	return resp
}

func toCommentResponse(c *ent.TaskComment) dto.CommentResponse {
	resp := dto.CommentResponse{
		ID:        c.ID,
		TaskID:    c.TaskID,
		AuthorID:  c.AuthorID,
		Content:   c.Content,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}
	if c.Edges.Author != nil {
		resp.AuthorName = c.Edges.Author.FullName
		resp.AuthorEmail = c.Edges.Author.Email
	}
	return resp
}

func toAttachmentResponse(a *ent.Attachment) dto.AttachmentResponse {
	resp := dto.AttachmentResponse{
		ID:               a.ID,
		TaskID:           a.TaskID,
		UploadedByID:     a.UploadedByID,
		OriginalFilename: a.OriginalFilename,
		ContentType:      a.ContentType,
		FileSize:         a.FileSize,
		CreatedAt:        a.CreatedAt,
	}
	if a.Edges.Uploader != nil {
		resp.UploaderName = a.Edges.Uploader.FullName
	}
	return resp
}
