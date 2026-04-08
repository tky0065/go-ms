package config

import (
	"os"
	"time"
)

// Config holds all configuration for the project-service.
type Config struct {
	AppEnv       string
	HTTPPort     string
	DBDSN        string
	UserGRPCAddr string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

// Load reads config from environment variables. Panics on missing required values.
func Load() *Config {
	return &Config{
		AppEnv:       getEnv("APP_ENV", "production"),
		HTTPPort:     getEnv("HTTP_PORT", "3002"),
		DBDSN:        mustGetEnv("DB_DSN"),
		UserGRPCAddr: mustGetEnv("USER_GRPC_ADDR"),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func mustGetEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic("missing required environment variable: " + key)
	}
	return v
}
