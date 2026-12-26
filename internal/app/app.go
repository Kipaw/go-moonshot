package app

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	_ "moonshot/docs"

	"moonshot/config"
	"moonshot/internal/adapter/cloudflare"
	"moonshot/internal/adapter/handler"
	"moonshot/internal/adapter/repository"
	"moonshot/internal/core/service"
	"moonshot/lib/auth"
	"moonshot/lib/middleware"
	"moonshot/lib/pagination"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	swagger "github.com/gofiber/swagger"
	"github.com/rs/zerolog/log"
)

func RunServer() {
	cfg := config.NewConfig()

	pg, err := cfg.ConnectionPostgres()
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
	r2Adapter := cloudflare.NewCloudflareR2Adapter(r2Client, cfg)

	// Lib
	jwtService := auth.NewJwt(cfg)
	authMiddleware := middleware.NewMiddleware(cfg)
	paginate := pagination.NewPagination()

	// Auth: repository -> service -> handler
	authRepo := repository.NewAuthRepository(pg.DB)
	authService := service.NewAuthService(authRepo, jwtService)
	authHandler := handler.NewAuthHandler(authService)

	// Category: repository -> service -> handler
	categoryRepo := repository.NewCategoryRepository(pg.DB)
	categoryService := service.NewCategoryService(categoryRepo)
	categoryHandler := handler.NewCategoryHandler(categoryService)

	// Content: repository -> service -> handler
	contentRepo := repository.NewContentRepository(pg.DB)
	contentService := service.NewContentService(contentRepo, paginate, r2Adapter)
	contentHandler := handler.NewContentHandler(contentService)

	// User: repository -> service -> handler
	userRepo := repository.NewUserRepository(pg.DB)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	// Fiber
	app := fiber.New()
	app.Use(cors.New())
	app.Use(recover.New())
	app.Use(logger.New(logger.Config{
		Format: "[${time}] ${ip} ${status} - ${latency} ${method} ${path}\n",
	}))

	// Swagger (dimatikan di production supaya struktur API tidak terbuka)
	if cfg.App.AppEnv != "production" {
		app.Get("/swagger/*", swagger.HandlerDefault)
	}

	api := app.Group("/api")
	api.Get("/ping", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"message": "pong"})
	})
	api.Post("/auth/login", authHandler.Login)

	// publik (buat frontend)
	api.Get("/categories", categoryHandler.GetCategories)
	api.Get("/contents", contentHandler.GetPublishedContents)
	api.Get("/contents/:contentID", contentHandler.GetPublishedContentDetail)

	// admin (wajib token)
	admin := api.Group("/admin", authMiddleware.CheckToken())
	admin.Get("/categories", categoryHandler.GetCategories)
	admin.Get("/categories/:categoryID", categoryHandler.GetCategoryByID)
	admin.Post("/categories", categoryHandler.CreateCategory)
	admin.Put("/categories/:categoryID", categoryHandler.EditCategoryByID)
	admin.Delete("/categories/:categoryID", categoryHandler.DeleteCategory)
	admin.Get("/contents", contentHandler.GetContents)
	admin.Get("/contents/:contentID", contentHandler.GetContentByID)
	admin.Post("/contents", contentHandler.CreateContent)
	admin.Put("/contents/:contentID", contentHandler.UpdateContent)
	admin.Delete("/contents/:contentID", contentHandler.DeleteContent)
	admin.Post("/upload", contentHandler.UploadImageR2)
	admin.Get("/profile", userHandler.GetProfile)
	admin.Put("/profile/password", userHandler.UpdatePassword)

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
