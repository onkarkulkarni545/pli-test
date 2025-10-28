package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	DatabaseURL    string
	JWTSecret      string
	ServerTimeout  time.Duration
	AllowedOrigins []string
	Environment    string
}

func Load() *Config {
	timeout, _ := strconv.Atoi(getEnv("SERVER_TIMEOUT", "30"))
	
	return &Config{
		DatabaseURL:    getEnv("DATABASE_URL", "postgres://user:password@localhost/nbf_db?sslmode=disable"),
		JWTSecret:      getEnv("JWT_SECRET", "your-secret-key"),
		ServerTimeout:  time.Duration(timeout) * time.Second,
		AllowedOrigins: []string{getEnv("ALLOWED_ORIGINS", "*")},
		Environment:    getEnv("ENVIRONMENT", "development"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}