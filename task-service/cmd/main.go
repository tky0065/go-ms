package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/tky0065/go-ms-task-service/internal/config"
	httphandler "github.com/tky0065/go-ms-task-service/internal/handler/http"
	"github.com/tky0065/go-ms-task-service/internal/kafka"
	mongorepo "github.com/tky0065/go-ms-task-service/internal/repository/mongo"
	"github.com/tky0065/go-ms-task-service/internal/usecase"
)

func main() {
	_ = godotenv.Load()

	cfg := config.Load()

	if cfg.AppEnv == "development" {
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stdout})
	}
	log.Info().Str("env", cfg.AppEnv).Msg("task-service starting")

	// ── MongoDB ───────────────────────────────────────────────
	ctx := context.Background()
	mongoClient, err := mongo.Connect(options.Client().ApplyURI(cfg.MongoURI))
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to mongodb")
	}
	defer func() {
		if err := mongoClient.Disconnect(ctx); err != nil {
			log.Error().Err(err).Msg("mongodb disconnect error")
		}
	}()

	if err := mongoClient.Ping(ctx, nil); err != nil {
		log.Fatal().Err(err).Msg("mongodb ping failed")
	}
	log.Info().Msg("mongodb connected")

	db := mongoClient.Database(cfg.MongoDB)

	// ── Kafka publisher ───────────────────────────────────────
	publisher := kafka.NewPublisher(cfg.KafkaBrokers)
	defer func() {
		if err := publisher.Close(); err != nil {
			log.Error().Err(err).Msg("kafka close error")
		}
	}()
	log.Info().Strs("brokers", cfg.KafkaBrokers).Msg("kafka publisher ready")

	// ── Wire dependencies ─────────────────────────────────────
	repo := mongorepo.New(db)
	uc := usecase.New(repo, publisher)
	h := httphandler.New(uc)

	// ── HTTP server ───────────────────────────────────────────
	app := fiber.New(fiber.Config{
		ErrorHandler: errorHandler,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	})
	app.Use(recover.New())
	app.Use(requestid.New())
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "service": "task-service"})
	})
	h.RegisterRoutes(app)

	// ── Start & graceful shutdown ─────────────────────────────
	go func() {
		addr := fmt.Sprintf(":%s", cfg.HTTPPort)
		log.Info().Str("addr", addr).Msg("HTTP server listening")
		if err := app.Listen(addr); err != nil {
			log.Fatal().Err(err).Msg("HTTP server error")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("shutting down...")
	if err := app.ShutdownWithTimeout(5 * time.Second); err != nil {
		log.Error().Err(err).Msg("HTTP shutdown error")
	}
	log.Info().Msg("task-service stopped")
}

func errorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	msg := "internal server error"
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		msg = e.Message
	}
	return c.Status(code).JSON(fiber.Map{"error": msg})
}
