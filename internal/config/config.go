package config

import (
	"os"
	"strconv"
)

type Config struct {
	Environment    string
	Port          string
	DatabaseURL   string
	JWTSecret     string
	SessionSecret string
	Debug         bool
	LogLevel      string
}

func Load() *Config {
	return &Config{
		Environment:    getEnv("ENVIRONMENT", "development"),
		Port:          getEnv("PORT", "8080"),
		DatabaseURL:   getEnv("DATABASE_URL", "erp_system.db"),
		JWTSecret:     getEnv("JWT_SECRET", "your-secret-key-change-in-production"),
		SessionSecret: getEnv("SESSION_SECRET", "your-session-secret-change-in-production"),
		Debug:         getEnvBool("DEBUG", true),
		LogLevel:      getEnv("LOG_LEVEL", "info"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.ParseBool(value); err == nil {
			return parsed
		}
	}
	return defaultValue
}