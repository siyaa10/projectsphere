package repository

import (
	"context"
	"strings"

	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/ent/organization"
	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/google/uuid"
)

// CreateOrganizationParams holds validated parameters to persist an organization.
type CreateOrganizationParams struct {
	Name         string
	Code         string
	ContactEmail string
	ContactPhone string
	Address      string
}

// UpdateOrganizationParams holds validated parameters to update an organization.
type UpdateOrganizationParams struct {
	Name         string
	ContactEmail string
	ContactPhone string
	Address      string
}

// OrganizationRepository defines data access operations for organizations.
type OrganizationRepository interface {
	Create(ctx context.Context, params CreateOrganizationParams) (*ent.Organization, error)
	GetByID(ctx context.Context, id uuid.UUID) (*ent.Organization, error)
	GetByCode(ctx context.Context, code string) (*ent.Organization, error)
	ExistsByName(ctx context.Context, name string) (bool, error)
	ExistsByNameExcludingID(ctx context.Context, name string, excludeID uuid.UUID) (bool, error)
	ExistsByContactEmail(ctx context.Context, email string) (bool, error)
	ExistsByContactEmailExcludingID(ctx context.Context, email string, excludeID uuid.UUID) (bool, error)
	ExistsByCode(ctx context.Context, code string) (bool, error)
	List(ctx context.Context, filter dto.OrganizationFilter) ([]*ent.Organization, error)
	Update(ctx context.Context, id uuid.UUID, params UpdateOrganizationParams) (*ent.Organization, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status organization.Status) (*ent.Organization, error)
}

type entOrganizationRepository struct {
	client *ent.Client
}

// NewOrganizationRepository creates a new Ent-backed OrganizationRepository.
func NewOrganizationRepository(client *ent.Client) OrganizationRepository {
	return &entOrganizationRepository{client: client}
}

func (r *entOrganizationRepository) Create(ctx context.Context, params CreateOrganizationParams) (*ent.Organization, error) {
	builder := r.client.Organization.Create().
		SetName(strings.TrimSpace(params.Name)).
		SetCode(strings.ToLower(strings.TrimSpace(params.Code))).
		SetContactEmail(strings.ToLower(strings.TrimSpace(params.ContactEmail))).
		SetStatus(organization.StatusACTIVE)

	if phone := strings.TrimSpace(params.ContactPhone); phone != "" {
		builder.SetContactPhone(phone)
	}
	if addr := strings.TrimSpace(params.Address); addr != "" {
		builder.SetAddress(addr)
	}

	return builder.Save(ctx)
}

func (r *entOrganizationRepository) GetByID(ctx context.Context, id uuid.UUID) (*ent.Organization, error) {
	return r.client.Organization.Get(ctx, id)
}

func (r *entOrganizationRepository) GetByCode(ctx context.Context, code string) (*ent.Organization, error) {
	return r.client.Organization.Query().
		Where(organization.CodeEQ(strings.ToLower(strings.TrimSpace(code)))).
		Only(ctx)
}

func (r *entOrganizationRepository) ExistsByName(ctx context.Context, name string) (bool, error) {
	return r.client.Organization.Query().
		Where(organization.NameEqualFold(strings.TrimSpace(name))).
		Exist(ctx)
}

func (r *entOrganizationRepository) ExistsByNameExcludingID(ctx context.Context, name string, excludeID uuid.UUID) (bool, error) {
	return r.client.Organization.Query().
		Where(
			organization.NameEqualFold(strings.TrimSpace(name)),
			organization.IDNEQ(excludeID),
		).
		Exist(ctx)
}

func (r *entOrganizationRepository) ExistsByContactEmail(ctx context.Context, email string) (bool, error) {
	return r.client.Organization.Query().
		Where(organization.ContactEmailEqualFold(strings.TrimSpace(email))).
		Exist(ctx)
}

func (r *entOrganizationRepository) ExistsByContactEmailExcludingID(ctx context.Context, email string, excludeID uuid.UUID) (bool, error) {
	return r.client.Organization.Query().
		Where(
			organization.ContactEmailEqualFold(strings.TrimSpace(email)),
			organization.IDNEQ(excludeID),
		).
		Exist(ctx)
}

func (r *entOrganizationRepository) ExistsByCode(ctx context.Context, code string) (bool, error) {
	return r.client.Organization.Query().
		Where(organization.CodeEQ(strings.ToLower(strings.TrimSpace(code)))).
		Exist(ctx)
}

func (r *entOrganizationRepository) List(ctx context.Context, filter dto.OrganizationFilter) ([]*ent.Organization, error) {
	query := r.client.Organization.Query()

	if status := strings.ToUpper(strings.TrimSpace(filter.Status)); status != "" {
		query = query.Where(organization.StatusEQ(organization.Status(status)))
	}

	if search := strings.TrimSpace(filter.Search); search != "" {
		query = query.Where(
			organization.Or(
				organization.NameContainsFold(search),
				organization.CodeContainsFold(search),
				organization.ContactEmailContainsFold(search),
			),
		)
	}

	return query.Order(ent.Desc(organization.FieldCreatedAt)).All(ctx)
}

func (r *entOrganizationRepository) Update(ctx context.Context, id uuid.UUID, params UpdateOrganizationParams) (*ent.Organization, error) {
	return r.client.Organization.UpdateOneID(id).
		SetName(strings.TrimSpace(params.Name)).
		SetContactEmail(strings.ToLower(strings.TrimSpace(params.ContactEmail))).
		SetContactPhone(strings.TrimSpace(params.ContactPhone)).
		SetAddress(strings.TrimSpace(params.Address)).
		Save(ctx)
}

func (r *entOrganizationRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status organization.Status) (*ent.Organization, error) {
	return r.client.Organization.UpdateOneID(id).
		SetStatus(status).
		Save(ctx)
}
