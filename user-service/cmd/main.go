package main

import (
	"context"
	"fmt"
	"net"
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
	"google.golang.org/grpc"

	userpb "github.com/tky0065/go-ms-shared/proto/user"
	"github.com/tky0065/go-ms-user-service/internal/config"
	grpchandler "github.com/tky0065/go-ms-user-service/internal/handler/grpc"
	httphandler "github.com/tky0065/go-ms-user-service/internal/handler/http"
	"github.com/tky0065/go-ms-user-service/internal/repository/postgres"
	"github.com/tky0065/go-ms-user-service/internal/token"
	"github.com/tky0065/go-ms-user-service/internal/usecase"
)

func main() {
	_ = godotenv.Load()

	cfg := config.Load()

	if cfg.AppEnv == "development" {
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stdout})
	}
	log.Info().Str("env", cfg.AppEnv).Msg("user-service starting")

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

	tokenMgr, err := token.NewManager(cfg.JWTPrivateKey, cfg.JWTPublicKey, cfg.JWTAccessTTL)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to load JWT keys")
	}

	repo := postgres.New(dbPool)
	uc := usecase.New(repo, tokenMgr)
	httpH := httphandler.New(uc, tokenMgr)
	grpcH := grpchandler.New(uc)

	app := fiber.New(fiber.Config{
		ErrorHandler: errorHandler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	})
	app.Use(recover.New())
	app.Use(requestid.New())
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "service": "user-service"})
	})
	httpH.RegisterRoutes(app)

	grpcServer := grpc.NewServer()
	userpb.RegisterUserServiceServer(grpcServer, grpcH)

	go func() {
		addr := fmt.Sprintf(":%s", cfg.HTTPPort)
		log.Info().Str("addr", addr).Msg("HTTP server listening")
		if err := app.Listen(addr); err != nil {
			log.Fatal().Err(err).Msg("HTTP server error")
		}
	}()

	go func() {
		addr := fmt.Sprintf(":%s", cfg.GRPCPort)
		lis, err := net.Listen("tcp", addr)
		if err != nil {
			log.Fatal().Err(err).Msg("failed to listen for gRPC")
		}
		log.Info().Str("addr", addr).Msg("gRPC server listening")
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatal().Err(err).Msg("gRPC server error")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("shutting down...")
	grpcServer.GracefulStop()
	if err := app.ShutdownWithTimeout(5 * time.Second); err != nil {
		log.Error().Err(err).Msg("HTTP shutdown error")
	}
	log.Info().Msg("user-service stopped")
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
