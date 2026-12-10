package config

import (
	"errors"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Port             string
	DatabaseURL      string
	JWTAccessSecret  string
	JWTRefreshSecret string
	JWTAccessTTL     time.Duration
	JWTRefreshTTL    time.Duration
	JWTIssuer        string
	CookieDomain     string
	CookieSecure     bool
	CookieSameSite   http.SameSite
}

func Load() (*Config, error) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return nil, errors.New("DATABASE_URL is required")
	}

	accessSecret := os.Getenv("JWT_ACCESS_SECRET")
	if accessSecret == "" {
		return nil, errors.New("JWT_ACCESS_SECRET is required")
	}

	refreshSecret := os.Getenv("JWT_REFRESH_SECRET")
	if refreshSecret == "" {
		return nil, errors.New("JWT_REFRESH_SECRET is required")
	}

	accessTTL, err := parseDuration("JWT_ACCESS_TTL", 15*time.Minute)
	if err != nil {
		return nil, err
	}

	refreshTTL, err := parseDuration("JWT_REFRESH_TTL", 7*24*time.Hour)
	if err != nil {
		return nil, err
	}

	cookieSecure := false
	if v := os.Getenv("COOKIE_SECURE"); v != "" {
		parsed, err := strconv.ParseBool(v)
		if err != nil {
			return nil, err
		}
		cookieSecure = parsed
	}

	return &Config{
		Port:             getEnv("PORT", "8080"),
		DatabaseURL:      databaseURL,
		JWTAccessSecret:  accessSecret,
		JWTRefreshSecret: refreshSecret,
		JWTAccessTTL:     accessTTL,
		JWTRefreshTTL:    refreshTTL,
		JWTIssuer:        getEnv("JWT_ISSUER", "routevaire"),
		CookieDomain:     os.Getenv("COOKIE_DOMAIN"),
		CookieSecure:     cookieSecure,
		CookieSameSite:   parseSameSite(os.Getenv("COOKIE_SAME_SITE")),
	}, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func parseDuration(key string, fallback time.Duration) (time.Duration, error) {
	if v := os.Getenv(key); v != "" {
		return time.ParseDuration(v)
	}
	return fallback, nil
}

func parseSameSite(v string) http.SameSite {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "strict":
		return http.SameSiteStrictMode
	case "none":
		return http.SameSiteNoneMode
	default:
		return http.SameSiteLaxMode
	}
}
