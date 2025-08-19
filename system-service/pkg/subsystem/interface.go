package subsystem

import (
	"github.com/labstack/echo/v4"
)

type Subsystem interface {
	// GetNamespace returns the namespace for this subsystem (e.g., "sys.network.wifi")
	GetNamespace() string
	
	// GetVersion returns the API version for this subsystem (e.g., "v1.0")
	GetVersion() string
	
	// GetDisplayName returns a human-readable name for this subsystem
	GetDisplayName() string
	
	// RegisterRoutes registers all routes for this subsystem
	// Routes will be automatically prefixed with /api/{namespace}/{version}/
	RegisterRoutes(group *echo.Group)
	
	// Initialize performs any necessary initialization for the subsystem
	Initialize() error
	
	// Shutdown performs cleanup when the subsystem is shutting down
	Shutdown() error
	
	// GetCapabilities returns the capabilities of this subsystem
	GetCapabilities() Capabilities
	
	// GetEndpoints returns documentation for all endpoints in this subsystem
	GetEndpoints() []EndpointInfo
}

type Capabilities struct {
	Enabled     bool              `json:"enabled"`
	Platform    string            `json:"platform"`
	Provider    string            `json:"provider"`
	Features    []string          `json:"features"`
	Description string            `json:"description"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

type EndpointInfo struct {
	Method      string                 `json:"method"`
	Path        string                 `json:"path"`
	Description string                 `json:"description"`
	Parameters  []ParameterInfo        `json:"parameters,omitempty"`
	Request     interface{}            `json:"request,omitempty"`
	Response    interface{}            `json:"response,omitempty"`
	Example     interface{}            `json:"example,omitempty"`
}

type ParameterInfo struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Location    string `json:"location"` // query, path, header, body
	Required    bool   `json:"required"`
	Description string `json:"description"`
}