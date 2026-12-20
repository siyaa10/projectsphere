package service

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/ent/organization"
	"github.com/aurex/projectsphere/backend/ent/user"
	"github.com/aurex/projectsphere/backend/ent/userinvitation"
	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/aurex/projectsphere/backend/internal/repository"
	"github.com/aurex/projectsphere/backend/internal/util"
)

// InvitationService handles validation and one-time acceptance of admin onboarding invitations.
type InvitationService interface {
	ValidateInvitation(ctx context.Context, rawToken string) (*dto.ValidateInvitationResponse, error)
	AcceptInvitation(ctx context.Context, req dto.AcceptInvitationRequest) (*dto.AcceptInvitationResponse, error)
}

type invitationService struct {
	client   *ent.Client
	invRepo  repository.InvitationRepository
	auditSvc AuditService
	logger   *slog.Logger
}

// NewInvitationService creates an InvitationService.
func NewInvitationService(
	client *ent.Client,
	invRepo repository.InvitationRepository,
	auditSvc AuditService,
	logger *slog.Logger,
) InvitationService {
	return &invitationService{
		client:   client,
		invRepo:  invRepo,
		auditSvc: auditSvc,
		logger:   logger,
	}
}

func (s *invitationService) ValidateInvitation(ctx context.Context, rawToken string) (*dto.ValidateInvitationResponse, error) {
	trimmed := strings.TrimSpace(rawToken)
	if trimmed == "" {
		return nil, util.NewBadRequestError("INVALID_INVITATION", "Invitation token is required")
	}

	inv, err := s.invRepo.GetByTokenHash(ctx, util.HashToken(trimmed))
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, util.NewNotFoundError("INVALID_INVITATION", "Invitation link is invalid")
		}
		return nil, util.NewInternalError(err)
	}

	if err := validateInvitationState(inv); err != nil {
		return nil, err
	}

	return &dto.ValidateInvitationResponse{
		OrganizationName: inv.Edges.Organization.Name,
		OrganizationCode: inv.Edges.Organization.Code,
		AdminFullName:    inv.Edges.User.FullName,
		AdminEmail:       inv.Edges.User.Email,
		ExpiresAt:        inv.ExpiresAt,
	}, nil
}

func (s *invitationService) AcceptInvitation(ctx context.Context, req dto.AcceptInvitationRequest) (*dto.AcceptInvitationResponse, error) {
	if err := util.ValidatePasswordStrength(req.Password); err != nil {
		return nil, util.NewBadRequestError("WEAK_PASSWORD", err.Error())
	}

	passwordHash, err := util.HashPassword(req.Password)
	if err != nil {
		return nil, util.NewBadRequestError("INVALID_PASSWORD", err.Error())
	}

	tokenHash := util.HashToken(strings.TrimSpace(req.Token))

	tx, err := s.client.Tx(ctx)
	if err != nil {
		return nil, util.NewInternalError(err)
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
	}()

	inv, err := tx.UserInvitation.Query().
		Where(userinvitation.TokenHashEQ(tokenHash)).
		WithOrganization().
		WithUser().
		Only(ctx)
	if err != nil {
		_ = tx.Rollback()
		if ent.IsNotFound(err) {
			return nil, util.NewNotFoundError("INVALID_INVITATION", "Invitation link is invalid")
		}
		return nil, util.NewInternalError(err)
	}

	if err := validateInvitationState(inv); err != nil {
		_ = tx.Rollback()
		return nil, err
	}

	now := time.Now().UTC()
	// Atomic one-time consumption check protects against concurrent reuse.
	affected, err := tx.UserInvitation.Update().
		Where(
			userinvitation.IDEQ(inv.ID),
			userinvitation.ConsumedAtIsNil(),
		).
		SetConsumedAt(now).
		Save(ctx)
	if err != nil {
		_ = tx.Rollback()
		return nil, util.NewInternalError(err)
	}
	if affected == 0 {
		_ = tx.Rollback()
		return nil, util.NewConflictError("INVITATION_ALREADY_USED", "This invitation has already been used")
	}

	updatedUser, err := tx.User.UpdateOneID(inv.UserID).
		SetPasswordHash(passwordHash).
		SetStatus(user.StatusACTIVE).
		Save(ctx)
	if err != nil {
		_ = tx.Rollback()
		return nil, util.NewInternalError(err)
	}

	if err := tx.Commit(); err != nil {
		return nil, util.NewInternalError(err)
	}

	if s.auditSvc != nil {
		s.auditSvc.Record(
			ctx,
			&inv.OrganizationID,
			updatedUser.ID,
			"ADMIN_INVITATION_ACCEPTED",
			"USER",
			&updatedUser.ID,
			fmt.Sprintf("Organization Admin %s accepted invitation and activated account", updatedUser.Email),
		)
	}

	s.logger.Info("organization admin invitation accepted",
		slog.String("user_id", updatedUser.ID.String()),
		slog.String("organization_id", inv.OrganizationID.String()),
	)

	return &dto.AcceptInvitationResponse{
		UserID:         updatedUser.ID,
		OrganizationID: inv.OrganizationID,
		Email:          updatedUser.Email,
		Status:         string(updatedUser.Status),
	}, nil
}

func validateInvitationState(inv *ent.UserInvitation) error {
	if inv.ConsumedAt != nil {
		return util.NewConflictError("INVITATION_ALREADY_USED", "This invitation has already been used")
	}
	if time.Now().UTC().After(inv.ExpiresAt) {
		return &util.AppError{
			Code:       "INVITATION_EXPIRED",
			Message:    "This invitation link has expired. Please contact your platform administrator.",
			StatusCode: http.StatusGone,
		}
	}
	if inv.Edges.Organization == nil || inv.Edges.Organization.Status != organization.StatusACTIVE {
		return util.NewForbiddenError("ORGANIZATION_INACTIVE", "This organization is currently deactivated")
	}
	if inv.Edges.User == nil {
		return util.NewNotFoundError("USER_NOT_FOUND", "Invited user account not found")
	}
	return nil
}
