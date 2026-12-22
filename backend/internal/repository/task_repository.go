package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/ent/attachment"
	"github.com/aurex/projectsphere/backend/ent/project"
	"github.com/aurex/projectsphere/backend/ent/projectmember"
	"github.com/aurex/projectsphere/backend/ent/task"
	"github.com/aurex/projectsphere/backend/ent/taskcomment"
	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/aurex/projectsphere/backend/internal/util"
	"github.com/google/uuid"
)

// CreateTaskParams holds fields to create a task.
type CreateTaskParams struct {
	OrganizationID uuid.UUID
	ProjectID      uuid.UUID
	Title          string
	Description    string
	AssigneeID     *uuid.UUID
	CreatedByID    uuid.UUID
	Priority       task.Priority
	Status         task.Status
	DueDate        *time.Time
}

// UpdateTaskParams holds fields to update a task.
type UpdateTaskParams struct {
	Title           string
	Description     string
	AssigneeID      *uuid.UUID
	ClearAssigneeID bool
	Priority        task.Priority
	Status          task.Status
	DueDate         *time.Time
}

// CreateAttachmentParams holds metadata for a stored file attachment.
type CreateAttachmentParams struct {
	OrganizationID   uuid.UUID
	TaskID           uuid.UUID
	UploadedByID     uuid.UUID
	OriginalFilename string
	StoredFilename   string
	ContentType      string
	FileSize         int64
}

// TaskRepository defines tenant-scoped data access for tasks, comments, and attachments.
type TaskRepository interface {
	Create(ctx context.Context, params CreateTaskParams) (*ent.Task, error)
	GetByIDScoped(ctx context.Context, id uuid.UUID) (*ent.Task, error)
	ListScoped(ctx context.Context, filter dto.TaskFilter, pg util.PaginationParams, restrictToAssignee *uuid.UUID, restrictToManagerProjects *uuid.UUID) ([]*ent.Task, int, error)
	UpdateScoped(ctx context.Context, id uuid.UUID, params UpdateTaskParams) (*ent.Task, error)
	UpdateStatusScoped(ctx context.Context, id uuid.UUID, status task.Status) (*ent.Task, error)
	DeleteScoped(ctx context.Context, id uuid.UUID) ([]string, error)

	CreateComment(ctx context.Context, orgID, taskID, authorID uuid.UUID, content string) (*ent.TaskComment, error)
	ListComments(ctx context.Context, orgID, taskID uuid.UUID) ([]*ent.TaskComment, error)
	GetCommentByIDScoped(ctx context.Context, orgID, commentID uuid.UUID) (*ent.TaskComment, error)
	DeleteComment(ctx context.Context, commentID uuid.UUID) error

	CreateAttachment(ctx context.Context, params CreateAttachmentParams) (*ent.Attachment, error)
	ListAttachments(ctx context.Context, orgID, taskID uuid.UUID) ([]*ent.Attachment, error)
	GetAttachmentByIDScoped(ctx context.Context, attachmentID uuid.UUID) (*ent.Attachment, error)
}

type entTaskRepository struct {
	client *ent.Client
}

// NewTaskRepository creates a TaskRepository.
func NewTaskRepository(client *ent.Client) TaskRepository {
	return &entTaskRepository{client: client}
}

func (r *entTaskRepository) Create(ctx context.Context, params CreateTaskParams) (*ent.Task, error) {
	builder := r.client.Task.Create().
		SetOrganizationID(params.OrganizationID).
		SetProjectID(params.ProjectID).
		SetTitle(strings.TrimSpace(params.Title)).
		SetCreatedByID(params.CreatedByID).
		SetPriority(params.Priority).
		SetStatus(params.Status)

	if desc := strings.TrimSpace(params.Description); desc != "" {
		builder.SetDescription(desc)
	}
	if params.AssigneeID != nil {
		builder.SetAssigneeID(*params.AssigneeID)
	}
	if params.DueDate != nil {
		builder.SetDueDate(*params.DueDate)
	}

	created, err := builder.Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.GetByIDScoped(ctx, created.ID)
}

func (r *entTaskRepository) GetByIDScoped(ctx context.Context, id uuid.UUID) (*ent.Task, error) {
	orgID, err := util.RequireTenantOrganizationID(ctx)
	if err != nil {
		return nil, err
	}

	return r.client.Task.Query().
		Where(
			task.IDEQ(id),
			task.OrganizationIDEQ(orgID),
		).
		WithProject().
		WithAssignee().
		WithCreator().
		WithComments().
		WithAttachments().
		Only(ctx)
}

