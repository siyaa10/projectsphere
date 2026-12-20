package service

import (
	"context"
	"log/slog"
	"strings"

	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/ent/user"
	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/aurex/projectsphere/backend/internal/repository"
	"github.com/aurex/projectsphere/backend/internal/util"
	"github.com/google/uuid"
)

// UserService handles organization-scoped employee management.
type UserService interface {
	CreateEmployee(ctx context.Context, req dto.CreateUserRequest) (*dto.UserResponse, error)
	ListEmployees(ctx context.Context, filter dto.UserFilter) ([]dto.UserResponse, error)
	GetEmployeeByID(ctx context.Context, id uuid.UUID) (*dto.UserResponse, error)
	UpdateEmployee(ctx context.Context, id uuid.UUID, req dto.UpdateUserRequest) (*dto.UserResponse, error)
	UpdateEmployeeStatus(ctx context.Context, id uuid.UUID, status string) (*dto.UserResponse, error)
}

type userService struct {
	userRepo repository.UserRepository
	invRepo  repository.InvitationRepository
	auditSvc AuditService
	logger   *slog.Logger
}

// NewUserService creates a new UserService.
func NewUserService(userRepo repository.UserRepository, invRepo repository.InvitationRepository, auditSvc AuditService, logger *slog.Logger) UserService {
	return &userService{
		userRepo: userRepo,
		invRepo:  invRepo,
		auditSvc: auditSvc,
		logger:   logger,
	}
}

func (s *userService) CreateEmployee(ctx context.Context, req dto.CreateUserRequest) (*dto.UserResponse, error) {
	orgID, err := util.RequireTenantOrganizationID(ctx)
	if err != nil {
		return nil, err
	}

	targetRole, err := validateAssignableEmployeeRole(req.Role)
	if err != nil {
		return nil, err
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	exists, err := s.userRepo.ExistsByEmail(ctx, email)
	if err != nil {
		return nil, util.NewInternalError(err)
	}
	if exists {
		return nil, util.NewConflictError("EMAIL_EXISTS", "A user with this email address already exists")
	}

	hash, err := util.HashPassword(req.Password)
	if err != nil {
		return nil, util.NewBadRequestError("INVALID_PASSWORD", err.Error())
	}

	created, err := s.userRepo.Create(ctx, repository.CreateUserParams{
		OrganizationID: &orgID,
		FullName:       req.FullName,
		Email:          email,
		PasswordHash:   hash,
		Role:           targetRole,
		Status:         user.StatusACTIVE,
	})
	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, util.NewConflictError("EMAIL_EXISTS", "A user with this email address already exists")
		}
		s.logger.Error("failed to create employee", slog.String("error", err.Error()))
		return nil, util.NewInternalError(err)
	}

	s.logger.Info("employee created",
		slog.String("user_id", created.ID.String()),
		slog.String("organization_id", orgID.String()),
		slog.String("role", string(created.Role)),
	)

	if tc, ok := util.TenantFromContext(ctx); ok && s.auditSvc != nil {
		s.auditSvc.Record(ctx, &orgID, tc.UserID, "EMPLOYEE_CREATED", "USER", &created.ID, "Created employee "+created.FullName+" ("+string(created.Role)+")")
	}

	resp := toUserResponse(created)
	return &resp, nil
}

func (s *userService) ListEmployees(ctx context.Context, filter dto.UserFilter) ([]dto.UserResponse, error) {
	if _, err := util.RequireTenantOrganizationID(ctx); err != nil {
		return nil, err
	}

	if filter.Role != "" {
		upperRole := strings.ToUpper(strings.TrimSpace(filter.Role))
		if !util.IsValidRole(upperRole) || upperRole == util.RoleSuperAdmin {
			return nil, util.NewBadRequestError("INVALID_ROLE_FILTER", "Invalid role filter")
		}
		filter.Role = upperRole
	}

	if filter.Status != "" {
		upperStatus := strings.ToUpper(strings.TrimSpace(filter.Status))
		if upperStatus != string(user.StatusACTIVE) && upperStatus != string(user.StatusINACTIVE) {
			return nil, util.NewBadRequestError("INVALID_STATUS_FILTER", "Status filter must be ACTIVE or INACTIVE")
		}
		filter.Status = upperStatus
	}

	users, err := s.userRepo.ListByOrganizationFiltered(ctx, filter)
	if err != nil {
		s.logger.Error("failed to list employees", slog.String("error", err.Error()))
		return nil, util.NewInternalError(err)
	}

	results := make([]dto.UserResponse, 0, len(users))
	for _, u := range users {
		results = append(results, toUserResponse(u))
	}
	return results, nil
}

func (s *userService) GetEmployeeByID(ctx context.Context, id uuid.UUID) (*dto.UserResponse, error) {
	u, err := s.userRepo.GetByIDScoped(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, util.NewNotFoundError("USER_NOT_FOUND", "Employee not found")
		}
		return nil, util.AsAppError(err)
	}

	resp := toUserResponse(u)
	return &resp, nil
}

