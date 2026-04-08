package config

import (
	"os"
	"time"
)

// Config holds all configuration for the user-service.
// Values are loaded from environment variables. Fail fast if required values are missing.
type Config struct {
	AppEnv          string
	HTTPPort        string
	GRPCPort        string
	DBDSN           string
	JWTPrivateKey   string
	JWTPublicKey    string
	JWTAccessTTL    time.Duration
}

// Load reads config from environment variables.
func Load() *Config {
	accessTTL, err := time.ParseDuration(getEnv("JWT_ACCESS_TTL", "15m"))
	if err != nil {
		accessTTL = 15 * time.Minute
	}

	return &Config{
		AppEnv:        getEnv("APP_ENV", "production"),
		HTTPPort:      getEnv("HTTP_PORT", "3001"),
		GRPCPort:      getEnv("GRPC_PORT", "50051"),
		DBDSN:         mustGetEnv("DB_DSN"),
		JWTPrivateKey: mustGetEnv("JWT_PRIVATE_KEY_PATH"),
		JWTPublicKey:  mustGetEnv("JWT_PUBLIC_KEY_PATH"),
		JWTAccessTTL:  accessTTL,
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// mustGetEnv panics if the env var is not set — fail fast on startup.
func mustGetEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic("missing required environment variable: " + key)
	}
	return v
}
