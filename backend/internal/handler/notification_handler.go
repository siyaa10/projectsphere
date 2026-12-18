package handler

import (
	"net/http"
	"strings"

	"github.com/aurex/projectsphere/backend/internal/service"
	"github.com/aurex/projectsphere/backend/internal/util"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// NotificationHandler handles in-app notification endpoints.
type NotificationHandler struct {
	notifService service.NotificationService
}

// NewNotificationHandler creates a NotificationHandler.
func NewNotificationHandler(notifService service.NotificationService) *NotificationHandler {
	return &NotificationHandler{notifService: notifService}
}

// List returns paginated notifications for the authenticated user.
// GET /api/notifications?unread_only=true&page=1&page_size=10
func (h *NotificationHandler) List(c *gin.Context) {
	var unreadOnly *bool
	if raw := strings.TrimSpace(c.Query("unread_only")); raw != "" {
		val := strings.EqualFold(raw, "true")
		unreadOnly = &val
	}

	pg := util.ParsePagination(c, map[string]string{"created_at": "created_at"}, "created_at")
	res, err := h.notifService.ListMine(c.Request.Context(), unreadOnly, pg)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "Notifications retrieved", res)
}

// UnreadCount returns the unread notification count for the authenticated user.
// GET /api/notifications/unread-count
func (h *NotificationHandler) UnreadCount(c *gin.Context) {
	res, err := h.notifService.GetUnreadCount(c.Request.Context())
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "Unread notification count retrieved", res)
}

// MarkRead marks a single notification as read.
// PATCH /api/notifications/:id/read
func (h *NotificationHandler) MarkRead(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		util.RespondError(c, util.NewBadRequestError("INVALID_ID", "Invalid notification ID"))
		return
	}

	res, err := h.notifService.MarkAsRead(c.Request.Context(), id)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "Notification marked as read", res)
}

// MarkAllRead marks all notifications for the authenticated user as read.
// PATCH /api/notifications/read-all
func (h *NotificationHandler) MarkAllRead(c *gin.Context) {
	if err := h.notifService.MarkAllAsRead(c.Request.Context()); err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "All notifications marked as read", nil)
}
