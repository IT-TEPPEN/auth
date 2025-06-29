package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Environment   string
	DatabaseURL   string
	JWTSecret     string
	ServerHost    string
	ServerPort    string
	FrontendURL   string
	AllowedOrigins []string
}

func Load() *Config {
	// Load .env file if it exists
	_ = godotenv.Load()

	return &Config{
		Environment:    getEnv("GO_ENV", "development"),
		DatabaseURL:    getEnv("DATABASE_URL", "postgres://auth_user:auth_password@localhost:5432/auth_db?sslmode=disable"),
		JWTSecret:      getEnv("JWT_SECRET", "your-super-secret-jwt-key-change-this-in-production"),
		ServerHost:     getEnv("SERVER_HOST", "localhost"),
		ServerPort:     getEnv("SERVER_PORT", "8080"),
		FrontendURL:    getEnv("FRONTEND_URL", "http://localhost:3000"),
		AllowedOrigins: []string{
			getEnv("FRONTEND_URL", "http://localhost:3000"),
			"http://localhost:8080",
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}