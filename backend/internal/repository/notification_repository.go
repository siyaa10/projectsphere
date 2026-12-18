package repository

import (
	"context"
	"time"

	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/ent/notification"
	"github.com/aurex/projectsphere/backend/internal/util"
	"github.com/google/uuid"
)

// CreateNotificationParams holds fields to create a notification.
type CreateNotificationParams struct {
	OrganizationID *uuid.UUID
	UserID         uuid.UUID
	Type           string
	Title          string
	Message        string
	EntityType     string
	EntityID       *uuid.UUID
}

// NotificationRepository defines data access for user notifications.
type NotificationRepository interface {
	Create(ctx context.Context, params CreateNotificationParams) (*ent.Notification, error)
	ListForUser(ctx context.Context, userID uuid.UUID, unreadOnly *bool, pg util.PaginationParams) ([]*ent.Notification, int, error)
	UnreadCount(ctx context.Context, userID uuid.UUID) (int, error)
	MarkAsRead(ctx context.Context, id, userID uuid.UUID) (*ent.Notification, error)
	MarkAllAsRead(ctx context.Context, userID uuid.UUID) error
}

type entNotificationRepository struct {
	client *ent.Client
}

// NewNotificationRepository creates a NotificationRepository.
func NewNotificationRepository(client *ent.Client) NotificationRepository {
	return &entNotificationRepository{client: client}
}

func (r *entNotificationRepository) Create(ctx context.Context, params CreateNotificationParams) (*ent.Notification, error) {
	builder := r.client.Notification.Create().
		SetUserID(params.UserID).
		SetType(params.Type).
		SetTitle(params.Title).
		SetMessage(params.Message)

	if params.OrganizationID != nil {
		builder.SetOrganizationID(*params.OrganizationID)
	}
	if params.EntityType != "" {
		builder.SetEntityType(params.EntityType)
	}
	if params.EntityID != nil {
		builder.SetEntityID(*params.EntityID)
	}

	return builder.Save(ctx)
}

func (r *entNotificationRepository) ListForUser(ctx context.Context, userID uuid.UUID, unreadOnly *bool, pg util.PaginationParams) ([]*ent.Notification, int, error) {
	query := r.client.Notification.Query().
		Where(notification.UserIDEQ(userID))

	if unreadOnly != nil {
		query = query.Where(notification.IsReadEQ(!*unreadOnly))
	}

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	if pg.SortDir == "asc" {
		query = query.Order(ent.Asc(notification.FieldCreatedAt))
	} else {
		query = query.Order(ent.Desc(notification.FieldCreatedAt))
	}

	items, err := query.Offset(pg.Offset()).Limit(pg.PageSize).All(ctx)
	return items, total, err
}

func (r *entNotificationRepository) UnreadCount(ctx context.Context, userID uuid.UUID) (int, error) {
	return r.client.Notification.Query().
		Where(
			notification.UserIDEQ(userID),
			notification.IsReadEQ(false),
		).
		Count(ctx)
}

func (r *entNotificationRepository) MarkAsRead(ctx context.Context, id, userID uuid.UUID) (*ent.Notification, error) {
	existing, err := r.client.Notification.Query().
		Where(
			notification.IDEQ(id),
			notification.UserIDEQ(userID),
		).
		Only(ctx)
	if err != nil {
		return nil, err
	}

	if existing.IsRead {
		return existing, nil
	}

	now := time.Now().UTC()
	return r.client.Notification.UpdateOneID(existing.ID).
		SetIsRead(true).
		SetReadAt(now).
		Save(ctx)
}

func (r *entNotificationRepository) MarkAllAsRead(ctx context.Context, userID uuid.UUID) error {
	now := time.Now().UTC()
	_, err := r.client.Notification.Update().
		Where(
			notification.UserIDEQ(userID),
			notification.IsReadEQ(false),
		).
		SetIsRead(true).
		SetReadAt(now).
		Save(ctx)
	return err
}
