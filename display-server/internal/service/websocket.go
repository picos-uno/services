package service

import (
	"net/url"
	"time"

	"github.com/gorilla/websocket"
	"github.com/rs/zerolog/log"
)

type WebSocketService struct {
	configService *ConfigService
	appService    *AppService
	conn          *websocket.Conn
	connected     bool
}

type CommandMessage struct {
	Type   string `json:"type"`   // "switch" or "upload"
	Name   string `json:"name"`   // app name
	URL    string `json:"url,omitempty"` // for upload type
	APIKey string `json:"api_key"`
}

type StatusMessage struct {
	Type        string `json:"type"`        // "status"
	CurrentApp  string `json:"current_app"`
	Status      string `json:"status"`      // "ready", "downloading", "error"
	APIKey      string `json:"api_key"`
}

func NewWebSocketService(configService *ConfigService, appService *AppService) *WebSocketService {
	return &WebSocketService{
		configService: configService,
		appService:    appService,
		connected:     false,
	}
}

func (s *WebSocketService) Start() {
	go s.connectAndListen()
}

func (s *WebSocketService) Stop() {
	if s.conn != nil {
		s.conn.Close()
	}
}

func (s *WebSocketService) connectAndListen() {
	// Check if remote endpoint is configured before attempting to connect
	endpoint, err := s.configService.Get("remote_endpoint")
	if err != nil || endpoint == "" {
		log.Info().Msg("No remote endpoint configured, running in standalone mode")
		return
	}

	// Connection retry with exponential backoff
	retryDelay := 5 * time.Second
	maxRetryDelay := 60 * time.Second
	connectionAttempts := 0

	for {
		if err := s.connect(); err != nil {
			connectionAttempts++
			if connectionAttempts == 1 {
				log.Info().Err(err).Msg("Cannot reach management server, continuing in offline mode")
			} else {
				log.Debug().Err(err).Int("attempts", connectionAttempts).Msg("Management server still unreachable")
			}
			
			// Exponential backoff with max limit
			time.Sleep(retryDelay)
			retryDelay = retryDelay * 2
			if retryDelay > maxRetryDelay {
				retryDelay = maxRetryDelay
			}
			continue
		}

		// Connection successful - reset retry delay and counter
		retryDelay = 5 * time.Second
		connectionAttempts = 0
		s.connected = true
		log.Info().Msg("Connected to management server via WebSocket")

		// Send initial status
		s.sendStatus()

		// Listen for messages
		for {
			var cmd CommandMessage
			err := s.conn.ReadJSON(&cmd)
			if err != nil {
				log.Debug().Err(err).Msg("WebSocket connection lost, will reconnect")
				s.connected = false
				break
			}

			if err := s.executeCommand(cmd); err != nil {
				log.Error().Err(err).Str("type", cmd.Type).Str("name", cmd.Name).Msg("Failed to execute command")
			}
		}

		s.conn.Close()
		time.Sleep(2 * time.Second) // Brief pause before reconnecting
	}
}

func (s *WebSocketService) connect() error {
	endpoint, err := s.configService.Get("remote_endpoint")
	if err != nil || endpoint == "" {
		return err
	}

	// Convert HTTP endpoint to WebSocket endpoint
	u, err := url.Parse(endpoint)
	if err != nil {
		return err
	}

	if u.Scheme == "http" {
		u.Scheme = "ws"
	} else if u.Scheme == "https" {
		u.Scheme = "wss"
	}

	// Change path from /api/display-commands to /api/ws
	u.Path = "/api/ws"

	// Add API key as query parameter
	apiKey, err := s.configService.Get("api_key")
	if err != nil {
		return err
	}

	q := u.Query()
	q.Set("api_key", apiKey)
	u.RawQuery = q.Encode()

	conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		return err
	}

	s.conn = conn
	return nil
}

func (s *WebSocketService) sendStatus() {
	if !s.connected || s.conn == nil {
		return
	}

	activeApp, _ := s.appService.GetActiveApp()
	currentPageName := ""
	if activeApp != nil {
		currentPageName = activeApp.Name
	}

	apiKey, _ := s.configService.Get("api_key")

	status := StatusMessage{
		Type:        "status",
		CurrentApp:  currentPageName,
		Status:      "ready",
		APIKey:      apiKey,
	}

	if err := s.conn.WriteJSON(status); err != nil {
		log.Error().Err(err).Msg("Failed to send status update")
	}
}

func (s *WebSocketService) executeCommand(command CommandMessage) error {
	// Validate API key
	apiKey, err := s.configService.Get("api_key")
	if err != nil || command.APIKey != apiKey {
		log.Warn().Msg("Invalid API key in WebSocket command")
		return nil
	}

	switch command.Type {
	case "switch":
		err = s.appService.ActivateApp(command.Name)
		if err == nil {
			log.Info().Str("page", command.Name).Msg("Switched to page via WebSocket")
			s.sendStatus() // Send updated status
		}
		return err
	case "upload":
		if command.URL == "" {
			return nil
		}
		err = s.appService.DownloadAndUploadApp(command.Name, command.URL)
		if err == nil {
			log.Info().Str("page", command.Name).Msg("Downloaded page via WebSocket")
			s.sendStatus() // Send updated status
		}
		return err
	default:
		log.Warn().Str("type", command.Type).Msg("Unknown WebSocket command type")
		return nil
	}
}