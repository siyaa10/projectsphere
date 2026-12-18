package handler

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"github.com/aurex/projectsphere/backend/internal/util"
	"github.com/gin-gonic/gin"
)

// HealthHandler handles health-check endpoints.
type HealthHandler struct {
	db      *sql.DB
	appName string
}

// NewHealthHandler creates a new HealthHandler.
func NewHealthHandler(db *sql.DB, appName string) *HealthHandler {
	return &HealthHandler{db: db, appName: appName}
}

// Check godoc
// GET /api/health
func (h *HealthHandler) Check(c *gin.Context) {
	dbStatus := "up"
	httpStatus := http.StatusOK

	if h.db != nil {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := h.db.PingContext(ctx); err != nil {
			dbStatus = "down"
			httpStatus = http.StatusServiceUnavailable
		}
	}

	util.RespondSuccess(c, httpStatus, "service health status", gin.H{
		"service":   h.appName,
		"status":    map[bool]string{true: "ok", false: "degraded"}[httpStatus == http.StatusOK],
		"database":  dbStatus,
		"timestamp": time.Now().UTC(),
	})
}
