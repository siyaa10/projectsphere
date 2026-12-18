package middleware

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/aurex/projectsphere/backend/internal/util"
	"github.com/gin-gonic/gin"
)

// StructuredLogger logs HTTP requests using structured JSON logging.
func StructuredLogger(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		method := c.Request.Method

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()

		attrs := []any{
			slog.String("method", method),
			slog.String("path", path),
			slog.Int("status", status),
			slog.Duration("latency", latency),
			slog.String("client_ip", c.ClientIP()),
		}

		if tc, ok := GetTenantContext(c); ok {
			attrs = append(attrs, slog.String("user_id", tc.UserID.String()), slog.String("role", tc.Role))
			if tc.OrganizationID != nil {
				attrs = append(attrs, slog.String("organization_id", tc.OrganizationID.String()))
			}
		}

		if status >= http.StatusInternalServerError {
			logger.Error("http request completed", attrs...)
		} else {
			logger.Info("http request completed", attrs...)
		}
	}
}

// Recovery recovers from panics and returns a centralized 500 JSON error without leaking internals.
func Recovery(logger *slog.Logger) gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		logger.Error("panic recovered",
			slog.Any("panic", recovered),
			slog.String("path", c.Request.URL.Path),
			slog.String("method", c.Request.Method),
		)
		util.RespondError(c, util.NewInternalError(nil))
		c.Abort()
	})
}
