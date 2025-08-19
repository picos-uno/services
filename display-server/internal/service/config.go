package service

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"strings"

	"github.com/picos/display-server/internal/models"
	"github.com/picos/display-server/internal/repository"
)

type ConfigService struct {
	repo *repository.ConfigRepository
}

func NewConfigService(repo *repository.ConfigRepository) *ConfigService {
	return &ConfigService{repo: repo}
}

// InitDefaults initializes default configuration from environment
func (s *ConfigService) InitDefaults() error {
	// Generate API key if not set
	apiKey := os.Getenv("API_KEY")
	if apiKey == "" {
		apiKey = generateAPIKey()
	}

	defaults := map[string]string{
		"api_key":              apiKey,
		"remote_endpoint":      os.Getenv("REMOTE_ENDPOINT"),
		"remote_check_interval": getEnvOrDefault("REMOTE_CHECK_INTERVAL", "30"),
		"auto_reload":          getEnvOrDefault("AUTO_RELOAD", "true"),
		"server_port":          getEnvOrDefault("SERVER_PORT", "6001"),
		"server_host":          getEnvOrDefault("SERVER_HOST", "0.0.0.0"),
		"log_level":            getEnvOrDefault("LOG_LEVEL", "info"),
	}

	return s.repo.InitDefaults(defaults)
}

func (s *ConfigService) Get(key string) (string, error) {
	// First check database
	value, err := s.repo.Get(key)
	if err != nil {
		return "", err
	}
	if value != "" {
		return value, nil
	}
	
	// Fallback to environment
	return os.Getenv(strings.ToUpper(key)), nil
}

func (s *ConfigService) Set(key, value string) error {
	return s.repo.Set(key, value)
}

func (s *ConfigService) GetAll() ([]models.Config, error) {
	return s.repo.GetAll()
}

func (s *ConfigService) Delete(key string) error {
	return s.repo.Delete(key)
}

func (s *ConfigService) ValidateAPIKey(key string) (bool, error) {
	storedKey, err := s.Get("api_key")
	if err != nil {
		return false, err
	}
	return storedKey == key, nil
}

func generateAPIKey() string {
	bytes := make([]byte, 32)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}