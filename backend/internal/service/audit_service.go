package service

import (
	"context"
	"log/slog"

	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/aurex/projectsphere/backend/internal/repository"
	"github.com/aurex/projectsphere/backend/internal/util"
	"github.com/google/uuid"
)

// AuditService records and queries immutable audit trail entries.
type AuditService interface {
	Record(ctx context.Context, orgID *uuid.UUID, actorID uuid.UUID, action, entityType string, entityID *uuid.UUID, details string)
	ListLogs(ctx context.Context, filter dto.AuditLogFilter, pg util.PaginationParams) (util.PaginatedResponse[dto.AuditLogResponse], error)
}

type auditService struct {
	auditRepo repository.AuditRepository
	logger    *slog.Logger
}

// NewAuditService creates an AuditService.
func NewAuditService(auditRepo repository.AuditRepository, logger *slog.Logger) AuditService {
	return &auditService{
		auditRepo: auditRepo,
		logger:    logger,
	}
}

func (s *auditService) Record(ctx context.Context, orgID *uuid.UUID, actorID uuid.UUID, action, entityType string, entityID *uuid.UUID, details string) {
	if actorID == uuid.Nil {
		return
	}
	_, err := s.auditRepo.Create(ctx, repository.CreateAuditLogParams{
		OrganizationID: orgID,
		ActorID:        actorID,
		Action:         action,
		EntityType:     entityType,
		EntityID:       entityID,
		Details:        details,
	})
	if err != nil {
		s.logger.Error("failed to persist audit log",
			slog.String("action", action),
			slog.String("entity_type", entityType),
			slog.String("error", err.Error()),
		)
	}
}

func (s *auditService) ListLogs(ctx context.Context, filter dto.AuditLogFilter, pg util.PaginationParams) (util.PaginatedResponse[dto.AuditLogResponse], error) {
	tc, ok := util.TenantFromContext(ctx)
	if !ok {
		return util.PaginatedResponse[dto.AuditLogResponse]{}, util.NewUnauthorizedError("UNAUTHORIZED", "Authentication required")
	}

	var (
		items []*ent.AuditLog
		total int
		err   error
	)

	switch tc.Role {
	case util.RoleSuperAdmin:
		items, total, err = s.auditRepo.ListPlatform(ctx, filter, pg)
	case util.RoleOrganizationAdmin:
		if tc.OrganizationID == nil {
			return util.PaginatedResponse[dto.AuditLogResponse]{}, util.NewForbiddenError("TENANT_SCOPE_REQUIRED", "Organization context required")
		}
		items, total, err = s.auditRepo.ListByOrganization(ctx, *tc.OrganizationID, filter, pg)
	default:
		return util.PaginatedResponse[dto.AuditLogResponse]{}, util.NewForbiddenError("FORBIDDEN", "You do not have permission to view audit history")
	}

	if err != nil {
		return util.PaginatedResponse[dto.AuditLogResponse]{}, util.NewInternalError(err)
	}

	results := make([]dto.AuditLogResponse, 0, len(items))
	for _, entry := range items {
		results = append(results, toAuditLogResponse(entry))
	}

	return util.NewPaginatedResponse(results, total, pg.Page, pg.PageSize), nil
}

func toAuditLogResponse(entry *ent.AuditLog) dto.AuditLogResponse {
	resp := dto.AuditLogResponse{
		ID:             entry.ID,
		OrganizationID: entry.OrganizationID,
		ActorID:        entry.ActorID,
		Action:         entry.Action,
		EntityType:     entry.EntityType,
		EntityID:       entry.EntityID,
		Details:        entry.Details,
		CreatedAt:      entry.CreatedAt,
	}
	if entry.Edges.Actor != nil {
		resp.ActorName = entry.Edges.Actor.FullName
		resp.ActorEmail = entry.Edges.Actor.Email
	}
	return resp
}
