package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/picos/display-server/internal/models"
	"github.com/picos/display-server/internal/service"
)

type ConfigHandler struct {
	configService *service.ConfigService
}

func NewConfigHandler(configService *service.ConfigService) *ConfigHandler {
	return &ConfigHandler{configService: configService}
}

// AuthMiddleware validates API key
func (h *ConfigHandler) AuthMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		apiKey := c.Request().Header.Get("Authorization")
		if apiKey == "" {
			apiKey = c.Request().Header.Get("X-API-Key")
		}
		
		// Remove "Bearer " prefix if present
		if len(apiKey) > 7 && apiKey[:7] == "Bearer " {
			apiKey = apiKey[7:]
		}
		
		if apiKey == "" {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "API key required"})
		}
		
		valid, err := h.configService.ValidateAPIKey(apiKey)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to validate API key"})
		}
		
		if !valid {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Invalid API key"})
		}
		
		return next(c)
	}
}

func (h *ConfigHandler) GetAll(c echo.Context) error {
	configs, err := h.configService.GetAll()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	
	// Don't expose the API key
	filtered := make([]models.Config, 0)
	for _, config := range configs {
		if config.Key != "api_key" {
			filtered = append(filtered, config)
		}
	}
	
	return c.JSON(http.StatusOK, filtered)
}

func (h *ConfigHandler) Get(c echo.Context) error {
	key := c.Param("key")
	if key == "api_key" {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "API key cannot be retrieved"})
	}
	
	value, err := h.configService.Get(key)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	
	if value == "" {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Configuration not found"})
	}
	
	return c.JSON(http.StatusOK, map[string]string{"key": key, "value": value})
}

func (h *ConfigHandler) Set(c echo.Context) error {
	var update models.ConfigUpdate
	if err := c.Bind(&update); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}
	
	if update.Key == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Key is required"})
	}
	
	if err := h.configService.Set(update.Key, update.Value); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	
	return c.JSON(http.StatusOK, map[string]string{
		"message": "Configuration updated",
		"key":     update.Key,
	})
}

func (h *ConfigHandler) Delete(c echo.Context) error {
	key := c.Param("key")
	if key == "api_key" {
		return c.JSON(http.StatusForbidden, map[string]string{"error": "API key cannot be deleted"})
	}
	
	if err := h.configService.Delete(key); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	
	return c.JSON(http.StatusOK, map[string]string{
		"message": "Configuration deleted",
		"key":     key,
	})
}