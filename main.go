package main

import (
	"artboard-v2/api"
	"artboard-v2/api/responses"
	"artboard-v2/config"
	"artboard-v2/image"
	"artboard-v2/log"
	"artboard-v2/models"
	"artboard-v2/socket"
	"fmt"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"os"
)

func main() {
	logger := log.New("Bootstrapper")

	logger.Info("Loading environment configuration...")
	if err := config.Load(); err != nil {
		logger.Fatal("Failed to load:\n%s", err)
		return
	}

	logger = log.New(*config.GetString("APP_NAME", "Art-board"))
	logger.SetLevel(log.LevelByName(*config.GetString("LOG_LEVEL", "INFO")))

	if database, err := initialiseDatabase(logger); err == nil {
		if err := image.InitialiseHandler(logger); err == nil {
			initialiseFiber(logger, database)
			return
		}
	}

	logger.Warn("Failed to initialise, exiting...")
	os.Exit(1)
}

func buildConnectionString(format string) string {
	return fmt.Sprintf(format,
		*config.GetString("DB_USER", ""),
		*config.GetString("DB_PASSWORD", ""),
		*config.GetString("DB_HOST", "localhost"),
		*config.GetString("DB_PORT", "5432"),
		*config.GetString("DB_NAME", "artboard"),
	)
}

func initialiseDatabase(logger *log.Logger) (*gorm.DB, error) {
	logger.Debug("Initialising database instance...")

	host, port := *config.GetString("DB_HOST", "localhost"), *config.GetString("DB_PORT", "5432")
	logger.Info("Connecting to Postgres database at %s:%s...", host, port)
	conn := postgres.Open(buildConnectionString("user=%s password=%s host=%s port=%s dbname=%s sslmode=disable"))

	var database, err = gorm.Open(conn)
	if err != nil {
		logger.Fatal("Failed to connect:\n%s", err)
		return nil, err
	}

	if dbConfig, err := database.DB(); err == nil {
		dbConfig.SetMaxIdleConns(*config.GetInt("DB_MAX_IDLE_CONNECTIONS", 10))
		dbConfig.SetMaxOpenConns(*config.GetInt("DB_MAX_OPEN_CONNECTIONS", 50))
	} else {
		logger.Error("Failed to retrieve database configuration:\n%s", err)
	}

	logger.Info("Auto-migrating database...")
	if err = database.AutoMigrate(&models.Board{}, &models.Palette{}, &models.PaletteColor{}, &models.User{}); err != nil {
		logger.Fatal("Migration failed:\n%s", err)
		return nil, err
	}

	return database, nil
}

func initialiseFiber(logger *log.Logger, database *gorm.DB) {
	logger.Debug("Initialising Fiber instance...")
	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
		CaseSensitive:         true,
		StrictRouting:         true,
		ErrorHandler: func(ctx *fiber.Ctx, err error) error {
			return responses.SendError(ctx, fiber.StatusInternalServerError, err.Error())
		},
	})

	if *config.GetBool("CORS_ENABLED", false) {
		app.Use(cors.New(cors.Config{
			AllowCredentials: true,
			AllowOrigins:     *config.GetString("CORS_ORIGINS", "http://localhost"),
		}))
	}

	api.RegisterRoutes(app, logger, database)
	socket.RegisterSocket(app, logger)

	listenAddress := *config.GetString("LISTEN_ADDRESS", ":8080")
	logger.Info("Starting HTTP server at %s...", listenAddress)

	if err := app.Listen(listenAddress); err != nil {
		logger.Fatal("Failed to start:\n%s", err)
	}
}
