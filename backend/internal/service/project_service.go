package service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/ent/project"
	"github.com/aurex/projectsphere/backend/ent/projectmember"
	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/aurex/projectsphere/backend/internal/repository"
	"github.com/aurex/projectsphere/backend/internal/util"
	"github.com/google/uuid"
)

// ProjectService handles tenant-scoped project and membership business logic.
type ProjectService interface {
	CreateProject(ctx context.Context, req dto.CreateProjectRequest) (*dto.ProjectResponse, error)
	ListProjects(ctx context.Context, filter dto.ProjectFilter, pg util.PaginationParams) (util.PaginatedResponse[dto.ProjectResponse], error)
	GetProjectByID(ctx context.Context, id uuid.UUID) (*dto.ProjectResponse, error)
	UpdateProject(ctx context.Context, id uuid.UUID, req dto.UpdateProjectRequest) (*dto.ProjectResponse, error)
	DeleteProject(ctx context.Context, id uuid.UUID) error

	ListMembers(ctx context.Context, projectID uuid.UUID) ([]dto.ProjectMemberResponse, error)
	AddMember(ctx context.Context, projectID uuid.UUID, req dto.AddProjectMemberRequest) (*dto.ProjectMemberResponse, error)
	RemoveMember(ctx context.Context, projectID, userID uuid.UUID) error
}

type projectService struct {
	projectRepo repository.ProjectRepository
	userRepo    repository.UserRepository
	storage     *util.LocalFileStorage
	notifSvc    NotificationService
	auditSvc    AuditService
	logger      *slog.Logger
}

// NewProjectService creates a ProjectService.
func NewProjectService(
	projectRepo repository.ProjectRepository,
	userRepo repository.UserRepository,
	storage *util.LocalFileStorage,
	notifSvc NotificationService,
	auditSvc AuditService,
	logger *slog.Logger,
) ProjectService {
	return &projectService{
		projectRepo: projectRepo,
		userRepo:    userRepo,
		storage:     storage,
		notifSvc:    notifSvc,
		auditSvc:    auditSvc,
		logger:      logger,
	}
}

func (s *projectService) CreateProject(ctx context.Context, req dto.CreateProjectRequest) (*dto.ProjectResponse, error) {
	orgID, err := util.RequireTenantOrganizationID(ctx)
	if err != nil {
		return nil, err
	}
	tc, _ := util.TenantFromContext(ctx)

	if req.StartDate != nil && req.EndDate != nil && req.EndDate.Before(*req.StartDate) {
		return nil, util.NewBadRequestError("INVALID_DATE_RANGE", "End date cannot be earlier than start date")
	}

	managerID := req.ManagerID
	if tc.Role == util.RoleProjectManager && managerID == nil {
		managerID = &tc.UserID
	}

	if managerID != nil {
		if err := s.validateOrganizationUser(ctx, *managerID, true); err != nil {
			return nil, err
		}
	}

	priority := project.PriorityMEDIUM
	if req.Priority != "" {
		priority = project.Priority(req.Priority)
	}
	status := project.StatusPLANNING
	if req.Status != "" {
		status = project.Status(req.Status)
	}

	created, err := s.projectRepo.Create(ctx, repository.CreateProjectParams{
		OrganizationID: orgID,
		Name:           req.Name,
		Description:    req.Description,
		StartDate:      req.StartDate,
		EndDate:        req.EndDate,
		Priority:       priority,
		Status:         status,
		ManagerID:      managerID,
	})
	if err != nil {
		return nil, util.NewInternalError(err)
	}

	if managerID != nil {
		_ = s.projectRepo.UpsertMemberRole(ctx, orgID, created.ID, *managerID, projectmember.ProjectRoleMANAGER)
		if *managerID != tc.UserID {
			s.notifSvc.Notify(ctx, repository.CreateNotificationParams{
				OrganizationID: &orgID,
				UserID:         *managerID,
				Type:           "PROJECT_ASSIGNED",
				Title:          "Assigned as Project Manager",
				Message:        fmt.Sprintf("You have been assigned to manage project '%s'.", created.Name),
				EntityType:     "PROJECT",
				EntityID:       &created.ID,
			})
		}
	}

	s.auditSvc.Record(ctx, &orgID, tc.UserID, "PROJECT_CREATED", "PROJECT", &created.ID, fmt.Sprintf("Created project '%s'", created.Name))

	loaded, err := s.projectRepo.GetByIDScoped(ctx, created.ID)
	if err != nil {
		return nil, util.NewInternalError(err)
	}
	resp := toProjectResponse(loaded)
	return &resp, nil
}