func (s *userService) UpdateEmployee(ctx context.Context, id uuid.UUID, req dto.UpdateUserRequest) (*dto.UserResponse, error) {
	existing, err := s.userRepo.GetByIDScoped(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, util.NewNotFoundError("USER_NOT_FOUND", "Employee not found")
		}
		return nil, util.AsAppError(err)
	}

	targetRole, err := validateAssignableEmployeeRole(req.Role)
	if err != nil {
		return nil, err
	}

	// Prevent demoting or altering an existing Organization Admin's role via employee edit
	if string(existing.Role) == util.RoleOrganizationAdmin && string(targetRole) != util.RoleOrganizationAdmin {
		return nil, util.NewForbiddenError("ROLE_CHANGE_FORBIDDEN", "Cannot change an Organization Admin's role via employee management")
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	emailExists, err := s.userRepo.ExistsByEmailExcludingID(ctx, email, existing.ID)
	if err != nil {
		return nil, util.NewInternalError(err)
	}
	if emailExists {
		return nil, util.NewConflictError("EMAIL_EXISTS", "A user with this email address already exists")
	}

	updated, err := s.userRepo.UpdateScoped(ctx, existing.ID, repository.UpdateUserParams{
		FullName: req.FullName,
		Email:    email,
		Role:     targetRole,
	})
	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, util.NewConflictError("EMAIL_EXISTS", "A user with this email address already exists")
		}
		return nil, util.AsAppError(err)
	}

	s.logger.Info("employee updated",
		slog.String("user_id", updated.ID.String()),
		slog.String("role", string(updated.Role)),
	)

	if tc, ok := util.TenantFromContext(ctx); ok && s.auditSvc != nil {
		s.auditSvc.Record(ctx, tc.OrganizationID, tc.UserID, "EMPLOYEE_UPDATED", "USER", &updated.ID, "Updated employee "+updated.FullName+" (role: "+string(updated.Role)+")")
	}

	resp := toUserResponse(updated)
	return &resp, nil
}

func (s *userService) UpdateEmployeeStatus(ctx context.Context, id uuid.UUID, statusStr string) (*dto.UserResponse, error) {
	tc, ok := util.TenantFromContext(ctx)
	if !ok {
		return nil, util.NewUnauthorizedError("UNAUTHORIZED", "Authentication required")
	}

	var targetStatus user.Status
	switch strings.ToUpper(strings.TrimSpace(statusStr)) {
	case string(user.StatusACTIVE):
		targetStatus = user.StatusACTIVE
	case string(user.StatusINACTIVE):
		targetStatus = user.StatusINACTIVE
	default:
		return nil, util.NewBadRequestError("INVALID_STATUS", "Status must be ACTIVE or INACTIVE")
	}

	if tc.UserID == id && targetStatus == user.StatusINACTIVE {
		return nil, util.NewBadRequestError("CANNOT_DEACTIVATE_SELF", "You cannot deactivate your own account")
	}

	if targetStatus == user.StatusACTIVE && s.invRepo != nil {
		pending, err := s.invRepo.HasPendingForUser(ctx, id)
		if err != nil {
			return nil, util.NewInternalError(err)
		}
		if pending {
			return nil, util.NewBadRequestError("INVITATION_PENDING", "Cannot activate account before the user accepts their onboarding invitation")
		}
	}

	updated, err := s.userRepo.UpdateStatusScoped(ctx, id, targetStatus)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, util.NewNotFoundError("USER_NOT_FOUND", "Employee not found")
		}
		return nil, util.AsAppError(err)
	}

	s.logger.Info("employee status updated",
		slog.String("user_id", updated.ID.String()),
		slog.String("status", string(updated.Status)),
	)

	if s.auditSvc != nil {
		s.auditSvc.Record(ctx, tc.OrganizationID, tc.UserID, "EMPLOYEE_STATUS_UPDATED", "USER", &updated.ID, "Set employee "+updated.FullName+" status to "+string(updated.Status))
	}

	resp := toUserResponse(updated)
	return &resp, nil
}

// validateAssignableEmployeeRole enforces that Organization Admins can only assign
// PROJECT_MANAGER and TEAM_MEMBER roles, preventing privilege escalation to SUPER_ADMIN
// or unauthorized ORGANIZATION_ADMIN assignment.
func validateAssignableEmployeeRole(roleStr string) (user.Role, error) {
	upper := strings.ToUpper(strings.TrimSpace(roleStr))
	switch upper {
	case util.RoleProjectManager:
		return user.RolePROJECT_MANAGER, nil
	case util.RoleTeamMember:
		return user.RoleTEAM_MEMBER, nil
	case util.RoleSuperAdmin, util.RoleOrganizationAdmin:
		return "", util.NewForbiddenError(
			"ROLE_ASSIGNMENT_FORBIDDEN",
			"Organization Admins can only assign PROJECT_MANAGER or TEAM_MEMBER roles",
		)
	default:
		return "", util.NewBadRequestError(
			"INVALID_ROLE",
			"Role must be PROJECT_MANAGER or TEAM_MEMBER",
		)
	}
}

func toUserResponse(u *ent.User) dto.UserResponse {
	return dto.UserResponse{
		ID:             u.ID,
		OrganizationID: u.OrganizationID,
		FullName:       u.FullName,
		Email:          u.Email,
		Role:           string(u.Role),
		Status:         string(u.Status),
		CreatedAt:      u.CreatedAt,
		UpdatedAt:      u.UpdatedAt,
	}
}
