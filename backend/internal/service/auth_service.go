package service

import (
	"context"
	"log/slog"
	"strings"

	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/ent/organization"
	"github.com/aurex/projectsphere/backend/ent/user"
	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/aurex/projectsphere/backend/internal/repository"
	"github.com/aurex/projectsphere/backend/internal/util"
	"github.com/google/uuid"
)

// AuthService handles authentication, current-user resolution, and Super Admin bootstrap.
type AuthService interface {
	Login(ctx context.Context, req dto.LoginRequest) (*dto.LoginResponse, error)
	GetCurrentUser(ctx context.Context, userID uuid.UUID) (*dto.UserSummary, error)
	BootstrapSuperAdmin(ctx context.Context, email, password, fullName string) error
}

type authService struct {
	userRepo   repository.UserRepository
	jwtManager *util.JWTManager
	logger     *slog.Logger
}

// NewAuthService creates a new AuthService.
func NewAuthService(userRepo repository.UserRepository, jwtManager *util.JWTManager, logger *slog.Logger) AuthService {
	return &authService{
		userRepo:   userRepo,
		jwtManager: jwtManager,
		logger:     logger,
	}
}

func (s *authService) Login(ctx context.Context, req dto.LoginRequest) (*dto.LoginResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))

	u, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, util.NewUnauthorizedError("INVALID_CREDENTIALS", "Invalid email or password")
		}
		s.logger.Error("failed to query user during login", slog.String("error", err.Error()))
		return nil, util.NewInternalError(err)
	}

	if err := util.VerifyPassword(u.PasswordHash, req.Password); err != nil {
		return nil, util.NewUnauthorizedError("INVALID_CREDENTIALS", "Invalid email or password")
	}

	if u.Status != user.StatusACTIVE {
		return nil, util.NewForbiddenError("USER_INACTIVE", "Your user account is deactivated")
	}

	// Tenant users must belong to an ACTIVE organization.
	if string(u.Role) != util.RoleSuperAdmin {
		if u.OrganizationID == nil || u.Edges.Organization == nil {
			return nil, util.NewForbiddenError("ORGANIZATION_REQUIRED", "Tenant user is not associated with an organization")
		}
		if u.Edges.Organization.Status != organization.StatusACTIVE {
			return nil, util.NewForbiddenError("ORGANIZATION_INACTIVE", "Your organization is currently deactivated")
		}
	}

	token, expiresAt, err := s.jwtManager.GenerateToken(u.ID, u.OrganizationID, string(u.Role), u.Email)
	if err != nil {
		s.logger.Error("failed to generate JWT token", slog.String("user_id", u.ID.String()), slog.String("error", err.Error()))
		return nil, util.NewInternalError(err)
	}

	s.logger.Info("user authenticated",
		slog.String("user_id", u.ID.String()),
		slog.String("role", string(u.Role)),
	)

	return &dto.LoginResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresAt:   expiresAt,
		User:        toUserSummary(u),
	}, nil
}

func (s *authService) GetCurrentUser(ctx context.Context, userID uuid.UUID) (*dto.UserSummary, error) {
	u, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, util.NewUnauthorizedError("USER_NOT_FOUND", "Authenticated user no longer exists")
		}
		s.logger.Error("failed to load current user", slog.String("user_id", userID.String()), slog.String("error", err.Error()))
		return nil, util.NewInternalError(err)
	}

	if u.Status != user.StatusACTIVE {
		return nil, util.NewForbiddenError("USER_INACTIVE", "Your user account is deactivated")
	}

	if string(u.Role) != util.RoleSuperAdmin {
		if u.Edges.Organization == nil || u.Edges.Organization.Status != organization.StatusACTIVE {
			return nil, util.NewForbiddenError("ORGANIZATION_INACTIVE", "Your organization is currently deactivated")
		}
	}

	summary := toUserSummary(u)
	return &summary, nil
}

func (s *authService) BootstrapSuperAdmin(ctx context.Context, email, password, fullName string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || password == "" {
		return util.NewBadRequestError("INVALID_BOOTSTRAP_CONFIG", "SUPER_ADMIN_EMAIL and SUPER_ADMIN_PASSWORD must be provided")
	}

	count, err := s.userRepo.CountSuperAdmins(ctx)
	if err != nil {
		return util.NewInternalError(err)
	}
	if count > 0 {
		s.logger.Info("super admin already exists; skipping bootstrap")
		return nil
	}

	exists, err := s.userRepo.ExistsByEmail(ctx, email)
	if err != nil {
		return util.NewInternalError(err)
	}
	if exists {
		return util.NewConflictError("EMAIL_EXISTS", "A user with the configured Super Admin email already exists")
	}

	hash, err := util.HashPassword(password)
	if err != nil {
		return util.NewBadRequestError("INVALID_PASSWORD", err.Error())
	}

	if strings.TrimSpace(fullName) == "" {
		fullName = "Platform Super Admin"
	}

	created, err := s.userRepo.Create(ctx, repository.CreateUserParams{
		OrganizationID: nil,
		FullName:       fullName,
		Email:          email,
		PasswordHash:   hash,
		Role:           user.RoleSUPER_ADMIN,
		Status:         user.StatusACTIVE,
	})
	if err != nil {
		return util.NewInternalError(err)
	}

	s.logger.Info("initial super admin created",
		slog.String("user_id", created.ID.String()),
		slog.String("email", created.Email),
	)
	return nil
}

func toUserSummary(u *ent.User) dto.UserSummary {
	summary := dto.UserSummary{
		ID:             u.ID,
		OrganizationID: u.OrganizationID,
		FullName:       u.FullName,
		Email:          u.Email,
		Role:           string(u.Role),
		Status:         string(u.Status),
		CreatedAt:      u.CreatedAt,
		UpdatedAt:      u.UpdatedAt,
	}
	if u.Edges.Organization != nil {
		orgName := u.Edges.Organization.Name
		orgCode := u.Edges.Organization.Code
		summary.OrganizationName = &orgName
		summary.OrganizationCode = &orgCode
	}
	return summary
}
