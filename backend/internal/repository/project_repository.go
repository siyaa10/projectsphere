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

// CreateProjectParams holds fields to persist a project.
type CreateProjectParams struct {
	OrganizationID uuid.UUID
	Name           string
	Description    string
	StartDate      *time.Time
	EndDate        *time.Time
	Priority       project.Priority
	Status         project.Status
	ManagerID      *uuid.UUID
}

// UpdateProjectParams holds fields to update a project.
type UpdateProjectParams struct {
	Name           string
	Description    string
	StartDate      *time.Time
	EndDate        *time.Time
	Priority       project.Priority
	Status         project.Status
	ManagerID      *uuid.UUID
	ClearManagerID bool
}

// ProjectRepository defines tenant-scoped data access for projects and memberships.
type ProjectRepository interface {
	Create(ctx context.Context, params CreateProjectParams) (*ent.Project, error)
	GetByIDScoped(ctx context.Context, id uuid.UUID) (*ent.Project, error)
	ListScoped(ctx context.Context, filter dto.ProjectFilter, pg util.PaginationParams, restrictToUserID *uuid.UUID) ([]*ent.Project, int, error)
	UpdateScoped(ctx context.Context, id uuid.UUID, params UpdateProjectParams) (*ent.Project, error)
	DeleteScoped(ctx context.Context, id uuid.UUID) ([]string, error)

	AddMember(ctx context.Context, orgID, projectID, userID uuid.UUID, role projectmember.ProjectRole) (*ent.ProjectMember, error)
	UpsertMemberRole(ctx context.Context, orgID, projectID, userID uuid.UUID, role projectmember.ProjectRole) error
	RemoveMember(ctx context.Context, orgID, projectID, userID uuid.UUID) error
	ListMembers(ctx context.Context, orgID, projectID uuid.UUID) ([]*ent.ProjectMember, error)
	ExistsMember(ctx context.Context, projectID, userID uuid.UUID) (bool, error)
}

type entProjectRepository struct {
	client *ent.Client
}

// NewProjectRepository creates a ProjectRepository.
func NewProjectRepository(client *ent.Client) ProjectRepository {
	return &entProjectRepository{client: client}
}

func (r *entProjectRepository) Create(ctx context.Context, params CreateProjectParams) (*ent.Project, error) {
	builder := r.client.Project.Create().
		SetOrganizationID(params.OrganizationID).
		SetName(strings.TrimSpace(params.Name)).
		SetPriority(params.Priority).
		SetStatus(params.Status)

	if desc := strings.TrimSpace(params.Description); desc != "" {
		builder.SetDescription(desc)
	}
	if params.StartDate != nil {
		builder.SetStartDate(*params.StartDate)
	}
	if params.EndDate != nil {
		builder.SetEndDate(*params.EndDate)
	}
	if params.ManagerID != nil {
		builder.SetManagerID(*params.ManagerID)
	}

	return builder.Save(ctx)
}

func (r *entProjectRepository) GetByIDScoped(ctx context.Context, id uuid.UUID) (*ent.Project, error) {
	orgID, err := util.RequireTenantOrganizationID(ctx)
	if err != nil {
		return nil, err
	}

	return r.client.Project.Query().
		Where(
			project.IDEQ(id),
			project.OrganizationIDEQ(orgID),
		).
		WithManager().
		WithMembers().
		WithTasks().
		Only(ctx)
}

func (r *entProjectRepository) ListScoped(ctx context.Context, filter dto.ProjectFilter, pg util.PaginationParams, restrictToUserID *uuid.UUID) ([]*ent.Project, int, error) {
	orgID, err := util.RequireTenantOrganizationID(ctx)
	if err != nil {
		return nil, 0, err
	}

	query := r.client.Project.Query().
		Where(project.OrganizationIDEQ(orgID)).
		WithManager().
		WithMembers().
		WithTasks()

	if restrictToUserID != nil {
		query = query.Where(
			project.Or(
				project.ManagerIDEQ(*restrictToUserID),
				project.HasMembersWith(projectmember.UserIDEQ(*restrictToUserID)),
			),
		)
	}

	if status := strings.ToUpper(strings.TrimSpace(filter.Status)); status != "" {
		query = query.Where(project.StatusEQ(project.Status(status)))
	}
	if priority := strings.ToUpper(strings.TrimSpace(filter.Priority)); priority != "" {
		query = query.Where(project.PriorityEQ(project.Priority(priority)))
	}
	if filter.ManagerID != nil {
		query = query.Where(project.ManagerIDEQ(*filter.ManagerID))
	}
	if search := strings.TrimSpace(filter.Search); search != "" {
		query = query.Where(
			project.Or(
				project.NameContainsFold(search),
				project.DescriptionContainsFold(search),
			),
		)
	}

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	switch pg.SortBy {
	case "name":
		if pg.SortDir == "asc" {
			query = query.Order(ent.Asc(project.FieldName))
		} else {
			query = query.Order(ent.Desc(project.FieldName))
		}
	case "priority":
		if pg.SortDir == "asc" {
			query = query.Order(ent.Asc(project.FieldPriority))
		} else {
			query = query.Order(ent.Desc(project.FieldPriority))
		}
	case "status":
		if pg.SortDir == "asc" {
			query = query.Order(ent.Asc(project.FieldStatus))
		} else {
			query = query.Order(ent.Desc(project.FieldStatus))
		}
	case "end_date":
		if pg.SortDir == "asc" {
			query = query.Order(ent.Asc(project.FieldEndDate))
		} else {
			query = query.Order(ent.Desc(project.FieldEndDate))
		}
	default:
		if pg.SortDir == "asc" {
			query = query.Order(ent.Asc(project.FieldCreatedAt))
		} else {
			query = query.Order(ent.Desc(project.FieldCreatedAt))
		}
	}

	items, err := query.Offset(pg.Offset()).Limit(pg.PageSize).All(ctx)
	return items, total, err
}

