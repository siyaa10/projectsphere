package routes

import (
	"log/slog"

	"github.com/aurex/projectsphere/backend/internal/handler"
	"github.com/aurex/projectsphere/backend/internal/middleware"
	"github.com/aurex/projectsphere/backend/internal/repository"
	"github.com/aurex/projectsphere/backend/internal/util"
	"github.com/gin-gonic/gin"
)

// RouterDeps groups dependencies required to configure HTTP routes.
type RouterDeps struct {
	Logger              *slog.Logger
	JWTManager          *util.JWTManager
	UserRepo            repository.UserRepository
	HealthHandler       *handler.HealthHandler
	AuthHandler         *handler.AuthHandler
	InvitationHandler   *handler.InvitationHandler
	OrganizationHandler *handler.OrganizationHandler
	UserHandler         *handler.UserHandler
	ProjectHandler      *handler.ProjectHandler
	TaskHandler         *handler.TaskHandler
	NotificationHandler *handler.NotificationHandler
	AuditHandler        *handler.AuditHandler
	DashboardHandler    *handler.DashboardHandler
	CORSAllowedOrigins  []string
	AppEnv              string
}

// SetupRouter configures the Gin engine, global middleware, and API routes.
func SetupRouter(deps RouterDeps) *gin.Engine {
	if deps.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	} else if deps.AppEnv == "test" {
		gin.SetMode(gin.TestMode)
	}

	router := gin.New()
	router.Use(middleware.Recovery(deps.Logger))
	router.Use(middleware.StructuredLogger(deps.Logger))
	router.Use(middleware.CORS(deps.CORSAllowedOrigins))

	authMW := middleware.AuthMiddleware(deps.JWTManager, deps.UserRepo)
	superAdminOnly := middleware.RequireRoles(util.RoleSuperAdmin)
	orgAdminOnly := middleware.RequireRoles(util.RoleOrganizationAdmin)
	orgAdminOrPM := middleware.RequireRoles(util.RoleOrganizationAdmin, util.RoleProjectManager)
	adminOrPMOrSuper := middleware.RequireRoles(util.RoleSuperAdmin, util.RoleOrganizationAdmin)
	tenantOnly := middleware.RequireTenantContext()

	api := router.Group("/api")
	{
		api.GET("/health", deps.HealthHandler.Check)

		auth := api.Group("/auth")
		{
			auth.POST("/login", deps.AuthHandler.Login)
			auth.POST("/logout", authMW, deps.AuthHandler.Logout)
			auth.GET("/me", authMW, deps.AuthHandler.Me)
		}

		invitations := api.Group("/invitations")
		{
			invitations.GET("/validate", deps.InvitationHandler.Validate)
			invitations.POST("/accept", deps.InvitationHandler.Accept)
		}

		// Role-specific dashboard
		api.GET("/dashboard", authMW, deps.DashboardHandler.Get)

		orgs := api.Group("/organizations")
		orgs.Use(authMW)
		{
			orgs.GET("/me", tenantOnly, orgAdminOnly, deps.OrganizationHandler.GetMine)
			orgs.PUT("/me", tenantOnly, orgAdminOnly, deps.OrganizationHandler.UpdateMine)

			orgs.POST("", superAdminOnly, deps.OrganizationHandler.Create)
			orgs.GET("", superAdminOnly, deps.OrganizationHandler.List)
			orgs.GET("/:id", superAdminOnly, deps.OrganizationHandler.GetByID)
			orgs.PUT("/:id", superAdminOnly, deps.OrganizationHandler.Update)
			orgs.PATCH("/:id/status", superAdminOnly, deps.OrganizationHandler.UpdateStatus)
		}

		users := api.Group("/users")
		users.Use(authMW, tenantOnly, orgAdminOnly)
		{
			users.GET("", deps.UserHandler.List)
			users.GET("/:id", deps.UserHandler.GetByID)
			users.POST("", deps.UserHandler.Create)
			users.PUT("/:id", deps.UserHandler.Update)
			users.PATCH("/:id/status", deps.UserHandler.UpdateStatus)
		}

		projects := api.Group("/projects")
		projects.Use(authMW, tenantOnly)
		{
			projects.GET("/candidates", orgAdminOrPM, deps.UserHandler.List)
			projects.POST("", orgAdminOrPM, deps.ProjectHandler.Create)
			projects.GET("", deps.ProjectHandler.List)
			projects.GET("/:id", deps.ProjectHandler.GetByID)
			projects.PUT("/:id", orgAdminOrPM, deps.ProjectHandler.Update)
			projects.DELETE("/:id", orgAdminOrPM, deps.ProjectHandler.Delete)

			projects.GET("/:id/members", deps.ProjectHandler.ListMembers)
			projects.POST("/:id/members", orgAdminOrPM, deps.ProjectHandler.AddMember)
			projects.DELETE("/:id/members/:userId", orgAdminOrPM, deps.ProjectHandler.RemoveMember)
		}

		tasks := api.Group("/tasks")
		tasks.Use(authMW, tenantOnly)
		{
			tasks.POST("", orgAdminOrPM, deps.TaskHandler.Create)
			tasks.GET("", deps.TaskHandler.List)
			tasks.GET("/my", deps.TaskHandler.MyTasks)
			tasks.GET("/:id", deps.TaskHandler.GetByID)
			tasks.PUT("/:id", orgAdminOrPM, deps.TaskHandler.Update)
			tasks.PATCH("/:id/status", deps.TaskHandler.UpdateStatus)
			tasks.DELETE("/:id", orgAdminOrPM, deps.TaskHandler.Delete)

			tasks.GET("/:id/comments", deps.TaskHandler.ListComments)
			tasks.POST("/:id/comments", deps.TaskHandler.AddComment)
			tasks.DELETE("/:id/comments/:commentId", deps.TaskHandler.DeleteComment)

			tasks.GET("/:id/attachments", deps.TaskHandler.ListAttachments)
			tasks.POST("/:id/attachments", deps.TaskHandler.UploadAttachment)
		}

		api.GET("/attachments/:attachmentId/download", authMW, tenantOnly, deps.TaskHandler.DownloadAttachment)

		notifications := api.Group("/notifications")
		notifications.Use(authMW)
		{
			notifications.GET("", deps.NotificationHandler.List)
			notifications.GET("/unread-count", deps.NotificationHandler.UnreadCount)
			notifications.PATCH("/:id/read", deps.NotificationHandler.MarkRead)
			notifications.PATCH("/read-all", deps.NotificationHandler.MarkAllRead)
		}

		api.GET("/audit-logs", authMW, adminOrPMOrSuper, deps.AuditHandler.List)
	}

	return router
}
