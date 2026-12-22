package testutil

import (
	"context"
	"database/sql"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/aurex/projectsphere/backend/ent"
	"github.com/aurex/projectsphere/backend/internal/handler"
	"github.com/aurex/projectsphere/backend/internal/middleware"
	"github.com/aurex/projectsphere/backend/internal/repository"
	"github.com/aurex/projectsphere/backend/internal/routes"
	"github.com/aurex/projectsphere/backend/internal/service"
	"github.com/aurex/projectsphere/backend/internal/util"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
	_ "modernc.org/sqlite"
)

// TestEnv holds isolated test dependencies.
type TestEnv struct {
	Client         *ent.Client
	DB             *sql.DB
	Router         *gin.Engine
	JWTManager     *util.JWTManager
	Storage        *util.LocalFileStorage
	OrgRepo        repository.OrganizationRepository
	UserRepo       repository.UserRepository
	InvRepo        repository.InvitationRepository
	ProjectRepo    repository.ProjectRepository
	TaskRepo       repository.TaskRepository
	NotifRepo      repository.NotificationRepository
	AuditRepo      repository.AuditRepository
	AuthService    service.AuthService
	InvService     service.InvitationService
	OrgService     service.OrganizationService
	UserService    service.UserService
	ProjectService service.ProjectService
	TaskService    service.TaskService
	NotifService   service.NotificationService
	AuditService   service.AuditService
	DashboardSvc   service.DashboardService
	Logger         *slog.Logger
}

// NewTestEnv creates an isolated database, temp upload directory, and wired Gin router for testing.
func NewTestEnv(t *testing.T) *TestEnv {
	t.Helper()

	var (
		db  *sql.DB
		drv *entsql.Driver
		err error
	)

	if pgURL := os.Getenv("TEST_DATABASE_URL"); pgURL != "" {
		db, err = sql.Open("postgres", pgURL)
		if err != nil {
			t.Fatalf("failed to open test postgres: %v", err)
		}
		drv = entsql.OpenDB(dialect.Postgres, db)
	} else {
		db, err = sql.Open("sqlite", "file:ent?mode=memory&cache=shared&_pragma=foreign_keys(1)")
		if err != nil {
			t.Fatalf("failed to open test sqlite: %v", err)
		}
		db.SetMaxOpenConns(1)
		drv = entsql.OpenDB(dialect.SQLite, db)
	}

	client := ent.NewClient(ent.Driver(drv))
	if err := client.Schema.Create(context.Background()); err != nil {
		_ = client.Close()
		_ = db.Close()
		t.Fatalf("failed to create test schema: %v", err)
	}

	uploadDir := t.TempDir()
	storage, err := util.NewLocalFileStorage(uploadDir, util.DefaultMaxUploadBytes)
	if err != nil {
		t.Fatalf("failed to init test storage: %v", err)
	}

	t.Cleanup(func() {
		_ = client.Close()
		_ = db.Close()
	})

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	jwtManager := util.NewJWTManager("test-jwt-secret-key-at-least-32-chars", 60*time.Minute, "projectsphere-test")

	orgRepo := repository.NewOrganizationRepository(client)
	userRepo := repository.NewUserRepository(client)
	invRepo := repository.NewInvitationRepository(client)
	projectRepo := repository.NewProjectRepository(client)
	taskRepo := repository.NewTaskRepository(client)
	notifRepo := repository.NewNotificationRepository(client)
	auditRepo := repository.NewAuditRepository(client)

	notifSvc := service.NewNotificationService(notifRepo, logger)
	auditSvc := service.NewAuditService(auditRepo, logger)
	authSvc := service.NewAuthService(userRepo, jwtManager, logger)
	invSvc := service.NewInvitationService(client, invRepo, auditSvc, logger)
	orgSvc := service.NewOrganizationService(client, orgRepo, userRepo, auditSvc, "test", logger)
	userSvc := service.NewUserService(userRepo, invRepo, auditSvc, logger)
	projectSvc := service.NewProjectService(projectRepo, userRepo, storage, notifSvc, auditSvc, logger)
	taskSvc := service.NewTaskService(taskRepo, projectRepo, userRepo, storage, notifSvc, auditSvc, logger)
	dashSvc := service.NewDashboardService(client)

	healthH := handler.NewHealthHandler(db, "projectsphere-test")
	authH := handler.NewAuthHandler(authSvc, logger)
	invH := handler.NewInvitationHandler(invSvc)
	orgH := handler.NewOrganizationHandler(orgSvc)
	userH := handler.NewUserHandler(userSvc)
	projectH := handler.NewProjectHandler(projectSvc)
	taskH := handler.NewTaskHandler(taskSvc)
	notifH := handler.NewNotificationHandler(notifSvc)
	auditH := handler.NewAuditHandler(auditSvc)
	dashH := handler.NewDashboardHandler(dashSvc)

	router := routes.SetupRouter(routes.RouterDeps{
		Logger:              logger,
		JWTManager:          jwtManager,
		UserRepo:            userRepo,
		HealthHandler:       healthH,
		AuthHandler:         authH,
		InvitationHandler:   invH,
		OrganizationHandler: orgH,
		UserHandler:         userH,
		ProjectHandler:      projectH,
		TaskHandler:         taskH,
		NotificationHandler: notifH,
		AuditHandler:        auditH,
		DashboardHandler:    dashH,
		CORSAllowedOrigins:  []string{"http://localhost:4200"},
		AppEnv:              "test",
	})

	authMW := middleware.AuthMiddleware(jwtManager, userRepo)
	tenantOnly := middleware.RequireTenantContext()
	router.GET("/api/test-tenant/workspace", authMW, tenantOnly, func(c *gin.Context) {
		orgID, err := util.RequireTenantOrganizationID(c.Request.Context())
		if err != nil {
			util.RespondError(c, err)
			return
		}
		util.RespondSuccess(c, 200, "tenant workspace", gin.H{"organization_id": orgID})
	})

	return &TestEnv{
		Client:         client,
		DB:             db,
		Router:         router,
		JWTManager:     jwtManager,
		Storage:        storage,
		OrgRepo:        orgRepo,
		UserRepo:       userRepo,
		InvRepo:        invRepo,
		ProjectRepo:    projectRepo,
		TaskRepo:       taskRepo,
		NotifRepo:      notifRepo,
		AuditRepo:      auditRepo,
		AuthService:    authSvc,
		InvService:     invSvc,
		OrgService:     orgSvc,
		UserService:    userSvc,
		ProjectService: projectSvc,
		TaskService:    taskSvc,
		NotifService:   notifSvc,
		AuditService:   auditSvc,
		DashboardSvc:   dashSvc,
		Logger:         logger,
	}
}