func (s *projectService) ListProjects(ctx context.Context, filter dto.ProjectFilter, pg util.PaginationParams) (util.PaginatedResponse[dto.ProjectResponse], error) {
	if _, err := util.RequireTenantOrganizationID(ctx); err != nil {
		return util.PaginatedResponse[dto.ProjectResponse]{}, err
	}
	tc, _ := util.TenantFromContext(ctx)

	var restrictToUser *uuid.UUID
	if tc.Role == util.RoleTeamMember || tc.Role == util.RoleProjectManager {
		restrictToUser = &tc.UserID
	}

	items, total, err := s.projectRepo.ListScoped(ctx, filter, pg, restrictToUser)
	if err != nil {
		return util.PaginatedResponse[dto.ProjectResponse]{}, util.NewInternalError(err)
	}

	results := make([]dto.ProjectResponse, 0, len(items))
	for _, p := range items {
		results = append(results, toProjectResponse(p))
	}
	return util.NewPaginatedResponse(results, total, pg.Page, pg.PageSize), nil
}

func (s *projectService) GetProjectByID(ctx context.Context, id uuid.UUID) (*dto.ProjectResponse, error) {
	p, err := s.projectRepo.GetByIDScoped(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, util.NewNotFoundError("PROJECT_NOT_FOUND", "Project not found")
		}
		return nil, util.AsAppError(err)
	}

	tc, _ := util.TenantFromContext(ctx)
	if err := s.ensureCanViewProject(ctx, p, tc); err != nil {
		return nil, err
	}

	resp := toProjectResponse(p)
	return &resp, nil
}

func (s *projectService) UpdateProject(ctx context.Context, id uuid.UUID, req dto.UpdateProjectRequest) (*dto.ProjectResponse, error) {
	orgID, err := util.RequireTenantOrganizationID(ctx)
	if err != nil {
		return nil, err
	}
	tc, _ := util.TenantFromContext(ctx)

	existing, err := s.projectRepo.GetByIDScoped(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, util.NewNotFoundError("PROJECT_NOT_FOUND", "Project not found")
		}
		return nil, util.AsAppError(err)
	}

	if err := s.ensureCanManageProject(existing, tc); err != nil {
		return nil, err
	}

	if req.StartDate != nil && req.EndDate != nil && req.EndDate.Before(*req.StartDate) {
		return nil, util.NewBadRequestError("INVALID_DATE_RANGE", "End date cannot be earlier than start date")
	}

	if req.ManagerID != nil {
		if err := s.validateOrganizationUser(ctx, *req.ManagerID, true); err != nil {
			return nil, err
		}
	}

	priority := existing.Priority
	if req.Priority != "" {
		priority = project.Priority(req.Priority)
	}
	status := existing.Status
	if req.Status != "" {
		status = project.Status(req.Status)
	}

	updated, err := s.projectRepo.UpdateScoped(ctx, id, repository.UpdateProjectParams{
		Name:           req.Name,
		Description:    req.Description,
		StartDate:      req.StartDate,
		EndDate:        req.EndDate,
		Priority:       priority,
		Status:         status,
		ManagerID:      req.ManagerID,
		ClearManagerID: req.ManagerID == nil,
	})
	if err != nil {
		return nil, util.AsAppError(err)
	}

	if req.ManagerID != nil {
		_ = s.projectRepo.UpsertMemberRole(ctx, orgID, updated.ID, *req.ManagerID, projectmember.ProjectRoleMANAGER)
		if existing.ManagerID == nil || *existing.ManagerID != *req.ManagerID {
			s.notifSvc.Notify(ctx, repository.CreateNotificationParams{
				OrganizationID: &orgID,
				UserID:         *req.ManagerID,
				Type:           "PROJECT_ASSIGNED",
				Title:          "Assigned as Project Manager",
				Message:        fmt.Sprintf("You have been assigned to manage project '%s'.", updated.Name),
				EntityType:     "PROJECT",
				EntityID:       &updated.ID,
			})
		}
	}

	s.auditSvc.Record(ctx, &orgID, tc.UserID, "PROJECT_UPDATED", "PROJECT", &updated.ID, fmt.Sprintf("Updated project '%s' (status: %s)", updated.Name, updated.Status))

	resp := toProjectResponse(updated)
	return &resp, nil
}

