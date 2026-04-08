package config

import (
	"os"
	"strings"
	"time"
)

// Config holds all configuration for the task-service.
type Config struct {
	AppEnv       string
	HTTPPort     string
	MongoURI     string
	MongoDB      string
	KafkaBrokers []string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

// Load reads config from environment variables. Panics on missing required values.
func Load() *Config {
	brokers := strings.Split(mustGetEnv("KAFKA_BROKERS"), ",")
	return &Config{
		AppEnv:       getEnv("APP_ENV", "production"),
		HTTPPort:     getEnv("HTTP_PORT", "3003"),
		MongoURI:     mustGetEnv("MONGO_URI"),
		MongoDB:      getEnv("MONGO_DB", "tasks_db"),
		KafkaBrokers: brokers,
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
