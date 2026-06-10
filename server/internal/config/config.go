package config

import (
	"os"
	"strconv"
)

type Config struct {
	AppEnv             string
	Port               string
	DatabaseURL        string
	SeedPath           string
	AllowOrigin        string
	FrontendBaseURL    string
	JWTSecret          string
	JWTExpiresHours    int
	CookieSecure       bool
	DemoAuthEnabled    bool
	GitHubClientID     string
	GitHubClientSecret string
	GitHubRedirectURL  string
}

func Load() Config {
	return Config{
		AppEnv:             getEnv("APP_ENV", "development"),
		Port:               getEnv("PORT", "8080"),
		DatabaseURL:        getEnv("DATABASE_URL", "intern_energy_station.db"),
		SeedPath:           getEnv("SEED_PATH", "data/seed_interns.json"),
		AllowOrigin:        getEnv("ALLOW_ORIGIN", "http://localhost:5173"),
		FrontendBaseURL:    getEnv("FRONTEND_BASE_URL", "http://localhost:5173"),
		JWTSecret:          getEnv("JWT_SECRET", ""),
		JWTExpiresHours:    GetEnvInt("JWT_EXPIRES_HOURS", 24),
		CookieSecure:       getEnvBool("COOKIE_SECURE", false),
		DemoAuthEnabled:    getEnvBool("DEMO_AUTH_ENABLED", true),
		GitHubClientID:     getEnv("GITHUB_CLIENT_ID", ""),
		GitHubClientSecret: getEnv("GITHUB_CLIENT_SECRET", ""),
		GitHubRedirectURL:  getEnv("GITHUB_REDIRECT_URL", "http://localhost:8080/api/auth/github/callback"),
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func GetEnvInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func getEnvBool(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value == "true" || value == "1" || value == "yes"
}
