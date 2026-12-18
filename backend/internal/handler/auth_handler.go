package handler

import (
	"log/slog"
	"net/http"

	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/aurex/projectsphere/backend/internal/middleware"
	"github.com/aurex/projectsphere/backend/internal/service"
	"github.com/aurex/projectsphere/backend/internal/util"
	"github.com/gin-gonic/gin"
)

// AuthHandler handles authentication HTTP endpoints.
type AuthHandler struct {
	authService service.AuthService
	logger      *slog.Logger
}

// NewAuthHandler creates a new AuthHandler.
func NewAuthHandler(authService service.AuthService, logger *slog.Logger) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		logger:      logger,
	}
}

// Login authenticates a user with email and password and issues a JWT.
// POST /api/auth/login
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.RespondValidationError(c, "Invalid login request payload", map[string]string{"body": err.Error()})
		return
	}

	resp, err := h.authService.Login(c.Request.Context(), req)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "Login successful", resp)
}

// Logout acknowledges user logout. Clients must discard their JWT token.
// POST /api/auth/logout
func (h *AuthHandler) Logout(c *gin.Context) {
	if tc, ok := middleware.GetTenantContext(c); ok {
		h.logger.Info("user logged out",
			slog.String("user_id", tc.UserID.String()),
			slog.String("role", tc.Role),
		)
	}
	util.RespondSuccess(c, http.StatusOK, "Logged out successfully", nil)
}

// Me returns the currently authenticated user's profile from server-side records.
// GET /api/auth/me
func (h *AuthHandler) Me(c *gin.Context) {
	tc, ok := middleware.GetTenantContext(c)
	if !ok {
		util.RespondError(c, util.NewUnauthorizedError("UNAUTHORIZED", "Authentication required"))
		return
	}

	profile, err := h.authService.GetCurrentUser(c.Request.Context(), tc.UserID)
	if err != nil {
		util.RespondError(c, err)
		return
	}

	util.RespondSuccess(c, http.StatusOK, "Current user retrieved", profile)
}
