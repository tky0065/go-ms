package main

import (
"context"
"fmt"
"os"
"os/signal"
"syscall"
"time"

"github.com/gofiber/fiber/v2"
"github.com/joho/godotenv"
"github.com/rs/zerolog"
"github.com/rs/zerolog/log"
"go.mongodb.org/mongo-driver/v2/mongo"
"go.mongodb.org/mongo-driver/v2/mongo/options"

"github.com/tky0065/go-ms-notification-service/internal/config"
"github.com/tky0065/go-ms-notification-service/internal/consumer"
"github.com/tky0065/go-ms-notification-service/internal/notifier"
mongorepo "github.com/tky0065/go-ms-notification-service/internal/repository/mongo"
"github.com/tky0065/go-ms-notification-service/internal/service"
)

func main() {
_ = godotenv.Load()

cfg := config.Load()

if cfg.AppEnv == "development" {
log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stdout})
}
log.Info().Str("env", cfg.AppEnv).Msg("notification-service starting")

// ── MongoDB ───────────────────────────────────────────────
ctx, cancel := context.WithCancel(context.Background())
defer cancel()

mongoClient, err := mongo.Connect(options.Client().ApplyURI(cfg.MongoURI))
if err != nil {
log.Fatal().Err(err).Msg("failed to connect to mongodb")
}
defer func() {
shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
defer shutdownCancel()
if err := mongoClient.Disconnect(shutdownCtx); err != nil {
log.Error().Err(err).Msg("mongodb disconnect error")
}
}()

if err := mongoClient.Ping(ctx, nil); err != nil {
log.Fatal().Err(err).Msg("mongodb ping failed")
}
log.Info().Msg("mongodb connected")

// ── Wire dependencies ─────────────────────────────────────
repo := mongorepo.New(mongoClient.Database(cfg.MongoDB))
n := notifier.NewLogNotifier()
svc := service.New(repo, n)

// ── Kafka consumer ────────────────────────────────────────
c := consumer.NewKafkaConsumer(cfg.KafkaBrokers, cfg.KafkaTopics, cfg.KafkaGroupID, svc)
defer func() {
if err := c.Close(); err != nil {
log.Error().Err(err).Msg("kafka close error")
}
}()

log.Info().
Strs("topics", cfg.KafkaTopics).
Str("group", cfg.KafkaGroupID).
Msg("kafka consumer configured")

// Start consumer in background
consumerErr := make(chan error, 1)
go func() {
consumerErr <- c.Start(ctx)
}()

// ── Health endpoint ───────────────────────────────────────
app := fiber.New(fiber.Config{ReadTimeout: 5 * time.Second})
app.Get("/health", func(c *fiber.Ctx) error {
return c.JSON(fiber.Map{"status": "ok", "service": "notification-service"})
})
go func() {
addr := fmt.Sprintf(":%s", cfg.HTTPPort)
log.Info().Str("addr", addr).Msg("health endpoint listening")
if err := app.Listen(addr); err != nil {
log.Error().Err(err).Msg("health server error")
}
}()

// ── Graceful shutdown ─────────────────────────────────────
quit := make(chan os.Signal, 1)
signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

select {
case <-quit:
log.Info().Msg("signal received, shutting down...")
case err := <-consumerErr:
if err != nil {
log.Error().Err(err).Msg("consumer error")
}
}

cancel() // stop the consumer loop
if err := app.ShutdownWithTimeout(5 * time.Second); err != nil {
log.Error().Err(err).Msg("health server shutdown error")
}
log.Info().Msg("notification-service stopped")
}
