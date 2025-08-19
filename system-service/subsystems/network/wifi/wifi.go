package wifi

import (
	"context"
	"fmt"
	"net/http"
	"runtime"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/picos-uno/system-service/pkg/subsystem"
	"github.com/picos-uno/system-service/providers/macos"
)

type WiFiSubsystem struct {
	manager Manager
}

type Manager interface {
	Scan(ctx context.Context) ([]macos.Network, error)
	GetCurrentConnection(ctx context.Context) (*macos.ConnectionInfo, error)
	Connect(ctx context.Context, ssid, password string) error
	Disconnect(ctx context.Context) error
	GetCapabilities() macos.Capabilities
}

func NewWiFiSubsystem() (*WiFiSubsystem, error) {
	var manager Manager
	var err error
	
	switch runtime.GOOS {
	case "darwin":
		manager, err = macos.NewNetworkSetupProvider()
		if err != nil {
			return nil, fmt.Errorf("WiFi subsystem failed to initialize on macOS: %w", err)
		}
	case "linux":
		// Future: Linux NetworkManager provider
		return nil, fmt.Errorf("WiFi subsystem not yet implemented for Linux")
	case "windows":
		// Future: Windows WiFi provider
		return nil, fmt.Errorf("WiFi subsystem not yet implemented for Windows")
	default:
		return nil, fmt.Errorf("WiFi subsystem not supported on %s", runtime.GOOS)
	}
	
	return &WiFiSubsystem{
		manager: manager,
	}, nil
}

func (w *WiFiSubsystem) GetNamespace() string {
	return "sys.network.wifi"
}

func (w *WiFiSubsystem) GetVersion() string {
	return "v1.0"
}

func (w *WiFiSubsystem) GetDisplayName() string {
	return "WiFi Network Management"
}

func (w *WiFiSubsystem) Initialize() error {
	return nil
}

func (w *WiFiSubsystem) Shutdown() error {
	return nil
}

func (w *WiFiSubsystem) GetCapabilities() subsystem.Capabilities {
	caps := w.manager.GetCapabilities()
	features := []string{}
	
	if caps.CanScan {
		features = append(features, "scan")
	}
	if caps.CanConnect {
		features = append(features, "connect")
	}
	if caps.CanDisconnect {
		features = append(features, "disconnect")
	}
	
	return subsystem.Capabilities{
		Enabled:     true,
		Platform:    caps.Platform,
		Provider:    caps.Provider,
		Features:    features,
		Description: "WiFi network scanning and management",
		Metadata: map[string]string{
			"namespace": w.GetNamespace(),
			"version":   w.GetVersion(),
		},
	}
}

func (w *WiFiSubsystem) RegisterRoutes(group *echo.Group) {
	// Routes will be: /api/sys/network/wifi/v1.0/scan, /api/sys/network/wifi/v1.0/current, etc.
	group.GET("/scan", w.handleScan)
	group.GET("/current", w.handleGetCurrent)
	group.POST("/connect", w.handleConnect)
	group.POST("/disconnect", w.handleDisconnect)
	group.GET("/capabilities", w.handleCapabilities)
}

type Response struct {
	Success bool   `json:"success"`
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
}

func (w *WiFiSubsystem) handleScan(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 10*time.Second)
	defer cancel()
	
	networks, err := w.manager.Scan(ctx)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, Response{
			Success: false,
			Error:   err.Error(),
		})
	}
	
	return c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    networks,
	})
}

func (w *WiFiSubsystem) handleGetCurrent(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
	defer cancel()
	
	info, err := w.manager.GetCurrentConnection(ctx)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, Response{
			Success: false,
			Error:   err.Error(),
		})
	}
	
	return c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    info,
	})
}

type ConnectRequest struct {
	SSID     string `json:"ssid" validate:"required"`
	Password string `json:"password"`
}

func (w *WiFiSubsystem) handleConnect(c echo.Context) error {
	var req ConnectRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "Invalid request body",
		})
	}
	
	if req.SSID == "" {
		return c.JSON(http.StatusBadRequest, Response{
			Success: false,
			Error:   "SSID is required",
		})
	}
	
	ctx, cancel := context.WithTimeout(c.Request().Context(), 30*time.Second)
	defer cancel()
	
	err := w.manager.Connect(ctx, req.SSID, req.Password)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, Response{
			Success: false,
			Error:   err.Error(),
		})
	}
	
	return c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    map[string]string{"message": "Connected successfully"},
	})
}

func (w *WiFiSubsystem) handleDisconnect(c echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 5*time.Second)
	defer cancel()
	
	err := w.manager.Disconnect(ctx)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, Response{
			Success: false,
			Error:   err.Error(),
		})
	}
	
	return c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    map[string]string{"message": "Disconnected successfully"},
	})
}

func (w *WiFiSubsystem) handleCapabilities(c echo.Context) error {
	caps := w.GetCapabilities()
	return c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    caps,
	})
}

func (w *WiFiSubsystem) GetEndpoints() []subsystem.EndpointInfo {
	return []subsystem.EndpointInfo{
		{
			Method:      "GET",
			Path:        "scan",
			Description: "Scan for available WiFi networks",
			Response: map[string]string{
				"type": "array",
				"description": "List of available networks with SSID, signal strength, security",
			},
		},
		{
			Method:      "GET",
			Path:        "current",
			Description: "Get current WiFi connection information",
			Response: map[string]string{
				"type": "object",
				"description": "Current connection details including IP, DNS, signal strength",
			},
		},
		{
			Method:      "POST",
			Path:        "connect",
			Description: "Connect to a WiFi network",
			Request: ConnectRequest{
				SSID:     "NetworkName",
				Password: "password123",
			},
			Response: map[string]string{
				"type": "object",
				"description": "Connection result",
			},
		},
		{
			Method:      "POST",
			Path:        "disconnect",
			Description: "Disconnect from current WiFi network",
			Response: map[string]string{
				"type": "object",
				"description": "Disconnection result",
			},
		},
		{
			Method:      "GET",
			Path:        "capabilities",
			Description: "Get WiFi subsystem capabilities",
			Response: map[string]string{
				"type": "object",
				"description": "Subsystem capabilities and features",
			},
		},
	}
}