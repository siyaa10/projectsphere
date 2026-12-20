package repository

import (
	"context"
	"time"

	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/ent/userinvitation"
	"github.com/google/uuid"
)

// InvitationRepository defines data access for user onboarding invitations.
type InvitationRepository interface {
	GetByTokenHash(ctx context.Context, tokenHash string) (*ent.UserInvitation, error)
	HasPendingForUser(ctx context.Context, userID uuid.UUID) (bool, error)
}

type entInvitationRepository struct {
	client *ent.Client
}

// NewInvitationRepository creates an InvitationRepository.
func NewInvitationRepository(client *ent.Client) InvitationRepository {
	return &entInvitationRepository{client: client}
}

func (r *entInvitationRepository) GetByTokenHash(ctx context.Context, tokenHash string) (*ent.UserInvitation, error) {
	return r.client.UserInvitation.Query().
		Where(userinvitation.TokenHashEQ(tokenHash)).
		WithOrganization().
		WithUser().
		Only(ctx)
}

func (r *entInvitationRepository) HasPendingForUser(ctx context.Context, userID uuid.UUID) (bool, error) {
	return r.client.UserInvitation.Query().
		Where(
			userinvitation.UserIDEQ(userID),
			userinvitation.ConsumedAtIsNil(),
			userinvitation.ExpiresAtGT(time.Now().UTC()),
		).
		Exist(ctx)
}
