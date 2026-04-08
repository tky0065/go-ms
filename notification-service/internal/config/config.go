package config

import (
	"os"
	"strings"
)

// Config holds all configuration for the notification-service.
type Config struct {
	AppEnv       string
	MongoURI     string
	MongoDB      string
	KafkaBrokers []string
	KafkaGroupID string
	KafkaTopics  []string
	// HTTPPort exposes the /health endpoint
	HTTPPort string
}

// Load reads config from environment variables. Panics on missing required values.
func Load() *Config {
	brokers := strings.Split(mustGetEnv("KAFKA_BROKERS"), ",")
	topics := strings.Split(mustGetEnv("KAFKA_TOPICS"), ",")

	return &Config{
		AppEnv:       getEnv("APP_ENV", "production"),
		MongoURI:     mustGetEnv("MONGO_URI"),
		MongoDB:      getEnv("MONGO_DB", "notifications_db"),
		KafkaBrokers: brokers,
		KafkaGroupID: getEnv("KAFKA_GROUP_ID", "notification-group"),
		KafkaTopics:  topics,
		HTTPPort:     getEnv("HTTP_PORT", "3004"),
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