func (r *entTaskRepository) ListScoped(ctx context.Context, filter dto.TaskFilter, pg util.PaginationParams, restrictToAssignee *uuid.UUID, restrictToManagerProjects *uuid.UUID) ([]*ent.Task, int, error) {
	orgID, err := util.RequireTenantOrganizationID(ctx)
	if err != nil {
		return nil, 0, err
	}

	query := r.client.Task.Query().
		Where(task.OrganizationIDEQ(orgID)).
		WithProject().
		WithAssignee().
		WithCreator().
		WithComments().
		WithAttachments()

	if restrictToAssignee != nil {
		query = query.Where(
			task.AssigneeIDEQ(*restrictToAssignee),
			task.HasProjectWith(
				project.Or(
					project.ManagerIDEQ(*restrictToAssignee),
					project.HasMembersWith(projectmember.UserIDEQ(*restrictToAssignee)),
				),
			),
		)
	}
	if restrictToManagerProjects != nil {
		query = query.Where(
			task.HasProjectWith(
				project.Or(
					project.ManagerIDEQ(*restrictToManagerProjects),
					project.HasMembersWith(projectmember.UserIDEQ(*restrictToManagerProjects)),
				),
			),
		)
	}

	if filter.ProjectID != nil {
		query = query.Where(task.ProjectIDEQ(*filter.ProjectID))
	}
	if filter.AssigneeID != nil {
		query = query.Where(task.AssigneeIDEQ(*filter.AssigneeID))
	}
	if status := strings.ToUpper(strings.TrimSpace(filter.Status)); status != "" {
		query = query.Where(task.StatusEQ(task.Status(status)))
	}
	if priority := strings.ToUpper(strings.TrimSpace(filter.Priority)); priority != "" {
		query = query.Where(task.PriorityEQ(task.Priority(priority)))
	}
	if filter.OverdueOnly {
		query = query.Where(
			task.StatusNEQ(task.StatusCOMPLETED),
			task.DueDateLT(time.Now().UTC()),
		)
	}
	if search := strings.TrimSpace(filter.Search); search != "" {
		query = query.Where(
			task.Or(
				task.TitleContainsFold(search),
				task.DescriptionContainsFold(search),
			),
		)
	}

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	switch pg.SortBy {
	case "title":
		if pg.SortDir == "asc" {
			query = query.Order(ent.Asc(task.FieldTitle))
		} else {
			query = query.Order(ent.Desc(task.FieldTitle))
		}
	case "priority":
		if pg.SortDir == "asc" {
			query = query.Order(ent.Asc(task.FieldPriority))
		} else {
			query = query.Order(ent.Desc(task.FieldPriority))
		}
	case "status":
		if pg.SortDir == "asc" {
			query = query.Order(ent.Asc(task.FieldStatus))
		} else {
			query = query.Order(ent.Desc(task.FieldStatus))
		}
	case "due_date":
		if pg.SortDir == "asc" {
			query = query.Order(ent.Asc(task.FieldDueDate))
		} else {
			query = query.Order(ent.Desc(task.FieldDueDate))
		}
	default:
		if pg.SortDir == "asc" {
			query = query.Order(ent.Asc(task.FieldCreatedAt))
		} else {
			query = query.Order(ent.Desc(task.FieldCreatedAt))
		}
	}

	items, err := query.Offset(pg.Offset()).Limit(pg.PageSize).All(ctx)
	return items, total, err
}

func (r *entTaskRepository) UpdateScoped(ctx context.Context, id uuid.UUID, params UpdateTaskParams) (*ent.Task, error) {
	existing, err := r.GetByIDScoped(ctx, id)
	if err != nil {
		return nil, err
	}

	upd := r.client.Task.UpdateOneID(existing.ID).
		SetTitle(strings.TrimSpace(params.Title)).
		SetDescription(strings.TrimSpace(params.Description)).
		SetPriority(params.Priority).
		SetStatus(params.Status)

	if params.ClearAssigneeID {
		upd.ClearAssigneeID()
	} else if params.AssigneeID != nil {
		upd.SetAssigneeID(*params.AssigneeID)
	}
	if params.DueDate != nil {
		upd.SetDueDate(*params.DueDate)
	} else {
		upd.ClearDueDate()
	}

	if _, err := upd.Save(ctx); err != nil {
		return nil, err
	}
	return r.GetByIDScoped(ctx, existing.ID)
}

func (r *entTaskRepository) UpdateStatusScoped(ctx context.Context, id uuid.UUID, status task.Status) (*ent.Task, error) {
	existing, err := r.GetByIDScoped(ctx, id)
	if err != nil {
		return nil, err
	}
	if _, err := r.client.Task.UpdateOneID(existing.ID).SetStatus(status).Save(ctx); err != nil {
		return nil, err
	}
	return r.GetByIDScoped(ctx, existing.ID)
}

