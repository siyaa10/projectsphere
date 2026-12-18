package service

import (
	"context"
	"log/slog"
	"strings"

	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/ent/organization"
	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/aurex/projectsphere/backend/internal/repository"
	"github.com/aurex/projectsphere/backend/internal/util"
	"github.com/google/uuid"
)

// OrganizationService handles platform-level and tenant-self organization management.
type OrganizationService interface {
	CreateOrganization(ctx context.Context, req dto.CreateOrganizationRequest) (*dto.OrganizationResponse, error)
	ListOrganizations(ctx context.Context, filter dto.OrganizationFilter) ([]dto.OrganizationResponse, error)
	GetOrganizationByID(ctx context.Context, id uuid.UUID) (*dto.OrganizationResponse, error)
	UpdateOrganization(ctx context.Context, id uuid.UUID, req dto.UpdateOrganizationRequest) (*dto.OrganizationResponse, error)
	UpdateOrganizationStatus(ctx context.Context, id uuid.UUID, status string) (*dto.OrganizationResponse, error)
	GetMyOrganization(ctx context.Context) (*dto.OrganizationResponse, error)
	UpdateMyOrganization(ctx context.Context, req dto.UpdateOrganizationRequest) (*dto.OrganizationResponse, error)
}

type organizationService struct {
	orgRepo  repository.OrganizationRepository
	auditSvc AuditService
	logger   *slog.Logger
}

// NewOrganizationService creates a new OrganizationService.
func NewOrganizationService(orgRepo repository.OrganizationRepository, auditSvc AuditService, logger *slog.Logger) OrganizationService {
	return &organizationService{
		orgRepo:  orgRepo,
		auditSvc: auditSvc,
		logger:   logger,
	}
}

func (s *organizationService) CreateOrganization(ctx context.Context, req dto.CreateOrganizationRequest) (*dto.OrganizationResponse, error) {
	name := strings.TrimSpace(req.Name)
	contactEmail := strings.ToLower(strings.TrimSpace(req.ContactEmail))

	nameExists, err := s.orgRepo.ExistsByName(ctx, name)
	if err != nil {
		return nil, util.NewInternalError(err)
	}
	if nameExists {
		return nil, util.NewConflictError("ORGANIZATION_NAME_EXISTS", "An organization with this name already exists")
	}

	emailExists, err := s.orgRepo.ExistsByContactEmail(ctx, contactEmail)
	if err != nil {
		return nil, util.NewInternalError(err)
	}
	if emailExists {
		return nil, util.NewConflictError("ORGANIZATION_EMAIL_EXISTS", "An organization with this contact email already exists")
	}

	code, err := s.generateUniqueCode(ctx, name)
	if err != nil {
		return nil, err
	}

	created, err := s.orgRepo.Create(ctx, repository.CreateOrganizationParams{
		Name:         name,
		Code:         code,
		ContactEmail: contactEmail,
		ContactPhone: req.ContactPhone,
		Address:      req.Address,
	})
	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, util.NewConflictError("ORGANIZATION_CONFLICT", "Organization with duplicate name, code, or email already exists")
		}
		s.logger.Error("failed to create organization", slog.String("error", err.Error()))
		return nil, util.NewInternalError(err)
	}

	s.logger.Info("organization registered",
		slog.String("organization_id", created.ID.String()),
		slog.String("code", created.Code),
	)

	if tc, ok := util.TenantFromContext(ctx); ok && s.auditSvc != nil {
		s.auditSvc.Record(ctx, nil, tc.UserID, "ORGANIZATION_CREATED", "ORGANIZATION", &created.ID, "Registered organization "+created.Name)
	}

	resp := toOrganizationResponse(created)
	return &resp, nil
}

func (s *organizationService) ListOrganizations(ctx context.Context, filter dto.OrganizationFilter) ([]dto.OrganizationResponse, error) {
	if filter.Status != "" {
		upper := strings.ToUpper(strings.TrimSpace(filter.Status))
		if upper != string(organization.StatusACTIVE) && upper != string(organization.StatusINACTIVE) {
			return nil, util.NewBadRequestError("INVALID_STATUS_FILTER", "Status filter must be ACTIVE or INACTIVE")
		}
		filter.Status = upper
	}

	orgs, err := s.orgRepo.List(ctx, filter)
	if err != nil {
		s.logger.Error("failed to list organizations", slog.String("error", err.Error()))
		return nil, util.NewInternalError(err)
	}

	results := make([]dto.OrganizationResponse, 0, len(orgs))
	for _, o := range orgs {
		results = append(results, toOrganizationResponse(o))
	}
	return results, nil
}

func (s *organizationService) GetOrganizationByID(ctx context.Context, id uuid.UUID) (*dto.OrganizationResponse, error) {
	org, err := s.orgRepo.GetByID(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, util.NewNotFoundError("ORGANIZATION_NOT_FOUND", "Organization not found")
		}
		s.logger.Error("failed to get organization", slog.String("organization_id", id.String()), slog.String("error", err.Error()))
		return nil, util.NewInternalError(err)
	}

	resp := toOrganizationResponse(org)
	return &resp, nil
}

