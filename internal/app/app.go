package app

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"moonshot/config"
	"moonshot/lib/auth"
	"moonshot/lib/middleware"
	"moonshot/lib/pagination"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/rs/zerolog/log"
)

func RunServer() {
	cfg := config.NewConfig()

	_, err := cfg.ConnectionPostgres()
	if err != nil {
		log.Fatal().Err(err).Msg("gagal konek database")
	}

	// Cloudflare R2
	awsCfg := cfg.LoadAwsConfig()
	r2Client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(
			fmt.Sprintf("https://%s.r2.cloudflarestorage.com", cfg.R2.AccountID),
		)
	})
	_ = r2Client

	_ = auth.NewJwt(cfg)
	_ = middleware.NewMiddleware(cfg)
	_ = pagination.NewPagination()

	// Fiber
	app := fiber.New()
	app.Use(cors.New())
	app.Use(recover.New())
	app.Use(logger.New(logger.Config{
		Format: "[${time}] ${ip} ${status} - ${latency} ${method} ${path}\n",
	}))

	api := app.Group("/api")
	api.Get("/ping", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"message": "pong"})
	})

	go func() {
		if err := app.Listen(":" + cfg.App.AppPort); err != nil {
			log.Fatal().Err(err).Msg("gagal menjalankan server")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit // program berhenti di sini sampai Ctrl+C

	log.Info().Msg("server dimatikan...")
	_ = app.Shutdown()
}
