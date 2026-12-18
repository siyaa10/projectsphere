package handler

import (
	"net/http"

	"github.com/aurex/projectsphere/backend/internal/service"
	"github.com/aurex/projectsphere/backend/internal/util"
	"github.com/gin-gonic/gin"
)

// DashboardHandler handles role-specific dashboard endpoints.
type DashboardHandler struct {
	dashboardService service.DashboardService
}

// NewDashboardHandler creates a DashboardHandler.
func NewDashboardHandler(dashboardService service.DashboardService) *DashboardHandler {
	return &DashboardHandler{dashboardService: dashboardService}
}

// Get returns real database-calculated dashboard statistics for the authenticated user's role.
// GET /api/dashboard
func (h *DashboardHandler) Get(c *gin.Context) {
	res, err := h.dashboardService.GetDashboard(c.Request.Context())
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "Dashboard data retrieved", res)
}
