package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aurex/projectsphere/backend/internal/config"
	"github.com/aurex/projectsphere/backend/internal/database"
	"github.com/aurex/projectsphere/backend/internal/handler"
	"github.com/aurex/projectsphere/backend/internal/repository"
	"github.com/aurex/projectsphere/backend/internal/routes"
	"github.com/aurex/projectsphere/backend/internal/service"
	"github.com/aurex/projectsphere/backend/internal/util"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load configuration", slog.String("error", err.Error()))
		os.Exit(1)
	}

	logger := util.NewLogger(cfg.LogLevel)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, db, err := database.NewPostgresClient(ctx, cfg, logger)
	if err != nil {
		logger.Error("failed to initialize database", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer func() {
		_ = client.Close()
		_ = db.Close()
	}()

	if err := database.RunMigrations(ctx, client, logger); err != nil {
		logger.Error("failed to run migrations", slog.String("error", err.Error()))
		os.Exit(1)
	}

	storage, err := util.NewLocalFileStorage(cfg.UploadDir, util.DefaultMaxUploadBytes)
	if err != nil {
		logger.Error("failed to initialize file storage", slog.String("error", err.Error()))
		os.Exit(1)
	}

	// Repositories
	orgRepo := repository.NewOrganizationRepository(client)
	userRepo := repository.NewUserRepository(client)
	invRepo := repository.NewInvitationRepository(client)
	projectRepo := repository.NewProjectRepository(client)
	taskRepo := repository.NewTaskRepository(client)
	notifRepo := repository.NewNotificationRepository(client)
	auditRepo := repository.NewAuditRepository(client)

	jwtManager := util.NewJWTManager(cfg.JWTSecret, cfg.JWTExpiration, cfg.JWTIssuer)

	// Services
	notifService := service.NewNotificationService(notifRepo, logger)
	auditService := service.NewAuditService(auditRepo, logger)
	authService := service.NewAuthService(userRepo, jwtManager, logger)
	invService := service.NewInvitationService(client, invRepo, auditService, logger)
	orgService := service.NewOrganizationService(client, orgRepo, userRepo, auditService, cfg.AppEnv, logger)
	userService := service.NewUserService(userRepo, invRepo, auditService, logger)
	projectService := service.NewProjectService(projectRepo, userRepo, storage, notifService, auditService, logger)
	taskService := service.NewTaskService(taskRepo, projectRepo, userRepo, storage, notifService, auditService, logger)
	dashboardService := service.NewDashboardService(client)

	// Handlers
	healthHandler := handler.NewHealthHandler(db, cfg.AppName)
	authHandler := handler.NewAuthHandler(authService, logger)
	invHandler := handler.NewInvitationHandler(invService)
	orgHandler := handler.NewOrganizationHandler(orgService)
	userHandler := handler.NewUserHandler(userService)
	projectHandler := handler.NewProjectHandler(projectService)
	taskHandler := handler.NewTaskHandler(taskService)
	notifHandler := handler.NewNotificationHandler(notifService)
	auditHandler := handler.NewAuditHandler(auditService)
	dashboardHandler := handler.NewDashboardHandler(dashboardService)

	router := routes.SetupRouter(routes.RouterDeps{
		Logger:              logger,
		JWTManager:          jwtManager,
		UserRepo:            userRepo,
		HealthHandler:       healthHandler,
		AuthHandler:         authHandler,
		InvitationHandler:   invHandler,
		OrganizationHandler: orgHandler,
		UserHandler:         userHandler,
		ProjectHandler:      projectHandler,
		TaskHandler:         taskHandler,
		NotificationHandler: notifHandler,
		AuditHandler:        auditHandler,
		DashboardHandler:    dashboardHandler,
		CORSAllowedOrigins:  cfg.CORSAllowedOrigins,
		AppEnv:              cfg.AppEnv,
	})

	srv := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		logger.Info("starting HTTP server",
			slog.String("port", cfg.AppPort),
			slog.String("env", cfg.AppEnv),
		)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("HTTP server error", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down HTTP server gracefully")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server forced to shutdown", slog.String("error", err.Error()))
	}
	logger.Info("server stopped")
}
