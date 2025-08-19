package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/gorilla/websocket"
	"github.com/picos/display-server/internal/models"
	"github.com/rs/zerolog/log"
)

type WebSocketClient struct {
	configService  *ConfigService
	appService     *AppService
	conn           *websocket.Conn
	ctx            context.Context
	cancel         context.CancelFunc
	clientID       int
	reconnectDelay time.Duration
}

func NewWebSocketClient(configService *ConfigService, appService *AppService) *WebSocketClient {
	ctx, cancel := context.WithCancel(context.Background())
	return &WebSocketClient{
		configService:  configService,
		appService:     appService,
		ctx:            ctx,
		cancel:         cancel,
		reconnectDelay: 5 * time.Second,
	}
}

func (c *WebSocketClient) Start() {
	go c.maintainConnection()
}

func (c *WebSocketClient) Stop() {
	c.cancel()
	if c.conn != nil {
		c.conn.Close()
	}
}

func (c *WebSocketClient) maintainConnection() {
	for {
		select {
		case <-c.ctx.Done():
			log.Info().Msg("WebSocket client stopped")
			return
		default:
			if err := c.connect(); err != nil {
				log.Error().Err(err).Msg("Failed to connect to management server")
				time.Sleep(c.reconnectDelay)
				continue
			}

			// Connection established, handle messages
			c.handleMessages()

			// Connection lost, wait before reconnecting
			log.Warn().Msg("WebSocket connection lost, reconnecting...")
			time.Sleep(c.reconnectDelay)
		}
	}
}

func (c *WebSocketClient) connect() error {
	// Get management server URL from environment
	wsURL := os.Getenv("MANAGEMENT_SERVER_URL")
	if wsURL == "" {
		// Build from host and port
		host := os.Getenv("MANAGEMENT_SERVER_HOST")
		port := os.Getenv("MANAGEMENT_SERVER_PORT")
		if host == "" {
			host = "localhost"
		}
		if port == "" {
			port = "8888"
		}
		wsURL = fmt.Sprintf("ws://%s:%s/api/ws", host, port)
	}

	// Get API key
	apiKey := os.Getenv("API_KEY")
	if apiKey == "" {
		apiKey, _ = c.configService.Get("api_key")
	}
	if apiKey == "" {
		return fmt.Errorf("no API key configured")
	}

	// Parse URL and add API key
	u, err := url.Parse(wsURL)
	if err != nil {
		return fmt.Errorf("invalid WebSocket URL: %w", err)
	}
	q := u.Query()
	q.Set("api_key", apiKey)
	u.RawQuery = q.Encode()

	// Connect to WebSocket
	log.Info().Str("url", u.String()).Msg("Connecting to management server")
	
	dialer := websocket.DefaultDialer
	dialer.HandshakeTimeout = 10 * time.Second
	
	conn, _, err := dialer.Dial(u.String(), nil)
	if err != nil {
		return fmt.Errorf("WebSocket dial failed: %w", err)
	}

	c.conn = conn
	log.Info().Msg("Connected to management server via WebSocket")

	// Send initial status
	c.sendStatus()

	return nil
}

func (c *WebSocketClient) handleMessages() {
	defer func() {
		if c.conn != nil {
			c.conn.Close()
			c.conn = nil
		}
	}()

	// Setup ping/pong to keep connection alive
	c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	// Start ping and status update ticker
	pingTicker := time.NewTicker(30 * time.Second)
	statusTicker := time.NewTicker(10 * time.Second) // Send status every 10 seconds
	defer pingTicker.Stop()
	defer statusTicker.Stop()

	go func() {
		for {
			select {
			case <-pingTicker.C:
				if c.conn != nil {
					if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
						log.Error().Err(err).Msg("Failed to send ping")
						return
					}
				}
			case <-statusTicker.C:
				// Send periodic status updates
				c.sendStatus()
			case <-c.ctx.Done():
				return
			}
		}
	}()

	// Read messages
	for {
		select {
		case <-c.ctx.Done():
			return
		default:
			_, message, err := c.conn.ReadMessage()
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					log.Error().Err(err).Msg("WebSocket read error")
				}
				return
			}

			// Parse WebSocket message wrapper
			var wsMessage struct {
				Type    string          `json:"type"`
				Payload json.RawMessage `json:"payload"`
			}
			if err := json.Unmarshal(message, &wsMessage); err != nil {
				log.Error().Err(err).Bytes("message", message).Msg("Failed to parse WebSocket message")
				continue
			}

			// Handle based on message type
			switch wsMessage.Type {
			case "command":
				// Parse the actual command from payload
				var command models.RemoteCommand
				if err := json.Unmarshal(wsMessage.Payload, &command); err != nil {
					log.Error().Err(err).Msg("Failed to parse command payload")
					continue
				}
				// Handle command
				go c.handleCommand(command)
			default:
				log.Warn().Str("type", wsMessage.Type).Msg("Unknown WebSocket message type")
			}
		}
	}
}