func (s *projectService) DeleteProject(ctx context.Context, id uuid.UUID) error {
	orgID, err := util.RequireTenantOrganizationID(ctx)
	if err != nil {
		return err
	}
	tc, _ := util.TenantFromContext(ctx)

	existing, err := s.projectRepo.GetByIDScoped(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return util.NewNotFoundError("PROJECT_NOT_FOUND", "Project not found")
		}
		return util.AsAppError(err)
	}

	if err := s.ensureCanManageProject(existing, tc); err != nil {
		return err
	}

	storedFilenames, err := s.projectRepo.DeleteScoped(ctx, id)
	if err != nil {
		return util.AsAppError(err)
	}

	if s.storage != nil {
		for _, filename := range storedFilenames {
			if delErr := s.storage.Delete(filename); delErr != nil {
				s.logger.Warn("failed to remove attachment file after project deletion",
					slog.String("project_id", id.String()),
					slog.String("stored_filename", filename),
					slog.String("error", delErr.Error()),
				)
			}
		}
	}

	s.auditSvc.Record(ctx, &orgID, tc.UserID, "PROJECT_DELETED", "PROJECT", &id, fmt.Sprintf("Deleted project '%s'", existing.Name))
	return nil
}

func (s *projectService) ListMembers(ctx context.Context, projectID uuid.UUID) ([]dto.ProjectMemberResponse, error) {
	orgID, err := util.RequireTenantOrganizationID(ctx)
	if err != nil {
		return nil, err
	}
	tc, _ := util.TenantFromContext(ctx)

	p, err := s.projectRepo.GetByIDScoped(ctx, projectID)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, util.NewNotFoundError("PROJECT_NOT_FOUND", "Project not found")
		}
		return nil, util.AsAppError(err)
	}

	if err := s.ensureCanViewProject(ctx, p, tc); err != nil {
		return nil, err
	}

	members, err := s.projectRepo.ListMembers(ctx, orgID, projectID)
	if err != nil {
		return nil, util.NewInternalError(err)
	}

	results := make([]dto.ProjectMemberResponse, 0, len(members))
	for _, m := range members {
		results = append(results, toProjectMemberResponse(m))
	}
	return results, nil
}

func (s *projectService) AddMember(ctx context.Context, projectID uuid.UUID, req dto.AddProjectMemberRequest) (*dto.ProjectMemberResponse, error) {
	orgID, err := util.RequireTenantOrganizationID(ctx)
	if err != nil {
		return nil, err
	}
	tc, _ := util.TenantFromContext(ctx)

	p, err := s.projectRepo.GetByIDScoped(ctx, projectID)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, util.NewNotFoundError("PROJECT_NOT_FOUND", "Project not found")
		}
		return nil, util.AsAppError(err)
	}

	if err := s.ensureCanManageProject(p, tc); err != nil {
		return nil, err
	}

	if err := s.validateOrganizationUser(ctx, req.UserID, false); err != nil {
		return nil, err
	}

	exists, err := s.projectRepo.ExistsMember(ctx, projectID, req.UserID)
	if err != nil {
		return nil, util.NewInternalError(err)
	}
	if exists {
		return nil, util.NewConflictError("DUPLICATE_MEMBERSHIP", "User is already a member of this project")
	}

	role := projectmember.ProjectRoleMEMBER
	if strings.EqualFold(req.ProjectRole, "MANAGER") {
		role = projectmember.ProjectRoleMANAGER
	}

	member, err := s.projectRepo.AddMember(ctx, orgID, projectID, req.UserID, role)
	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, util.NewConflictError("DUPLICATE_MEMBERSHIP", "User is already a member of this project")
		}
		return nil, util.NewInternalError(err)
	}

	s.notifSvc.Notify(ctx, repository.CreateNotificationParams{
		OrganizationID: &orgID,
		UserID:         req.UserID,
		Type:           "PROJECT_MEMBERSHIP",
		Title:          "Added to Project",
		Message:        fmt.Sprintf("You have been added to project '%s'.", p.Name),
		EntityType:     "PROJECT",
		EntityID:       &p.ID,
	})
	s.auditSvc.Record(ctx, &orgID, tc.UserID, "PROJECT_MEMBER_ADDED", "PROJECT", &p.ID, fmt.Sprintf("Added user %s to project '%s' as %s", req.UserID, p.Name, role))

	resp := toProjectMemberResponse(member)
	return &resp, nil
}

