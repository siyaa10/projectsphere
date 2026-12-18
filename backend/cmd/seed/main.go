package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/aurex/projectsphere/backend/internal/config"
	"github.com/aurex/projectsphere/backend/internal/database"
	"github.com/aurex/projectsphere/backend/internal/repository"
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
		logger.Error("failed to connect to database", slog.String("error", err.Error()))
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

	userRepo := repository.NewUserRepository(client)
	jwtManager := util.NewJWTManager(cfg.JWTSecret, cfg.JWTExpiration, cfg.JWTIssuer)
	authService := service.NewAuthService(userRepo, jwtManager, logger)

	if err := authService.BootstrapSuperAdmin(
		ctx,
		cfg.SuperAdminEmail,
		cfg.SuperAdminPassword,
		cfg.SuperAdminFullName,
	); err != nil {
		logger.Error("failed to bootstrap super admin", slog.String("error", err.Error()))
		os.Exit(1)
	}

	logger.Info("super admin bootstrap completed successfully")
}
