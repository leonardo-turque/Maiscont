package config

import (
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	AppEnv             string
	AppHost            string
	AppPort            string
	DatabaseURL        string
	StorageDir         string
	UploadDir          string
	FrontendDir        string
	CORSAllowedOrigins []string
	MaxUploadBytes     int64
	ConversionTimeout  time.Duration
	ShutdownTimeout    time.Duration
}

func Load() Config {
	maxUploadMB := envInt("MAX_UPLOAD_MB", 64)
	databaseURL := env("DATABASE_URL", "")
	if databaseURL == "" {
		databaseURL = buildDatabaseURL()
	}

	return Config{
		AppEnv:             env("APP_ENV", "development"),
		AppHost:            env("APP_HOST", "0.0.0.0"),
		AppPort:            env("APP_PORT", env("PORT", "8080")),
		DatabaseURL:        databaseURL,
		StorageDir:         env("STORAGE_DIR", "data/outputs"),
		UploadDir:          env("UPLOAD_DIR", "data/uploads"),
		FrontendDir:        env("FRONTEND_DIR", "web/frontend"),
		CORSAllowedOrigins: splitCSV(env("CORS_ALLOWED_ORIGINS", "*")),
		MaxUploadBytes:     int64(maxUploadMB) * 1024 * 1024,
		ConversionTimeout:  time.Duration(envInt("CONVERSION_TIMEOUT_SECONDS", 180)) * time.Second,
		ShutdownTimeout:    time.Duration(envInt("SHUTDOWN_TIMEOUT_SECONDS", 15)) * time.Second,
	}
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func envInt(key string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return value
}

func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	if len(out) == 0 {
		return []string{"*"}
	}
	return out
}

func buildDatabaseURL() string {
	host := env("POSTGRES_HOST", "")
	if host == "" {
		return ""
	}
	user := env("POSTGRES_USER", "app")
	password := env("POSTGRES_PASSWORD", "")
	db := env("POSTGRES_DB", "app")
	port := env("POSTGRES_PORT", "5432")
	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(user, password),
		Host:   host + ":" + port,
		Path:   db,
	}
	q := u.Query()
	q.Set("sslmode", env("POSTGRES_SSLMODE", "disable"))
	u.RawQuery = q.Encode()
	return u.String()
}
