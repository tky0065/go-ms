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
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/tky0065/go-ms-project-service/internal/config"
	httphandler "github.com/tky0065/go-ms-project-service/internal/handler/http"
	"github.com/tky0065/go-ms-project-service/internal/repository/postgres"
	"github.com/tky0065/go-ms-project-service/internal/usecase"
	"github.com/tky0065/go-ms-project-service/internal/userclient"
)

func main() {
	_ = godotenv.Load()

	cfg := config.Load()

	if cfg.AppEnv == "development" {
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stdout})
	}
	log.Info().Str("env", cfg.AppEnv).Msg("project-service starting")

	// ── Database ──────────────────────────────────────────────
	ctx := context.Background()
	dbPool, err := pgxpool.New(ctx, cfg.DBDSN)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to postgres")
	}
	defer dbPool.Close()

	if err := dbPool.Ping(ctx); err != nil {
		log.Fatal().Err(err).Msg("postgres ping failed")
	}
	log.Info().Msg("postgres connected")

	// ── gRPC client → user-service ────────────────────────────
	userClient, err := userclient.New(cfg.UserGRPCAddr)
	if err != nil {
		log.Fatal().Err(err).Str("addr", cfg.UserGRPCAddr).Msg("failed to connect to user-service gRPC")
	}
	log.Info().Str("addr", cfg.UserGRPCAddr).Msg("user-service gRPC client ready")

	// ── Wire dependencies ─────────────────────────────────────
	repo := postgres.New(dbPool)
	uc := usecase.New(repo, userClient)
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
		return c.JSON(fiber.Map{"status": "ok", "service": "project-service"})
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
	log.Info().Msg("project-service stopped")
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
