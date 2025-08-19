package ethernet

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/picos-uno/system-service/pkg/subsystem"
)

type EthernetSubsystem struct{}

func NewEthernetSubsystem() *EthernetSubsystem {
	return &EthernetSubsystem{}
}

func (e *EthernetSubsystem) GetNamespace() string {
	return "sys.network.ethernet"
}

func (e *EthernetSubsystem) GetVersion() string {
	return "v1.0"
}

func (e *EthernetSubsystem) GetDisplayName() string {
	return "Ethernet Network Management"
}

func (e *EthernetSubsystem) Initialize() error {
	return nil
}

func (e *EthernetSubsystem) Shutdown() error {
	return nil
}

func (e *EthernetSubsystem) GetCapabilities() subsystem.Capabilities {
	return subsystem.Capabilities{
		Enabled:     true,
		Platform:    "all",
		Provider:    "mock",
		Features:    []string{"status", "configure"},
		Description: "Ethernet network configuration and management",
		Metadata: map[string]string{
			"namespace": e.GetNamespace(),
			"version":   e.GetVersion(),
		},
	}
}

func (e *EthernetSubsystem) RegisterRoutes(group *echo.Group) {
	// Routes will be: /api/sys/network/ethernet/v1.0/status, etc.
	group.GET("/status", e.handleStatus)
	group.GET("/interfaces", e.handleListInterfaces)
	group.GET("/capabilities", e.handleCapabilities)
}

type Response struct {
	Success bool   `json:"success"`
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
}

func (e *EthernetSubsystem) handleStatus(c echo.Context) error {
	return c.JSON(http.StatusOK, Response{
		Success: true,
		Data: map[string]any{
			"connected": true,
			"interface": "en0",
			"ip":        "192.168.1.100",
			"mac":       "aa:bb:cc:dd:ee:ff",
			"speed":     "1000baseT",
		},
	})
}

func (e *EthernetSubsystem) handleListInterfaces(c echo.Context) error {
	return c.JSON(http.StatusOK, Response{
		Success: true,
		Data: []map[string]any{
			{
				"name":   "en0",
				"status": "active",
				"type":   "Ethernet",
			},
			{
				"name":   "en1",
				"status": "inactive",
				"type":   "Ethernet",
			},
		},
	})
}

func (e *EthernetSubsystem) handleCapabilities(c echo.Context) error {
	caps := e.GetCapabilities()
	return c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    caps,
	})
}

func (e *EthernetSubsystem) GetEndpoints() []subsystem.EndpointInfo {
	return []subsystem.EndpointInfo{
		{
			Method:      "GET",
			Path:        "status",
			Description: "Get current Ethernet connection status",
			Response: map[string]string{
				"type": "object",
				"description": "Connection status including IP, MAC, speed",
			},
		},
		{
			Method:      "GET",
			Path:        "interfaces",
			Description: "List all Ethernet interfaces",
			Response: map[string]string{
				"type": "array",
				"description": "List of available Ethernet interfaces",
			},
		},
		{
			Method:      "GET",
			Path:        "capabilities",
			Description: "Get Ethernet subsystem capabilities",
			Response: map[string]string{
				"type": "object",
				"description": "Subsystem capabilities and features",
			},
		},
	}
}