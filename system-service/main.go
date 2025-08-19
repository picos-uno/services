package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/picos-uno/system-service/pkg/logger"
	"github.com/picos-uno/system-service/pkg/registry"
	"github.com/picos-uno/system-service/subsystems/logs"
	"github.com/picos-uno/system-service/subsystems/network/ethernet"
	"github.com/picos-uno/system-service/subsystems/network/wifi"
	sysOS "github.com/picos-uno/system-service/subsystems/os"
)

var systemLogger *logger.Logger

func main() {
	var port string
	var dataDir string
	flag.StringVar(&port, "port", "8090", "Port to run the server on")
	flag.StringVar(&dataDir, "data", "./data", "Data directory for database files")
	flag.Parse()

	// Create data directory if it doesn't exist
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		log.Fatalf("Failed to create data directory: %v", err)
	}

	// Initialize logger
	dbPath := filepath.Join(dataDir, "system.db")
	var err error
	systemLogger, err = logger.NewLogger(dbPath)
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer systemLogger.Close()

	// Log system startup
	systemLogger.System("startup", "main", "System Service starting", map[string]interface{}{
		"port":         port,
		"data_dir":     dataDir,
		"os":           runtime.GOOS,
		"architecture": runtime.GOARCH,
		"go_version":   runtime.Version(),
		"cpu_cores":    runtime.NumCPU(),
	})

	// Create Echo instance
	e := echo.New()
	e.HideBanner = true

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())
	e.Use(loggingMiddleware)

	// Create subsystem registry
	reg := registry.NewRegistry()

	// Register subsystems
	if err := registerSubsystems(reg); err != nil {
		systemLogger.Error("startup", "main", "Failed to register subsystems", map[string]interface{}{
			"error": err.Error(),
		})
		log.Fatalf("Failed to register subsystems: %v", err)
	}

	// Register all subsystem routes
	reg.RegisterRoutes(e)

	// Add system-level endpoints
	e.GET("/health", handleHealth)
	e.GET("/subsystems", handleListSubsystems(reg))
	e.GET("/info", handleSystemInfo(reg))

	// Start server
	go func() {
		addr := fmt.Sprintf(":%s", port)
		log.Printf("Starting System Service on port %s", port)
		log.Printf("Platform: %s/%s", runtime.GOOS, runtime.GOARCH)
		log.Printf("Data directory: %s", dataDir)
		log.Printf("Available endpoints:")
		log.Printf("  GET  /health                     - Health check")
		log.Printf("  GET  /api                        - API discovery root")
		log.Printf("  GET  /subsystems                 - List all subsystems")
		log.Printf("  GET  /info                       - System information")
		
		// List subsystem routes
		for _, sub := range reg.ListSubsystems() {
			namespacePath := strings.ReplaceAll(sub.Namespace, ".", "/")
			log.Printf("Subsystem: %s (%s)", sub.DisplayName, sub.Namespace)
			log.Printf("  Base path: /api/%s/%s/", namespacePath, sub.Version)
		}

		systemLogger.System("startup", "main", "System Service started successfully", map[string]interface{}{
			"port":            port,
			"subsystem_count": len(reg.ListSubsystems()),
		})
		
		if err := e.Start(addr); err != nil && err != http.ErrServerClosed {
			systemLogger.Error("server", "main", "Server failed to start", map[string]interface{}{
				"error": err.Error(),
			})
			log.Fatal("Server failed to start:", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	// Graceful shutdown
	systemLogger.System("shutdown", "main", "Shutting down server", nil)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	
	log.Println("Shutting down server...")
	if err := e.Shutdown(ctx); err != nil {
		systemLogger.Error("shutdown", "main", "Error during server shutdown", map[string]interface{}{
			"error": err.Error(),
		})
		log.Fatal(err)
	}
	
	// Shutdown subsystems
	if err := reg.Shutdown(); err != nil {
		systemLogger.Error("shutdown", "main", "Error during subsystem shutdown", map[string]interface{}{
			"error": err.Error(),
		})
		log.Printf("Error during subsystem shutdown: %v", err)
	}
	
	systemLogger.System("shutdown", "main", "Server exited cleanly", nil)
	log.Println("Server exited")
}

func registerSubsystems(reg *registry.Registry) error {
	// Register OS subsystem (always available)
	osSub, err := sysOS.NewOSSubsystem()
	if err != nil {
		systemLogger.Warning("subsystem", "register", "OS subsystem initialization failed", map[string]interface{}{
			"error": err.Error(),
		})
	} else {
		if err := reg.Register(osSub); err != nil {
			return fmt.Errorf("failed to register OS subsystem: %w", err)
		}
		systemLogger.Info("subsystem", "register", "Registered OS subsystem", map[string]interface{}{
			"namespace": osSub.GetNamespace(),
			"platform":  runtime.GOOS,
		})
		log.Println("Registered OS subsystem")
	}

	// Register Logs subsystem (always available)
	logsSub := logs.NewLogsSubsystem(systemLogger)
	if err := reg.Register(logsSub); err != nil {
		return fmt.Errorf("failed to register Logs subsystem: %w", err)
	}
	systemLogger.Info("subsystem", "register", "Registered Logs subsystem", map[string]interface{}{
		"namespace": logsSub.GetNamespace(),
	})
	log.Println("Registered Logs subsystem")

	// Register WiFi subsystem (platform-dependent)
	wifiSub, err := wifi.NewWiFiSubsystem()
	if err != nil {
		systemLogger.Warning("subsystem", "register", fmt.Sprintf("WiFi subsystem not available: %v", err), map[string]interface{}{
			"error":    err.Error(),
			"platform": runtime.GOOS,
		})
		log.Printf("Warning: WiFi subsystem not available: %v", err)
	} else {
		if err := reg.Register(wifiSub); err != nil {
			return fmt.Errorf("failed to register WiFi subsystem: %w", err)
		}
		systemLogger.Info("subsystem", "register", "Registered WiFi subsystem", map[string]interface{}{
			"namespace": wifiSub.GetNamespace(),
			"platform":  runtime.GOOS,
		})
		log.Println("Registered WiFi subsystem")
	}

	// Register Ethernet subsystem (mock implementation for now)
	ethernetSub := ethernet.NewEthernetSubsystem()
	if err := reg.Register(ethernetSub); err != nil {
		return fmt.Errorf("failed to register Ethernet subsystem: %w", err)
	}
	systemLogger.Info("subsystem", "register", "Registered Ethernet subsystem", map[string]interface{}{
		"namespace": ethernetSub.GetNamespace(),
		"platform":  "mock",
	})
	log.Println("Registered Ethernet subsystem")

	// Future subsystems can be registered here
	// Examples:
	// - Bluetooth subsystem (sys.network.bluetooth)
	// - Display subsystem (sys.display)
	// - Audio subsystem (sys.audio)
	// - Power management (sys.power)
	// - Storage subsystem (sys.storage)
	// - Process management (sys.process)
	// - Service management (sys.service)
	
	return nil
}

func loggingMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		start := time.Now()
		
		// Process request
		err := next(c)
		
		// Log request
		duration := time.Since(start)
		systemLogger.Debug("http", "middleware", "HTTP request", map[string]interface{}{
			"method":   c.Request().Method,
			"path":     c.Request().URL.Path,
			"status":   c.Response().Status,
			"duration": duration.String(),
			"ip":       c.RealIP(),
		})
		
		return err
	}
}

func handleHealth(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]any{
		"status": "healthy",
		"time":   time.Now().Unix(),
	})
}

func handleListSubsystems(reg *registry.Registry) echo.HandlerFunc {
	return func(c echo.Context) error {
		subsystems := reg.ListSubsystems()
		return c.JSON(http.StatusOK, map[string]any{
			"success":    true,
			"subsystems": subsystems,
		})
	}
}

func handleSystemInfo(reg *registry.Registry) echo.HandlerFunc {
	return func(c echo.Context) error {
		subsystems := reg.ListSubsystems()
		return c.JSON(http.StatusOK, map[string]any{
			"success": true,
			"data": map[string]any{
				"service":           "picos-uno-system-service",
				"version":           "1.0.0",
				"platform":          runtime.GOOS,
				"architecture":      runtime.GOARCH,
				"go_version":        runtime.Version(),
				"subsystems_count":  len(subsystems),
				"subsystems_loaded": subsystems,
			},
		})
	}
}

