package handler

import (
	"net/http"

	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/aurex/projectsphere/backend/internal/service"
	"github.com/aurex/projectsphere/backend/internal/util"
	"github.com/gin-gonic/gin"
)

// AuditHandler handles read-only audit/activity history endpoints.
type AuditHandler struct {
	auditService service.AuditService
}

// NewAuditHandler creates an AuditHandler.
func NewAuditHandler(auditService service.AuditService) *AuditHandler {
	return &AuditHandler{auditService: auditService}
}

// List returns paginated audit logs authorized for the caller's role and scope.
// GET /api/audit-logs?search=&action=&entity_type=&page=1&page_size=20
func (h *AuditHandler) List(c *gin.Context) {
	filter := dto.AuditLogFilter{
		Search:     c.Query("search"),
		Action:     c.Query("action"),
		EntityType: c.Query("entity_type"),
	}

	pg := util.ParsePagination(c, map[string]string{"created_at": "created_at"}, "created_at")
	res, err := h.auditService.ListLogs(c.Request.Context(), filter, pg)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "Audit logs retrieved", res)
}