func (c *WebSocketClient) handleCommand(command models.RemoteCommand) {
	log.Info().
		Str("type", command.Type).
		Str("name", command.Name).
		Msg("Received command from management server")

	switch command.Type {
	case "download":
		c.handleDownloadCommand(command)
	case "switch":
		c.handleSwitchCommand(command)
	default:
		log.Warn().Str("type", command.Type).Msg("Unknown command type")
	}
}

func (c *WebSocketClient) handleDownloadCommand(command models.RemoteCommand) {
	if command.URL == "" {
		log.Error().Msg("Download command missing URL")
		c.sendDownloadComplete(command.Name, false, "missing URL")
		return
	}

	log.Info().
		Str("app", command.Name).
		Str("url", command.URL).
		Msg("Downloading app from management server")

	// Download the ZIP file
	err := c.downloadPage(command.Name, command.URL)
	if err != nil {
		log.Error().Err(err).Msg("Failed to download app")
		c.sendDownloadComplete(command.Name, false, err.Error())
		return
	}

	// Extract and validate the app
	if err := c.appService.ValidateAndExtractApp(command.Name); err != nil {
		log.Error().Err(err).Msg("Failed to validate/extract app")
		c.sendDownloadComplete(command.Name, false, err.Error())
		return
	}

	log.Info().Str("app", command.Name).Msg("App downloaded successfully")
	c.sendDownloadComplete(command.Name, true, "")
}

func (c *WebSocketClient) handleSwitchCommand(command models.RemoteCommand) {
	log.Info().Str("app", command.Name).Msg("Switching to app")
	
	if err := c.appService.ActivateApp(command.Name); err != nil {
		log.Error().Err(err).Msg("Failed to switch app")
		return
	}

	// Update status
	c.sendStatus()
}

func (c *WebSocketClient) downloadPage(name, downloadURL string) error {
	// Create apps directory if it doesn't exist
	appsDir, _ := c.configService.Get("apps_dir")
	if appsDir == "" {
		appsDir = "./apps"
	}
	
	if err := os.MkdirAll(appsDir, 0755); err != nil {
		return fmt.Errorf("failed to create apps directory: %w", err)
	}

	// Download file
	resp, err := http.Get(downloadURL)
	if err != nil {
		return fmt.Errorf("failed to download: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed with status: %d", resp.StatusCode)
	}

	// Save to file
	zipPath := filepath.Join(appsDir, name+".zip")
	file, err := os.Create(zipPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	_, err = io.Copy(file, resp.Body)
	if err != nil {
		os.Remove(zipPath)
		return fmt.Errorf("failed to save file: %w", err)
	}

	return nil
}

func (c *WebSocketClient) sendDownloadComplete(pageName string, success bool, errorMsg string) {
	if c.conn == nil {
		return
	}

	// Get client ID from environment or config
	clientIDStr := os.Getenv("CLIENT_ID")
	if clientIDStr == "" {
		// For now, use a placeholder
		clientIDStr = "1"
	}

	// Create the payload
	payload := map[string]interface{}{
		"app_name":  pageName,
		"success":   success,
		"client_id": clientIDStr,
		"error":     errorMsg,
	}

	// Wrap in WebSocket message format
	message := map[string]interface{}{
		"type":    "download_complete",
		"payload": payload,
	}

	data, err := json.Marshal(message)
	if err != nil {
		log.Error().Err(err).Msg("Failed to marshal download complete message")
		return
	}

	if err := c.conn.WriteMessage(websocket.TextMessage, data); err != nil {
		log.Error().Err(err).Msg("Failed to send download complete message")
	} else {
		log.Info().Str("app", pageName).Bool("success", success).Msg("Sent download complete notification")
	}
}

func (c *WebSocketClient) sendStatus() {
	if c.conn == nil {
		return
	}

	// Get current active app
	activeApp, _ := c.appService.GetActiveApp()
	
	// Get client ID
	clientIDStr := os.Getenv("CLIENT_ID")
	if clientIDStr == "" {
		clientIDStr = "0"
	}

	// Create the payload
	var currentAppName string
	if activeApp != nil {
		currentAppName = activeApp.Name
	}

	payload := map[string]interface{}{
		"client_id":    clientIDStr,
		"current_app":  currentAppName,
		"status":       "ready",
	}

	// Wrap in WebSocket message format
	message := map[string]interface{}{
		"type":    "status",
		"payload": payload,
	}

	data, err := json.Marshal(message)
	if err != nil {
		log.Error().Err(err).Msg("Failed to marshal status message")
		return
	}

	if err := c.conn.WriteMessage(websocket.TextMessage, data); err != nil {
		log.Error().Err(err).Msg("Failed to send status message")
	}
}