func (r *entTaskRepository) DeleteScoped(ctx context.Context, id uuid.UUID) ([]string, error) {
	existing, err := r.GetByIDScoped(ctx, id)
	if err != nil {
		return nil, err
	}

	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("start task delete transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	orgID := existing.OrganizationID

	storedFilenames, err := tx.Attachment.Query().
		Where(
			attachment.OrganizationIDEQ(orgID),
			attachment.TaskIDEQ(existing.ID),
		).
		Select(attachment.FieldStoredFilename).
		Strings(ctx)
	if err != nil {
		return nil, fmt.Errorf("query task attachments: %w", err)
	}

	if _, err := tx.TaskComment.Delete().
		Where(
			taskcomment.OrganizationIDEQ(orgID),
			taskcomment.TaskIDEQ(existing.ID),
		).
		Exec(ctx); err != nil {
		return nil, fmt.Errorf("delete task comments: %w", err)
	}

	if _, err := tx.Attachment.Delete().
		Where(
			attachment.OrganizationIDEQ(orgID),
			attachment.TaskIDEQ(existing.ID),
		).
		Exec(ctx); err != nil {
		return nil, fmt.Errorf("delete task attachments: %w", err)
	}

	if err := tx.Task.DeleteOneID(existing.ID).Exec(ctx); err != nil {
		return nil, fmt.Errorf("delete task: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit task delete transaction: %w", err)
	}

	return storedFilenames, nil
}

func (r *entTaskRepository) CreateComment(ctx context.Context, orgID, taskID, authorID uuid.UUID, content string) (*ent.TaskComment, error) {
	created, err := r.client.TaskComment.Create().
		SetOrganizationID(orgID).
		SetTaskID(taskID).
		SetAuthorID(authorID).
		SetContent(strings.TrimSpace(content)).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	return r.client.TaskComment.Query().
		Where(taskcomment.IDEQ(created.ID)).
		WithAuthor().
		Only(ctx)
}

func (r *entTaskRepository) ListComments(ctx context.Context, orgID, taskID uuid.UUID) ([]*ent.TaskComment, error) {
	return r.client.TaskComment.Query().
		Where(
			taskcomment.OrganizationIDEQ(orgID),
			taskcomment.TaskIDEQ(taskID),
		).
		WithAuthor().
		Order(ent.Asc(taskcomment.FieldCreatedAt)).
		All(ctx)
}

func (r *entTaskRepository) GetCommentByIDScoped(ctx context.Context, orgID, commentID uuid.UUID) (*ent.TaskComment, error) {
	return r.client.TaskComment.Query().
		Where(
			taskcomment.IDEQ(commentID),
			taskcomment.OrganizationIDEQ(orgID),
		).
		Only(ctx)
}

func (r *entTaskRepository) DeleteComment(ctx context.Context, commentID uuid.UUID) error {
	return r.client.TaskComment.DeleteOneID(commentID).Exec(ctx)
}

func (r *entTaskRepository) CreateAttachment(ctx context.Context, params CreateAttachmentParams) (*ent.Attachment, error) {
	created, err := r.client.Attachment.Create().
		SetOrganizationID(params.OrganizationID).
		SetTaskID(params.TaskID).
		SetUploadedByID(params.UploadedByID).
		SetOriginalFilename(params.OriginalFilename).
		SetStoredFilename(params.StoredFilename).
		SetContentType(params.ContentType).
		SetFileSize(params.FileSize).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	return r.client.Attachment.Query().
		Where(attachment.IDEQ(created.ID)).
		WithUploader().
		Only(ctx)
}

func (r *entTaskRepository) ListAttachments(ctx context.Context, orgID, taskID uuid.UUID) ([]*ent.Attachment, error) {
	return r.client.Attachment.Query().
		Where(
			attachment.OrganizationIDEQ(orgID),
			attachment.TaskIDEQ(taskID),
		).
		WithUploader().
		Order(ent.Desc(attachment.FieldCreatedAt)).
		All(ctx)
}

func (r *entTaskRepository) GetAttachmentByIDScoped(ctx context.Context, attachmentID uuid.UUID) (*ent.Attachment, error) {
	orgID, err := util.RequireTenantOrganizationID(ctx)
	if err != nil {
		return nil, err
	}

	return r.client.Attachment.Query().
		Where(
			attachment.IDEQ(attachmentID),
			attachment.OrganizationIDEQ(orgID),
		).
		WithTask(func(tq *ent.TaskQuery) {
			tq.WithProject()
		}).
		WithUploader().
		Only(ctx)
}
