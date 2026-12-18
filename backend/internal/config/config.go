package config

import (
	"errors"
	"log/slog"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port          string
	DatabaseURL   string
	AdminToken    string
	LogLevel      slog.Level
	SeedDemo      bool
	RetentionDays int
}

func Load() (Config, error) {
	cfg := Config{
		Port:          os.Getenv("PORT"),
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		AdminToken:    os.Getenv("ADMIN_TOKEN"),
		RetentionDays: 30,
	}

	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	port, err := strconv.Atoi(cfg.Port)
	if err != nil || port < 1 || port > 65535 {
		return cfg, errors.New("invalid PORT")
	}

	if raw := os.Getenv("RETENTION_DAYS"); raw != "" {
		days, err := strconv.Atoi(raw)
		if err != nil || days < 1 || days > 36500 {
			return cfg, errors.New("RETENTION_DAYS must be between 1 and 36500")
		}
		cfg.RetentionDays = days
	}

	if raw := os.Getenv("SEED_DEMO"); raw != "" {
		enabled, err := strconv.ParseBool(raw)
		if err != nil {
			return cfg, errors.New("SEED_DEMO must be true or false")
		}
		cfg.SeedDemo = enabled
	}

	if strings.TrimSpace(cfg.DatabaseURL) == "" {
		return cfg, errors.New("DATABASE_URL is required")
	}

	if cfg.AdminToken == "" || strings.ContainsAny(cfg.AdminToken, " \t\r\n") {
		return cfg, errors.New("ADMIN_TOKEN must be nonempty and contain no whitespace")
	}

	if level := os.Getenv("LOG_LEVEL"); level != "" {
		if err := cfg.LogLevel.UnmarshalText([]byte(level)); err != nil {
			return cfg, errors.New("invalid LOG_LEVEL")
		}
	}
	return cfg, nil
}
