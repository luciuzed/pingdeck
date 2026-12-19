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
	c := Config{
		Port:          os.Getenv("PORT"),
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		AdminToken:    os.Getenv("ADMIN_TOKEN"),
		RetentionDays: 30,
	}
	if raw := os.Getenv("RETENTION_DAYS"); raw != "" {
		days, err := strconv.Atoi(raw)
		if err != nil || days < 1 || days > 36500 {
			return c, errors.New("RETENTION_DAYS must be between 1 and 36500")
		}
		c.RetentionDays = days
	}
	if raw := os.Getenv("SEED_DEMO"); raw != "" {
		enabled, err := strconv.ParseBool(raw)
		if err != nil {
			return c, errors.New("SEED_DEMO must be true or false")
		}
		c.SeedDemo = enabled
	}
	if c.Port == "" {
		c.Port = "8080"
	}
	if p, err := strconv.Atoi(c.Port); err != nil || p < 1 || p > 65535 {
		return c, errors.New("invalid PORT")
	}
	if strings.TrimSpace(c.DatabaseURL) == "" {
		return c, errors.New("DATABASE_URL is required")
	}
	if c.AdminToken == "" || strings.ContainsAny(c.AdminToken, " \t\r\n") {
		return c, errors.New("ADMIN_TOKEN must be nonempty and contain no whitespace")
	}
	if level := os.Getenv("LOG_LEVEL"); level != "" {
		if err := c.LogLevel.UnmarshalText([]byte(level)); err != nil {
			return c, errors.New("invalid LOG_LEVEL")
		}
	}
	return c, nil
}