func (s *projectService) RemoveMember(ctx context.Context, projectID, userID uuid.UUID) error {
	orgID, err := util.RequireTenantOrganizationID(ctx)
	if err != nil {
		return err
	}
	tc, _ := util.TenantFromContext(ctx)

	p, err := s.projectRepo.GetByIDScoped(ctx, projectID)
	if err != nil {
		if ent.IsNotFound(err) {
			return util.NewNotFoundError("PROJECT_NOT_FOUND", "Project not found")
		}
		return util.AsAppError(err)
	}

	if err := s.ensureCanManageProject(p, tc); err != nil {
		return err
	}

	if err := s.projectRepo.RemoveMember(ctx, orgID, projectID, userID); err != nil {
		if ent.IsNotFound(err) {
			return util.NewNotFoundError("MEMBER_NOT_FOUND", "Project member not found")
		}
		return util.NewInternalError(err)
	}

	s.notifSvc.Notify(ctx, repository.CreateNotificationParams{
		OrganizationID: &orgID,
		UserID:         userID,
		Type:           "PROJECT_MEMBERSHIP",
		Title:          "Removed from Project",
		Message:        fmt.Sprintf("You have been removed from project '%s'.", p.Name),
		EntityType:     "PROJECT",
		EntityID:       &p.ID,
	})
	s.auditSvc.Record(ctx, &orgID, tc.UserID, "PROJECT_MEMBER_REMOVED", "PROJECT", &p.ID, fmt.Sprintf("Removed user %s from project '%s'", userID, p.Name))
	return nil
}

func (s *projectService) validateOrganizationUser(ctx context.Context, userID uuid.UUID, requireManagerRole bool) error {
	u, err := s.userRepo.GetByIDScoped(ctx, userID)
	if err != nil {
		if ent.IsNotFound(err) {
			return util.NewBadRequestError("INVALID_ORGANIZATION_USER", "Specified user does not belong to your organization")
		}
		return util.AsAppError(err)
	}
	if requireManagerRole && string(u.Role) != util.RoleProjectManager && string(u.Role) != util.RoleOrganizationAdmin {
		return util.NewBadRequestError("INVALID_PROJECT_MANAGER", "Project manager must have PROJECT_MANAGER or ORGANIZATION_ADMIN role")
	}
	return nil
}

func (s *projectService) ensureCanViewProject(ctx context.Context, p *ent.Project, tc util.TenantContext) error {
	if tc.Role == util.RoleOrganizationAdmin {
		return nil
	}
	if p.ManagerID != nil && *p.ManagerID == tc.UserID {
		return nil
	}
	isMem, err := s.projectRepo.ExistsMember(ctx, p.ID, tc.UserID)
	if err != nil {
		return util.NewInternalError(err)
	}
	if !isMem {
		return util.NewForbiddenError("PROJECT_ACCESS_DENIED", "You are not a member of this project")
	}
	return nil
}

func (s *projectService) ensureCanManageProject(p *ent.Project, tc util.TenantContext) error {
	if tc.Role == util.RoleOrganizationAdmin {
		return nil
	}
	if tc.Role == util.RoleProjectManager && p.ManagerID != nil && *p.ManagerID == tc.UserID {
		return nil
	}
	return util.NewForbiddenError("PROJECT_MANAGE_DENIED", "You do not have permission to manage this project")
}

func toProjectResponse(p *ent.Project) dto.ProjectResponse {
	resp := dto.ProjectResponse{
		ID:             p.ID,
		OrganizationID: p.OrganizationID,
		Name:           p.Name,
		Description:    p.Description,
		StartDate:      p.StartDate,
		EndDate:        p.EndDate,
		Priority:       string(p.Priority),
		Status:         string(p.Status),
		ManagerID:      p.ManagerID,
		MemberCount:    len(p.Edges.Members),
		TaskCount:      len(p.Edges.Tasks),
		CreatedAt:      p.CreatedAt,
		UpdatedAt:      p.UpdatedAt,
	}
	if p.Edges.Manager != nil {
		resp.ManagerName = p.Edges.Manager.FullName
	}
	return resp
}

func toProjectMemberResponse(m *ent.ProjectMember) dto.ProjectMemberResponse {
	resp := dto.ProjectMemberResponse{
		ID:          m.ID,
		ProjectID:   m.ProjectID,
		UserID:      m.UserID,
		ProjectRole: string(m.ProjectRole),
		CreatedAt:   m.CreatedAt,
	}
	if m.Edges.User != nil {
		resp.FullName = m.Edges.User.FullName
		resp.Email = m.Edges.User.Email
		resp.UserRole = string(m.Edges.User.Role)
	}
	return resp
}
