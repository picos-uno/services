package models

import (
	"time"
)

// App represents a display app
type App struct {
	Name     string    `json:"name"`
	Path     string    `json:"path,omitempty"`
	Active   bool      `json:"active"`
	Modified time.Time `json:"modified,omitempty"`
}

// Config represents a configuration item
type Config struct {
	ID        int       `json:"id"`
	Key       string    `json:"key"`
	Value     string    `json:"value"`
	UpdatedAt time.Time `json:"updated_at"`
}

// RemoteCommand represents a command from remote endpoint
type RemoteCommand struct {
	Type    string `json:"type"`    // "switch" or "upload"
	Name    string `json:"name"`    // app name
	URL     string `json:"url,omitempty"` // for upload type
	APIKey  string `json:"api_key"` // for authentication
}

// ConfigUpdate represents a configuration update request
type ConfigUpdate struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}