func (r *entProjectRepository) UpdateScoped(ctx context.Context, id uuid.UUID, params UpdateProjectParams) (*ent.Project, error) {
	existing, err := r.GetByIDScoped(ctx, id)
	if err != nil {
		return nil, err
	}

	upd := r.client.Project.UpdateOneID(existing.ID).
		SetName(strings.TrimSpace(params.Name)).
		SetDescription(strings.TrimSpace(params.Description)).
		SetPriority(params.Priority).
		SetStatus(params.Status)

	if params.StartDate != nil {
		upd.SetStartDate(*params.StartDate)
	} else {
		upd.ClearStartDate()
	}
	if params.EndDate != nil {
		upd.SetEndDate(*params.EndDate)
	} else {
		upd.ClearEndDate()
	}
	if params.ClearManagerID {
		upd.ClearManagerID()
	} else if params.ManagerID != nil {
		upd.SetManagerID(*params.ManagerID)
	}

	if _, err := upd.Save(ctx); err != nil {
		return nil, err
	}
	return r.GetByIDScoped(ctx, existing.ID)
}

func (r *entProjectRepository) DeleteScoped(ctx context.Context, id uuid.UUID) ([]string, error) {
	existing, err := r.GetByIDScoped(ctx, id)
	if err != nil {
		return nil, err
	}

	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("start project delete transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	orgID := existing.OrganizationID

	storedFilenames, err := tx.Attachment.Query().
		Where(
			attachment.OrganizationIDEQ(orgID),
			attachment.HasTaskWith(task.ProjectIDEQ(existing.ID)),
		).
		Select(attachment.FieldStoredFilename).
		Strings(ctx)
	if err != nil {
		return nil, fmt.Errorf("query project attachments: %w", err)
	}

	if _, err := tx.TaskComment.Delete().
		Where(
			taskcomment.OrganizationIDEQ(orgID),
			taskcomment.HasTaskWith(task.ProjectIDEQ(existing.ID)),
		).
		Exec(ctx); err != nil {
		return nil, fmt.Errorf("delete project task comments: %w", err)
	}

	if _, err := tx.Attachment.Delete().
		Where(
			attachment.OrganizationIDEQ(orgID),
			attachment.HasTaskWith(task.ProjectIDEQ(existing.ID)),
		).
		Exec(ctx); err != nil {
		return nil, fmt.Errorf("delete project attachments: %w", err)
	}

	if _, err := tx.Task.Delete().
		Where(
			task.OrganizationIDEQ(orgID),
			task.ProjectIDEQ(existing.ID),
		).
		Exec(ctx); err != nil {
		return nil, fmt.Errorf("delete project tasks: %w", err)
	}

	if _, err := tx.ProjectMember.Delete().
		Where(
			projectmember.OrganizationIDEQ(orgID),
			projectmember.ProjectIDEQ(existing.ID),
		).
		Exec(ctx); err != nil {
		return nil, fmt.Errorf("delete project members: %w", err)
	}

	if err := tx.Project.DeleteOneID(existing.ID).Exec(ctx); err != nil {
		return nil, fmt.Errorf("delete project: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit project delete transaction: %w", err)
	}

	return storedFilenames, nil
}

func (r *entProjectRepository) AddMember(ctx context.Context, orgID, projectID, userID uuid.UUID, role projectmember.ProjectRole) (*ent.ProjectMember, error) {
	created, err := r.client.ProjectMember.Create().
		SetOrganizationID(orgID).
		SetProjectID(projectID).
		SetUserID(userID).
		SetProjectRole(role).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	return r.client.ProjectMember.Query().
		Where(projectmember.IDEQ(created.ID)).
		WithUser().
		Only(ctx)
}

func (r *entProjectRepository) UpsertMemberRole(ctx context.Context, orgID, projectID, userID uuid.UUID, role projectmember.ProjectRole) error {
	existing, err := r.client.ProjectMember.Query().
		Where(
			projectmember.OrganizationIDEQ(orgID),
			projectmember.ProjectIDEQ(projectID),
			projectmember.UserIDEQ(userID),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			_, addErr := r.AddMember(ctx, orgID, projectID, userID, role)
			return addErr
		}
		return err
	}
	if existing.ProjectRole != role {
		return r.client.ProjectMember.UpdateOneID(existing.ID).SetProjectRole(role).Exec(ctx)
	}
	return nil
}

func (r *entProjectRepository) RemoveMember(ctx context.Context, orgID, projectID, userID uuid.UUID) error {
	affected, err := r.client.ProjectMember.Delete().
		Where(
			projectmember.OrganizationIDEQ(orgID),
			projectmember.ProjectIDEQ(projectID),
			projectmember.UserIDEQ(userID),
		).
		Exec(ctx)
	if err != nil {
		return err
	}
	if affected == 0 {
		return &ent.NotFoundError{}
	}
	return nil
}

func (r *entProjectRepository) ListMembers(ctx context.Context, orgID, projectID uuid.UUID) ([]*ent.ProjectMember, error) {
	return r.client.ProjectMember.Query().
		Where(
			projectmember.OrganizationIDEQ(orgID),
			projectmember.ProjectIDEQ(projectID),
		).
		WithUser().
		Order(ent.Asc(projectmember.FieldCreatedAt)).
		All(ctx)
}

func (r *entProjectRepository) ExistsMember(ctx context.Context, projectID, userID uuid.UUID) (bool, error) {
	return r.client.ProjectMember.Query().
		Where(
			projectmember.ProjectIDEQ(projectID),
			projectmember.UserIDEQ(userID),
		).
		Exist(ctx)
}
