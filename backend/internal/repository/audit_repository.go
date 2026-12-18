package repository

import (
	"context"
	"strings"

	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/ent/auditlog"
	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/aurex/projectsphere/backend/internal/util"
	"github.com/google/uuid"
)

// CreateAuditLogParams holds immutable audit event fields.
type CreateAuditLogParams struct {
	OrganizationID *uuid.UUID
	ActorID        uuid.UUID
	Action         string
	EntityType     string
	EntityID       *uuid.UUID
	Details        string
}

// AuditRepository defines append-only data access for audit logs.
type AuditRepository interface {
	Create(ctx context.Context, params CreateAuditLogParams) (*ent.AuditLog, error)
	ListPlatform(ctx context.Context, filter dto.AuditLogFilter, pg util.PaginationParams) ([]*ent.AuditLog, int, error)
	ListByOrganization(ctx context.Context, orgID uuid.UUID, filter dto.AuditLogFilter, pg util.PaginationParams) ([]*ent.AuditLog, int, error)
}

type entAuditRepository struct {
	client *ent.Client
}

// NewAuditRepository creates an AuditRepository.
func NewAuditRepository(client *ent.Client) AuditRepository {
	return &entAuditRepository{client: client}
}

func (r *entAuditRepository) Create(ctx context.Context, params CreateAuditLogParams) (*ent.AuditLog, error) {
	builder := r.client.AuditLog.Create().
		SetActorID(params.ActorID).
		SetAction(params.Action).
		SetEntityType(params.EntityType)

	if params.OrganizationID != nil {
		builder.SetOrganizationID(*params.OrganizationID)
	}
	if params.EntityID != nil {
		builder.SetEntityID(*params.EntityID)
	}
	if params.Details != "" {
		builder.SetDetails(params.Details)
	}

	return builder.Save(ctx)
}

// ListPlatform returns only platform-level audit logs (organization_id IS NULL)
// so Super Admin does not receive unrestricted access to tenant business records.
func (r *entAuditRepository) ListPlatform(ctx context.Context, filter dto.AuditLogFilter, pg util.PaginationParams) ([]*ent.AuditLog, int, error) {
	query := r.client.AuditLog.Query().
		Where(auditlog.OrganizationIDIsNil()).
		WithActor()

	return r.applyFilterAndPaginate(ctx, query, filter, pg)
}

// ListByOrganization returns audit logs strictly scoped to the given organization.
func (r *entAuditRepository) ListByOrganization(ctx context.Context, orgID uuid.UUID, filter dto.AuditLogFilter, pg util.PaginationParams) ([]*ent.AuditLog, int, error) {
	query := r.client.AuditLog.Query().
		Where(auditlog.OrganizationIDEQ(orgID)).
		WithActor()

	return r.applyFilterAndPaginate(ctx, query, filter, pg)
}

func (r *entAuditRepository) applyFilterAndPaginate(ctx context.Context, query *ent.AuditLogQuery, filter dto.AuditLogFilter, pg util.PaginationParams) ([]*ent.AuditLog, int, error) {
	if action := strings.ToUpper(strings.TrimSpace(filter.Action)); action != "" {
		query = query.Where(auditlog.ActionEQ(action))
	}
	if entityType := strings.ToUpper(strings.TrimSpace(filter.EntityType)); entityType != "" {
		query = query.Where(auditlog.EntityTypeEQ(entityType))
	}
	if search := strings.TrimSpace(filter.Search); search != "" {
		query = query.Where(
			auditlog.Or(
				auditlog.ActionContainsFold(search),
				auditlog.EntityTypeContainsFold(search),
				auditlog.DetailsContainsFold(search),
			),
		)
	}

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	if pg.SortDir == "asc" {
		query = query.Order(ent.Asc(auditlog.FieldCreatedAt))
	} else {
		query = query.Order(ent.Desc(auditlog.FieldCreatedAt))
	}

	items, err := query.Offset(pg.Offset()).Limit(pg.PageSize).All(ctx)
	return items, total, err
}
