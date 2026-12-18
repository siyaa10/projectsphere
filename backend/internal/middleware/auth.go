package middleware

import (
	"net/http"
	"strings"

	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/ent/organization"
	"github.com/aurex/projectsphere/backend/ent/user"
	"github.com/aurex/projectsphere/backend/internal/repository"
	"github.com/aurex/projectsphere/backend/internal/util"
	"github.com/gin-gonic/gin"
)

const contextKeyTenant = "tenant_context"

// AuthMiddleware validates the Bearer JWT token, verifies the user and
// organization status against server-side records, and injects TenantContext.
func AuthMiddleware(jwtManager *util.JWTManager, userRepo repository.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			util.RespondError(c, util.NewUnauthorizedError("MISSING_TOKEN", "Authorization header is required"))
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			util.RespondError(c, util.NewUnauthorizedError("INVALID_AUTH_HEADER", "Authorization header must be in the format: Bearer <token>"))
			c.Abort()
			return
		}

		claims, err := jwtManager.ValidateToken(strings.TrimSpace(parts[1]))
		if err != nil {
			util.RespondError(c, util.NewUnauthorizedError("INVALID_TOKEN", "Invalid or expired authentication token"))
			c.Abort()
			return
		}

		// Always resolve identity, role, and organization from trusted server-side records.
		u, err := userRepo.GetByID(c.Request.Context(), claims.UserID)
		if err != nil {
			if ent.IsNotFound(err) {
				util.RespondError(c, util.NewUnauthorizedError("USER_NOT_FOUND", "Authenticated user not found"))
				c.Abort()
				return
			}
			util.RespondError(c, util.NewInternalError(err))
			c.Abort()
			return
		}

		if u.Status != user.StatusACTIVE {
			util.RespondError(c, util.NewForbiddenError("USER_INACTIVE", "Your user account is deactivated"))
			c.Abort()
			return
		}

		if string(u.Role) != util.RoleSuperAdmin {
			if u.OrganizationID == nil || u.Edges.Organization == nil {
				util.RespondError(c, util.NewForbiddenError("ORGANIZATION_REQUIRED", "User is not associated with an organization"))
				c.Abort()
				return
			}
			if u.Edges.Organization.Status != organization.StatusACTIVE {
				util.RespondError(c, util.NewForbiddenError("ORGANIZATION_INACTIVE", "Your organization is currently deactivated"))
				c.Abort()
				return
			}
		}

		tc := util.TenantContext{
			UserID:         u.ID,
			OrganizationID: u.OrganizationID,
			Role:           string(u.Role),
			Email:          u.Email,
		}

		c.Set(contextKeyTenant, tc)
		c.Request = c.Request.WithContext(util.WithTenantContext(c.Request.Context(), tc))
		c.Next()
	}
}

// RequireRoles enforces that the authenticated user holds one of the allowed roles.
func RequireRoles(allowedRoles ...string) gin.HandlerFunc {
	allowed := make(map[string]bool, len(allowedRoles))
	for _, r := range allowedRoles {
		allowed[r] = true
	}

	return func(c *gin.Context) {
		tc, ok := GetTenantContext(c)
		if !ok {
			util.RespondError(c, util.NewUnauthorizedError("UNAUTHORIZED", "Authentication required"))
			c.Abort()
			return
		}

		if !allowed[tc.Role] {
			util.RespondError(c, util.NewForbiddenError("FORBIDDEN", "You do not have permission to perform this action"))
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireTenantContext enforces that the request has a valid tenant organization
// context. Super Admins are explicitly blocked from unrestricted access to
// tenant-scoped business routes.
func RequireTenantContext() gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, err := util.RequireTenantOrganizationID(c.Request.Context()); err != nil {
			util.RespondError(c, err)
			c.Abort()
			return
		}
		c.Next()
	}
}

// GetTenantContext retrieves the TenantContext from a Gin context.
func GetTenantContext(c *gin.Context) (util.TenantContext, bool) {
	val, exists := c.Get(contextKeyTenant)
	if !exists {
		return util.TenantContext{}, false
	}
	tc, ok := val.(util.TenantContext)
	return tc, ok
}

// CORS configures Cross-Origin Resource Sharing headers.
func CORS(allowedOrigins []string) gin.HandlerFunc {
	originSet := make(map[string]bool, len(allowedOrigins))
	for _, o := range allowedOrigins {
		originSet[o] = true
	}

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" && (originSet["*"] || originSet[origin]) {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type, Accept")
			c.Header("Access-Control-Allow-Credentials", "true")
		}

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
