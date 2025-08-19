package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Gateway GatewayConfig `yaml:"gateway"`
	Services []ServiceConfig `yaml:"services"`
	Static StaticConfig `yaml:"static"`
}

type GatewayConfig struct {
	Port int `yaml:"port"`
	CORS CORSConfig `yaml:"cors"`
}

type CORSConfig struct {
	Enabled bool `yaml:"enabled"`
	Origins []string `yaml:"origins"`
	Methods []string `yaml:"methods"`
	Headers []string `yaml:"headers"`
}

type ServiceConfig struct {
	Name string `yaml:"name"`
	Prefix string `yaml:"prefix"`
	Target string `yaml:"target"`
	StripPrefix bool `yaml:"strip_prefix"`
	Description string `yaml:"description"`
	Endpoints []string `yaml:"endpoints"`
}

type StaticConfig struct {
	Enabled bool `yaml:"enabled"`
	Path string `yaml:"path"`
	Directory string `yaml:"directory"`
	Index string `yaml:"index"`
	SPAMode bool `yaml:"spa_mode"`
}

func main() {
	var configPath string
	flag.StringVar(&configPath, "config", "config.yaml", "Path to configuration file")
	flag.Parse()

	// Load configuration
	config, err := loadConfig(configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Create Echo instance
	e := echo.New()
	e.HideBanner = true

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	
	// CORS
	if config.Gateway.CORS.Enabled {
		e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
			AllowOrigins: config.Gateway.CORS.Origins,
			AllowMethods: config.Gateway.CORS.Methods,
			AllowHeaders: config.Gateway.CORS.Headers,
		}))
	}

	// Health check
	e.GET("/health", handleHealth)
	
	// API Gateway info
	e.GET("/api/gateway/info", handleGatewayInfo(config))
	e.GET("/api/gateway/services", handleListServices(config))

	// Register service proxies
	for _, service := range config.Services {
		registerServiceProxy(e, service)
	}

	// Static file serving (for the shell UI)
	if config.Static.Enabled {
		if config.Static.SPAMode {
			// SPA mode: serve index.html for all non-API routes
			e.Use(middleware.StaticWithConfig(middleware.StaticConfig{
				Root: config.Static.Directory,
				Index: config.Static.Index,
				HTML5: true,
				Browse: false,
			}))
		} else {
			// Regular static file serving
			e.Static(config.Static.Path, config.Static.Directory)
		}
	}

	// Start server
	addr := fmt.Sprintf(":%d", config.Gateway.Port)
	log.Printf("Starting API Gateway on port %d", config.Gateway.Port)
	log.Printf("Services registered:")
	for _, service := range config.Services {
		log.Printf("  - %s: %s -> %s", service.Name, service.Prefix, service.Target)
	}
	
	if config.Static.Enabled {
		log.Printf("Static files: %s -> %s", config.Static.Path, config.Static.Directory)
	}

	if err := e.Start(addr); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}

func loadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// Set defaults
	if config.Gateway.Port == 0 {
		config.Gateway.Port = 8080
	}

	return &config, nil
}

func registerServiceProxy(e *echo.Echo, service ServiceConfig) {
	targetURL, err := url.Parse(service.Target)
	if err != nil {
		log.Printf("Failed to parse target URL for service %s: %v", service.Name, err)
		return
	}

	proxy := httputil.NewSingleHostReverseProxy(targetURL)
	
	// Customize the director to handle path rewriting
	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		
		// Handle path stripping if configured
		if service.StripPrefix && strings.HasPrefix(req.URL.Path, service.Prefix) {
			req.URL.Path = strings.TrimPrefix(req.URL.Path, service.Prefix)
			if !strings.HasPrefix(req.URL.Path, "/") {
				req.URL.Path = "/" + req.URL.Path
			}
		}
		
		// Update host header
		req.Host = targetURL.Host
		
		// Add service identification header
		req.Header.Set("X-Gateway-Service", service.Name)
	}

	// Modify response to preserve all headers including Content-Type
	proxy.ModifyResponse = func(resp *http.Response) error {
		// Ensure all response headers are passed through
		return nil
	}

	// Error handler
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		log.Printf("Proxy error for service %s: %v", service.Name, err)
		
		// Return a JSON error response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		fmt.Fprintf(w, `{"error": "Service unavailable: %s"}`, service.Name)
	}

	// Register the proxy for all paths under the prefix
	e.Any(service.Prefix+"/*", echo.WrapHandler(proxy))
	e.Any(service.Prefix, echo.WrapHandler(proxy))
}

func handleHealth(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]interface{}{
		"status": "healthy",
		"service": "api-gateway",
	})
}

func handleGatewayInfo(config *Config) echo.HandlerFunc {
	return func(c echo.Context) error {
		info := map[string]interface{}{
			"service": "picos-uno-api-gateway",
			"version": "1.0.0",
			"services_count": len(config.Services),
			"cors_enabled": config.Gateway.CORS.Enabled,
			"static_enabled": config.Static.Enabled,
		}

		services := []map[string]string{}
		for _, service := range config.Services {
			services = append(services, map[string]string{
				"name": service.Name,
				"prefix": service.Prefix,
				"target": service.Target,
				"description": service.Description,
			})
		}
		info["services"] = services

		return c.JSON(http.StatusOK, info)
	}
}

func handleListServices(config *Config) echo.HandlerFunc {
	return func(c echo.Context) error {
		services := []map[string]interface{}{}
		
		for _, service := range config.Services {
			// Try to check if service is healthy
			health := checkServiceHealth(service.Target)
			
			services = append(services, map[string]interface{}{
				"name": service.Name,
				"prefix": service.Prefix,
				"target": service.Target,
				"description": service.Description,
				"endpoints": service.Endpoints,
				"healthy": health,
			})
		}

		return c.JSON(http.StatusOK, map[string]interface{}{
			"success": true,
			"services": services,
		})
	}
}

func checkServiceHealth(target string) bool {
	healthURL := target + "/health"
	resp, err := http.Get(healthURL)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	
	return resp.StatusCode == http.StatusOK
}