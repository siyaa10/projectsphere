package repository

import (
	"context"
	"strings"

	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/ent/user"
	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/aurex/projectsphere/backend/internal/util"
	"github.com/google/uuid"
)

// CreateUserParams holds validated parameters to persist a user.
type CreateUserParams struct {
	OrganizationID *uuid.UUID
	FullName       string
	Email          string
	PasswordHash   string
	Role           user.Role
	Status         user.Status
}

// UpdateUserParams holds validated parameters to update an employee.
type UpdateUserParams struct {
	FullName string
	Email    string
	Role     user.Role
}

// UserRepository defines data access operations for users.
type UserRepository interface {
	Create(ctx context.Context, params CreateUserParams) (*ent.User, error)
	GetByEmail(ctx context.Context, email string) (*ent.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*ent.User, error)
	GetByIDScoped(ctx context.Context, id uuid.UUID) (*ent.User, error)
	ListByOrganization(ctx context.Context) ([]*ent.User, error)
	ListByOrganizationFiltered(ctx context.Context, filter dto.UserFilter) ([]*ent.User, error)
	UpdateScoped(ctx context.Context, id uuid.UUID, params UpdateUserParams) (*ent.User, error)
	UpdateStatusScoped(ctx context.Context, id uuid.UUID, status user.Status) (*ent.User, error)
	ExistsByEmail(ctx context.Context, email string) (bool, error)
	ExistsByEmailExcludingID(ctx context.Context, email string, excludeID uuid.UUID) (bool, error)
	CountSuperAdmins(ctx context.Context) (int, error)
}

type entUserRepository struct {
	client *ent.Client
}

// NewUserRepository creates a new Ent-backed UserRepository.
func NewUserRepository(client *ent.Client) UserRepository {
	return &entUserRepository{client: client}
}

func (r *entUserRepository) Create(ctx context.Context, params CreateUserParams) (*ent.User, error) {
	status := params.Status
	if status == "" {
		status = user.StatusACTIVE
	}

	builder := r.client.User.Create().
		SetFullName(strings.TrimSpace(params.FullName)).
		SetEmail(strings.ToLower(strings.TrimSpace(params.Email))).
		SetPasswordHash(params.PasswordHash).
		SetRole(params.Role).
		SetStatus(status)

	if params.OrganizationID != nil {
		builder.SetOrganizationID(*params.OrganizationID)
	}

	return builder.Save(ctx)
}

func (r *entUserRepository) GetByEmail(ctx context.Context, email string) (*ent.User, error) {
	return r.client.User.Query().
		Where(user.EmailEqualFold(strings.TrimSpace(email))).
		WithOrganization().
		Only(ctx)
}

func (r *entUserRepository) GetByID(ctx context.Context, id uuid.UUID) (*ent.User, error) {
	return r.client.User.Query().
		Where(user.IDEQ(id)).
		WithOrganization().
		Only(ctx)
}

// GetByIDScoped retrieves a user strictly within the authenticated caller's organization.
// This prevents cross-tenant user lookups via manipulated IDs.
func (r *entUserRepository) GetByIDScoped(ctx context.Context, id uuid.UUID) (*ent.User, error) {
	orgID, err := util.RequireTenantOrganizationID(ctx)
	if err != nil {
		return nil, err
	}

	return r.client.User.Query().
		Where(
			user.IDEQ(id),
			user.OrganizationIDEQ(orgID),
		).
		WithOrganization().
		Only(ctx)
}

// ListByOrganization retrieves all users belonging to the authenticated caller's organization.
func (r *entUserRepository) ListByOrganization(ctx context.Context) ([]*ent.User, error) {
	return r.ListByOrganizationFiltered(ctx, dto.UserFilter{})
}

// ListByOrganizationFiltered retrieves users belonging strictly to the authenticated caller's organization
// matching optional search, role, and status filters.
func (r *entUserRepository) ListByOrganizationFiltered(ctx context.Context, filter dto.UserFilter) ([]*ent.User, error) {
	orgID, err := util.RequireTenantOrganizationID(ctx)
	if err != nil {
		return nil, err
	}

	query := r.client.User.Query().
		Where(user.OrganizationIDEQ(orgID))

	if role := strings.ToUpper(strings.TrimSpace(filter.Role)); role != "" {
		query = query.Where(user.RoleEQ(user.Role(role)))
	}

	if status := strings.ToUpper(strings.TrimSpace(filter.Status)); status != "" {
		query = query.Where(user.StatusEQ(user.Status(status)))
	}

	if search := strings.TrimSpace(filter.Search); search != "" {
		query = query.Where(
			user.Or(
				user.FullNameContainsFold(search),
				user.EmailContainsFold(search),
			),
		)
	}

	return query.Order(ent.Desc(user.FieldCreatedAt)).All(ctx)
}

// UpdateScoped updates a user only if they belong to the authenticated caller's organization.
func (r *entUserRepository) UpdateScoped(ctx context.Context, id uuid.UUID, params UpdateUserParams) (*ent.User, error) {
	existing, err := r.GetByIDScoped(ctx, id)
	if err != nil {
		return nil, err
	}

	return r.client.User.UpdateOneID(existing.ID).
		SetFullName(strings.TrimSpace(params.FullName)).
		SetEmail(strings.ToLower(strings.TrimSpace(params.Email))).
		SetRole(params.Role).
		Save(ctx)
}

// UpdateStatusScoped updates a user's status only if they belong to the authenticated caller's organization.
func (r *entUserRepository) UpdateStatusScoped(ctx context.Context, id uuid.UUID, status user.Status) (*ent.User, error) {
	existing, err := r.GetByIDScoped(ctx, id)
	if err != nil {
		return nil, err
	}

	return r.client.User.UpdateOneID(existing.ID).
		SetStatus(status).
		Save(ctx)
}

func (r *entUserRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	return r.client.User.Query().
		Where(user.EmailEqualFold(strings.TrimSpace(email))).
		Exist(ctx)
}

func (r *entUserRepository) ExistsByEmailExcludingID(ctx context.Context, email string, excludeID uuid.UUID) (bool, error) {
	return r.client.User.Query().
		Where(
			user.EmailEqualFold(strings.TrimSpace(email)),
			user.IDNEQ(excludeID),
		).
		Exist(ctx)
}

func (r *entUserRepository) CountSuperAdmins(ctx context.Context) (int, error) {
	return r.client.User.Query().
		Where(user.RoleEQ(user.RoleSUPER_ADMIN)).
		Count(ctx)
}
