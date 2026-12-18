package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all application configuration loaded from environment variables.
type Config struct {
	AppEnv             string
	AppPort            string
	AppName            string
	LogLevel           string
	DBHost             string
	DBPort             string
	DBUser             string
	DBPassword         string
	DBName             string
	DBSSLMode          string
	JWTSecret          string
	JWTExpiration      time.Duration
	JWTIssuer          string
	SuperAdminEmail    string
	SuperAdminPassword string
	SuperAdminFullName string
	CORSAllowedOrigins []string
	UploadDir          string
}

// Load reads configuration from .env (if present) and environment variables.
func Load() (*Config, error) {
	_ = godotenv.Load()

	expMinutes := getEnvInt("JWT_EXPIRATION_MINUTES", 60)
	if expMinutes <= 0 {
		expMinutes = 60
	}

	originsRaw := getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:4200")
	var origins []string
	for _, o := range strings.Split(originsRaw, ",") {
		trimmed := strings.TrimSpace(o)
		if trimmed != "" {
			origins = append(origins, trimmed)
		}
	}

	cfg := &Config{
		AppEnv:             getEnv("APP_ENV", "development"),
		AppPort:            getEnv("APP_PORT", "8080"),
		AppName:            getEnv("APP_NAME", "projectsphere-api"),
		LogLevel:           getEnv("LOG_LEVEL", "info"),
		DBHost:             getEnv("DB_HOST", "localhost"),
		DBPort:             getEnv("DB_PORT", "5432"),
		DBUser:             getEnv("DB_USER", "postgres"),
		DBPassword:         getEnv("DB_PASSWORD", ""),
		DBName:             getEnv("DB_NAME", "projectsphere"),
		DBSSLMode:          getEnv("DB_SSLMODE", "disable"),
		JWTSecret:          os.Getenv("JWT_SECRET"),
		JWTExpiration:      time.Duration(expMinutes) * time.Minute,
		JWTIssuer:          getEnv("JWT_ISSUER", "projectsphere"),
		SuperAdminEmail:    strings.TrimSpace(os.Getenv("SUPER_ADMIN_EMAIL")),
		SuperAdminPassword: os.Getenv("SUPER_ADMIN_PASSWORD"),
		SuperAdminFullName: getEnv("SUPER_ADMIN_FULL_NAME", "Platform Super Admin"),
		CORSAllowedOrigins: origins,
		UploadDir:          getEnv("UPLOAD_DIR", "./uploads"),
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// Validate checks that mandatory configuration values are present.
func (c *Config) Validate() error {
	if strings.TrimSpace(c.JWTSecret) == "" {
		return fmt.Errorf("JWT_SECRET environment variable is required")
	}
	if len(c.JWTSecret) < 16 {
		return fmt.Errorf("JWT_SECRET must be at least 16 characters")
	}
	if strings.TrimSpace(c.DBHost) == "" {
		return fmt.Errorf("DB_HOST environment variable is required")
	}
	if strings.TrimSpace(c.DBUser) == "" {
		return fmt.Errorf("DB_USER environment variable is required")
	}
	if strings.TrimSpace(c.DBName) == "" {
		return fmt.Errorf("DB_NAME environment variable is required")
	}
	return nil
}

// DSN returns the PostgreSQL connection string.
func (c *Config) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.DBHost, c.DBPort, c.DBUser, c.DBPassword, c.DBName, c.DBSSLMode,
	)
}

func getEnv(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(val)
	if err != nil {
		return fallback
	}
	return parsed
}
