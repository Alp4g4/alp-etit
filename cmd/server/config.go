package main

import (
	"errors"
	"log/slog"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	HTTPAddr           string
	LogLevel           slog.Level
	DatabaseURL        string
	GoogleClientID     string
	GoogleClientSecret string
	GoogleRedirectURL  string
	AllowedEmails      []string
	CookieSecure       bool
}

// loadConfig is the only code that reads the environment: it applies
// defaults, validates, and reports every missing or invalid value at once.
func loadConfig() (Config, error) {
	cfg := Config{
		HTTPAddr:           getenv("HTTP_ADDR", ":8080"),
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		GoogleClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		GoogleRedirectURL:  os.Getenv("GOOGLE_REDIRECT_URL"),
		AllowedEmails:      splitAndTrim(os.Getenv("ALLOWED_EMAILS")),
		CookieSecure:       getenv("COOKIE_SECURE", "true") != "false",
	}

	level, err := parseLogLevel(getenv("LOG_LEVEL", "info"))
	var errs []error
	if err != nil {
		errs = append(errs, err)
	}
	cfg.LogLevel = level

	if cfg.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	}
	if cfg.GoogleClientID == "" {
		errs = append(errs, errors.New("GOOGLE_CLIENT_ID is required"))
	}
	if cfg.GoogleClientSecret == "" {
		errs = append(errs, errors.New("GOOGLE_CLIENT_SECRET is required"))
	}
	if cfg.GoogleRedirectURL == "" {
		errs = append(errs, errors.New("GOOGLE_REDIRECT_URL is required"))
	}
	if len(cfg.AllowedEmails) == 0 {
		errs = append(errs, errors.New("ALLOWED_EMAILS is required"))
	}

	return cfg, errors.Join(errs...)
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func splitAndTrim(raw string) []string {
	var out []string
	for part := range strings.SplitSeq(raw, ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func parseLogLevel(raw string) (slog.Level, error) {
	var level slog.Level
	if err := level.UnmarshalText([]byte(raw)); err != nil {
		return slog.LevelInfo, errors.New("LOG_LEVEL must be one of debug, info, warn, error, got " + strconv.Quote(raw))
	}
	return level, nil
}
