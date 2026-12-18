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

// NotificationService manages in-app notifications scoped strictly to their recipient.
type NotificationService interface {
	Notify(ctx context.Context, params repository.CreateNotificationParams)
	ListMine(ctx context.Context, unreadOnly *bool, pg util.PaginationParams) (util.PaginatedResponse[dto.NotificationResponse], error)
	GetUnreadCount(ctx context.Context) (*dto.UnreadCountResponse, error)
	MarkAsRead(ctx context.Context, id uuid.UUID) (*dto.NotificationResponse, error)
	MarkAllAsRead(ctx context.Context) error
}

type notificationService struct {
	notifRepo repository.NotificationRepository
	logger    *slog.Logger
}

// NewNotificationService creates a NotificationService.
func NewNotificationService(notifRepo repository.NotificationRepository, logger *slog.Logger) NotificationService {
	return &notificationService{
		notifRepo: notifRepo,
		logger:    logger,
	}
}

func (s *notificationService) Notify(ctx context.Context, params repository.CreateNotificationParams) {
	if params.UserID == uuid.Nil {
		return
	}
	if _, err := s.notifRepo.Create(ctx, params); err != nil {
		s.logger.Error("failed to create notification",
			slog.String("user_id", params.UserID.String()),
			slog.String("type", params.Type),
			slog.String("error", err.Error()),
		)
	}
}

func (s *notificationService) ListMine(ctx context.Context, unreadOnly *bool, pg util.PaginationParams) (util.PaginatedResponse[dto.NotificationResponse], error) {
	tc, ok := util.TenantFromContext(ctx)
	if !ok {
		return util.PaginatedResponse[dto.NotificationResponse]{}, util.NewUnauthorizedError("UNAUTHORIZED", "Authentication required")
	}

	items, total, err := s.notifRepo.ListForUser(ctx, tc.UserID, unreadOnly, pg)
	if err != nil {
		return util.PaginatedResponse[dto.NotificationResponse]{}, util.NewInternalError(err)
	}

	results := make([]dto.NotificationResponse, 0, len(items))
	for _, n := range items {
		results = append(results, toNotificationResponse(n))
	}

	return util.NewPaginatedResponse(results, total, pg.Page, pg.PageSize), nil
}

func (s *notificationService) GetUnreadCount(ctx context.Context) (*dto.UnreadCountResponse, error) {
	tc, ok := util.TenantFromContext(ctx)
	if !ok {
		return nil, util.NewUnauthorizedError("UNAUTHORIZED", "Authentication required")
	}

	count, err := s.notifRepo.UnreadCount(ctx, tc.UserID)
	if err != nil {
		return nil, util.NewInternalError(err)
	}
	return &dto.UnreadCountResponse{UnreadCount: count}, nil
}

func (s *notificationService) MarkAsRead(ctx context.Context, id uuid.UUID) (*dto.NotificationResponse, error) {
	tc, ok := util.TenantFromContext(ctx)
	if !ok {
		return nil, util.NewUnauthorizedError("UNAUTHORIZED", "Authentication required")
	}

	updated, err := s.notifRepo.MarkAsRead(ctx, id, tc.UserID)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, util.NewNotFoundError("NOTIFICATION_NOT_FOUND", "Notification not found")
		}
		return nil, util.NewInternalError(err)
	}

	resp := toNotificationResponse(updated)
	return &resp, nil
}

func (s *notificationService) MarkAllAsRead(ctx context.Context) error {
	tc, ok := util.TenantFromContext(ctx)
	if !ok {
		return util.NewUnauthorizedError("UNAUTHORIZED", "Authentication required")
	}

	if err := s.notifRepo.MarkAllAsRead(ctx, tc.UserID); err != nil {
		return util.NewInternalError(err)
	}
	return nil
}

func toNotificationResponse(n *ent.Notification) dto.NotificationResponse {
	return dto.NotificationResponse{
		ID:         n.ID,
		UserID:     n.UserID,
		Type:       n.Type,
		Title:      n.Title,
		Message:    n.Message,
		EntityType: n.EntityType,
		EntityID:   n.EntityID,
		IsRead:     n.IsRead,
		ReadAt:     n.ReadAt,
		CreatedAt:  n.CreatedAt,
	}
}
