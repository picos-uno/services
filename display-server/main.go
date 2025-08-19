package main

import (
	"database/sql"
	"os"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	_ "github.com/mattn/go-sqlite3"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/picos/display-server/internal/handler"
	"github.com/picos/display-server/internal/repository"
	"github.com/picos/display-server/internal/service"
)

func main() {
	// Load .env file
	godotenv.Load()

	// Setup logging
	setupLogging()

	// Initialize database
	db, err := initDatabase()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize database")
	}
	defer db.Close()

	// Initialize repositories
	configRepo := repository.NewConfigRepository(db)
	if err := configRepo.CreateTables(); err != nil {
		log.Fatal().Err(err).Msg("Failed to create tables")
	}

	// Initialize services
	configService := service.NewConfigService(configRepo)
	if err := configService.InitDefaults(); err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize config defaults")
	}

	// Setup apps directory
	appsDir := getConfig(configService, "apps_dir", "./apps")
	if err := os.MkdirAll(appsDir, 0755); err != nil {
		log.Fatal().Err(err).Msg("Failed to create apps directory")
	}

	appService := service.NewAppService(appsDir)
	
	// Use WebSocket approach for real-time communication
	wsService := service.NewWebSocketService(configService, appService)
	wsService.Start()
	defer wsService.Stop()

	// Initialize handlers
	appHandler := handler.NewAppHandler(appService)
	configHandler := handler.NewConfigHandler(configService)

	// Setup Echo server
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// Public routes
	e.GET("/*", appHandler.ServeActiveApp)
	
	// API routes
	api := e.Group("/api")
	
	// App management routes
	api.POST("/apps/upload", appHandler.UploadApp)
	api.GET("/apps", appHandler.ListApps)
	api.PUT("/apps/:name/activate", appHandler.ActivateApp)
	api.DELETE("/apps/:name", appHandler.DeleteApp)
	api.GET("/apps/active", appHandler.GetActiveApp)
	api.GET("/events", appHandler.SSEHandler)
	
	// Config routes (protected)
	config := api.Group("/config")
	config.Use(configHandler.AuthMiddleware)
	config.GET("", configHandler.GetAll)
	config.GET("/:key", configHandler.Get)
	config.POST("", configHandler.Set)
	config.PUT("", configHandler.Set)
	config.DELETE("/:key", configHandler.Delete)

	// Start server
	port := getConfig(configService, "server_port", "6001")
	host := getConfig(configService, "server_host", "0.0.0.0")

	log.Info().Str("address", host+":"+port).Msg("Starting display server")
	if err := e.Start(host + ":" + port); err != nil {
		log.Fatal().Err(err).Msg("Failed to start server")
	}
}

func setupLogging() {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	logLevel := os.Getenv("LOG_LEVEL")
	switch logLevel {
	case "debug":
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	case "warn":
		zerolog.SetGlobalLevel(zerolog.WarnLevel)
	case "error":
		zerolog.SetGlobalLevel(zerolog.ErrorLevel)
	default:
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
	}
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
}

func initDatabase() (*sql.DB, error) {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./display.db"
	}
	
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}
	
	// Test connection
	if err := db.Ping(); err != nil {
		return nil, err
	}
	
	return db, nil
}

func getConfig(configService *service.ConfigService, key, defaultValue string) string {
	value, err := configService.Get(key)
	if err != nil || value == "" {
		return defaultValue
	}
	return value
}