func (s *organizationService) UpdateOrganization(ctx context.Context, id uuid.UUID, req dto.UpdateOrganizationRequest) (*dto.OrganizationResponse, error) {
	if _, err := s.orgRepo.GetByID(ctx, id); err != nil {
		if ent.IsNotFound(err) {
			return nil, util.NewNotFoundError("ORGANIZATION_NOT_FOUND", "Organization not found")
		}
		return nil, util.NewInternalError(err)
	}

	name := strings.TrimSpace(req.Name)
	contactEmail := strings.ToLower(strings.TrimSpace(req.ContactEmail))

	nameExists, err := s.orgRepo.ExistsByNameExcludingID(ctx, name, id)
	if err != nil {
		return nil, util.NewInternalError(err)
	}
	if nameExists {
		return nil, util.NewConflictError("ORGANIZATION_NAME_EXISTS", "An organization with this name already exists")
	}

	emailExists, err := s.orgRepo.ExistsByContactEmailExcludingID(ctx, contactEmail, id)
	if err != nil {
		return nil, util.NewInternalError(err)
	}
	if emailExists {
		return nil, util.NewConflictError("ORGANIZATION_EMAIL_EXISTS", "An organization with this contact email already exists")
	}

	updated, err := s.orgRepo.Update(ctx, id, repository.UpdateOrganizationParams{
		Name:         name,
		ContactEmail: contactEmail,
		ContactPhone: req.ContactPhone,
		Address:      req.Address,
	})
	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, util.NewConflictError("ORGANIZATION_CONFLICT", "Organization with duplicate name or email already exists")
		}
		s.logger.Error("failed to update organization", slog.String("organization_id", id.String()), slog.String("error", err.Error()))
		return nil, util.NewInternalError(err)
	}

	s.logger.Info("organization updated", slog.String("organization_id", updated.ID.String()))
	if tc, ok := util.TenantFromContext(ctx); ok && s.auditSvc != nil {
		var auditOrgID *uuid.UUID
		if tc.Role != util.RoleSuperAdmin {
			auditOrgID = &updated.ID
		}
		s.auditSvc.Record(ctx, auditOrgID, tc.UserID, "ORGANIZATION_UPDATED", "ORGANIZATION", &updated.ID, "Updated organization "+updated.Name)
	}
	resp := toOrganizationResponse(updated)
	return &resp, nil
}

func (s *organizationService) UpdateOrganizationStatus(ctx context.Context, id uuid.UUID, statusStr string) (*dto.OrganizationResponse, error) {
	var targetStatus organization.Status
	switch strings.ToUpper(strings.TrimSpace(statusStr)) {
	case string(organization.StatusACTIVE):
		targetStatus = organization.StatusACTIVE
	case string(organization.StatusINACTIVE):
		targetStatus = organization.StatusINACTIVE
	default:
		return nil, util.NewBadRequestError("INVALID_STATUS", "Status must be ACTIVE or INACTIVE")
	}

	updated, err := s.orgRepo.UpdateStatus(ctx, id, targetStatus)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, util.NewNotFoundError("ORGANIZATION_NOT_FOUND", "Organization not found")
		}
		s.logger.Error("failed to update organization status", slog.String("organization_id", id.String()), slog.String("error", err.Error()))
		return nil, util.NewInternalError(err)
	}

	s.logger.Info("organization status updated",
		slog.String("organization_id", updated.ID.String()),
		slog.String("status", string(updated.Status)),
	)

	if tc, ok := util.TenantFromContext(ctx); ok && s.auditSvc != nil {
		s.auditSvc.Record(ctx, nil, tc.UserID, "ORGANIZATION_STATUS_UPDATED", "ORGANIZATION", &updated.ID, "Set organization "+updated.Name+" status to "+string(updated.Status))
	}

	resp := toOrganizationResponse(updated)
	return &resp, nil
}

func (s *organizationService) GetMyOrganization(ctx context.Context) (*dto.OrganizationResponse, error) {
	orgID, err := util.RequireTenantOrganizationID(ctx)
	if err != nil {
		return nil, err
	}
	return s.GetOrganizationByID(ctx, orgID)
}

func (s *organizationService) UpdateMyOrganization(ctx context.Context, req dto.UpdateOrganizationRequest) (*dto.OrganizationResponse, error) {
	orgID, err := util.RequireTenantOrganizationID(ctx)
	if err != nil {
		return nil, err
	}
	return s.UpdateOrganization(ctx, orgID, req)
}

func (s *organizationService) generateUniqueCode(ctx context.Context, name string) (string, error) {
	for i := 0; i < 5; i++ {
		candidate := util.GenerateOrgCode(name)
		exists, err := s.orgRepo.ExistsByCode(ctx, candidate)
		if err != nil {
			return "", util.NewInternalError(err)
		}
		if !exists {
			return candidate, nil
		}
	}
	return "", util.NewInternalError(nil)
}

func toOrganizationResponse(o *ent.Organization) dto.OrganizationResponse {
	return dto.OrganizationResponse{
		ID:           o.ID,
		Name:         o.Name,
		Code:         o.Code,
		ContactEmail: o.ContactEmail,
		ContactPhone: o.ContactPhone,
		Address:      o.Address,
		Status:       string(o.Status),
		CreatedAt:    o.CreatedAt,
		UpdatedAt:    o.UpdatedAt,
	}
}
