package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/picos/display-server/internal/models"
	"github.com/rs/zerolog/log"
)

type RemoteService struct {
	configService *ConfigService
	appService    *AppService
	ctx           context.Context
	cancel        context.CancelFunc
}

func NewRemoteService(configService *ConfigService, appService *AppService) *RemoteService {
	ctx, cancel := context.WithCancel(context.Background())
	return &RemoteService{
		configService: configService,
		appService:    appService,
		ctx:           ctx,
		cancel:        cancel,
	}
}

// Start begins the remote endpoint polling
func (s *RemoteService) Start() {
	go s.pollRemoteEndpoint()
}

// Stop stops the remote endpoint polling
func (s *RemoteService) Stop() {
	s.cancel()
}

func (s *RemoteService) pollRemoteEndpoint() {
	log.Info().Msg("Starting remote endpoint polling")

	for {
		select {
		case <-s.ctx.Done():
			log.Info().Msg("Remote endpoint polling stopped")
			return
		default:
			s.checkRemoteEndpoint()
			
			// Get interval from config
			intervalStr, _ := s.configService.Get("remote_check_interval")
			interval, err := strconv.Atoi(intervalStr)
			if err != nil || interval < 1 {
				interval = 30 // default 30 seconds
			}
			
			select {
			case <-s.ctx.Done():
				return
			case <-time.After(time.Duration(interval) * time.Second):
			}
		}
	}
}

func (s *RemoteService) checkRemoteEndpoint() {
	endpoint, err := s.configService.Get("remote_endpoint")
	if err != nil || endpoint == "" {
		return // No remote endpoint configured
	}

	apiKey, err := s.configService.Get("api_key")
	if err != nil {
		log.Error().Err(err).Msg("Failed to get API key")
		return
	}

	// Get current active app to send as status
	activeApp, _ := s.appService.GetActiveApp()
	currentAppName := ""
	if activeApp != nil {
		currentAppName = activeApp.Name
	}

	// Add query parameters for status reporting
	req, err := http.NewRequestWithContext(s.ctx, "GET", endpoint, nil)
	if err != nil {
		log.Error().Err(err).Msg("Failed to create remote request")
		return
	}
	
	// Add status info as query parameters
	q := req.URL.Query()
	q.Set("current_app", currentAppName)
	q.Set("status", "ready")
	req.URL.RawQuery = q.Encode()
	
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("User-Agent", "DisplayServer/1.0")

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		log.Debug().Err(err).Msg("Failed to check remote endpoint")
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNoContent {
		// No commands available
		return
	}

	if resp.StatusCode != http.StatusOK {
		log.Warn().Int("status", resp.StatusCode).Msg("Remote endpoint returned error")
		return
	}

	var command models.RemoteCommand
	if err := json.NewDecoder(resp.Body).Decode(&command); err != nil {
		log.Error().Err(err).Msg("Failed to decode remote command")
		return
	}

	// Validate API key in command
	if command.APIKey != apiKey {
		log.Warn().Msg("Invalid API key in remote command")
		return
	}

	// Execute command
	if err := s.executeCommand(command); err != nil {
		log.Error().Err(err).Str("type", command.Type).Str("name", command.Name).Msg("Failed to execute remote command")
	} else {
		log.Info().Str("type", command.Type).Str("name", command.Name).Msg("Executed remote command")
	}
}

func (s *RemoteService) executeCommand(command models.RemoteCommand) error {
	switch command.Type {
	case "switch":
		return s.appService.ActivateApp(command.Name)
	case "upload":
		if command.URL == "" {
			return fmt.Errorf("URL required for upload command")
		}
		return s.appService.DownloadAndUploadApp(command.Name, command.URL)
	default:
		return fmt.Errorf("unknown command type: %s", command.Type)
	}
}