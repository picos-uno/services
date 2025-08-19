package os

import (
	"net/http"
	"runtime"

	"github.com/labstack/echo/v4"
	"github.com/picos-uno/system-service/pkg/subsystem"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/mem"
)

type OSSubsystem struct {
	platformInfo PlatformInfo
}

type PlatformInfo struct {
	OS           string `json:"os"`
	Platform     string `json:"platform"`
	Architecture string `json:"architecture"`
	Hostname     string `json:"hostname"`
	Version      string `json:"version"`
	Kernel       string `json:"kernel"`
	CPUCores     int    `json:"cpu_cores"`
	CPUThreads   int    `json:"cpu_threads"`
	GoVersion    string `json:"go_version"`
}

func NewOSSubsystem() (*OSSubsystem, error) {
	info := PlatformInfo{
		OS:           runtime.GOOS,
		Architecture: runtime.GOARCH,
		GoVersion:    runtime.Version(),
		CPUCores:     runtime.NumCPU(),
	}

	// Get hostname
	if hostInfo, err := host.Info(); err == nil {
		info.Hostname = hostInfo.Hostname
		info.Platform = hostInfo.Platform
		info.Version = hostInfo.PlatformVersion
		info.Kernel = hostInfo.KernelVersion
	}

	// Get CPU info
	if cpuInfo, err := cpu.Info(); err == nil && len(cpuInfo) > 0 {
		info.CPUThreads = int(cpuInfo[0].Cores)
	}

	return &OSSubsystem{
		platformInfo: info,
	}, nil
}

func (o *OSSubsystem) GetNamespace() string {
	return "sys.os"
}

func (o *OSSubsystem) GetVersion() string {
	return "v1.0"
}

func (o *OSSubsystem) GetDisplayName() string {
	return "Operating System Information"
}

func (o *OSSubsystem) Initialize() error {
	return nil
}

func (o *OSSubsystem) Shutdown() error {
	return nil
}

func (o *OSSubsystem) GetCapabilities() subsystem.Capabilities {
	return subsystem.Capabilities{
		Enabled:     true,
		Platform:    o.platformInfo.OS,
		Provider:    "gopsutil",
		Features:    []string{"info", "memory", "cpu"},
		Description: "Operating system information and statistics",
		Metadata: map[string]string{
			"namespace":    o.GetNamespace(),
			"version":      o.GetVersion(),
			"os":           o.platformInfo.OS,
			"architecture": o.platformInfo.Architecture,
		},
	}
}

func (o *OSSubsystem) RegisterRoutes(group *echo.Group) {
	group.GET("/info", o.handleInfo)
	group.GET("/memory", o.handleMemory)
	group.GET("/cpu", o.handleCPU)
	group.GET("/capabilities", o.handleCapabilities)
}

type Response struct {
	Success bool   `json:"success"`
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
}

func (o *OSSubsystem) handleInfo(c echo.Context) error {
	// Refresh hostname in case it changed
	if hostInfo, err := host.Info(); err == nil {
		o.platformInfo.Hostname = hostInfo.Hostname
	}

	return c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    o.platformInfo,
	})
}

func (o *OSSubsystem) handleMemory(c echo.Context) error {
	memInfo, err := mem.VirtualMemory()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, Response{
			Success: false,
			Error:   err.Error(),
		})
	}

	return c.JSON(http.StatusOK, Response{
		Success: true,
		Data: map[string]interface{}{
			"total":        memInfo.Total,
			"available":    memInfo.Available,
			"used":         memInfo.Used,
			"used_percent": memInfo.UsedPercent,
			"free":         memInfo.Free,
		},
	})
}

func (o *OSSubsystem) handleCPU(c echo.Context) error {
	cpuPercent, err := cpu.Percent(0, false)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, Response{
			Success: false,
			Error:   err.Error(),
		})
	}

	cpuInfo, _ := cpu.Info()

	return c.JSON(http.StatusOK, Response{
		Success: true,
		Data: map[string]interface{}{
			"usage_percent": cpuPercent,
			"cores":         o.platformInfo.CPUCores,
			"info":          cpuInfo,
		},
	})
}

func (o *OSSubsystem) handleCapabilities(c echo.Context) error {
	caps := o.GetCapabilities()
	return c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    caps,
	})
}

func (o *OSSubsystem) GetEndpoints() []subsystem.EndpointInfo {
	return []subsystem.EndpointInfo{
		{
			Method:      "GET",
			Path:        "info",
			Description: "Get operating system information",
			Response: map[string]string{
				"type":        "object",
				"description": "OS platform details including version, architecture, hostname",
			},
		},
		{
			Method:      "GET",
			Path:        "memory",
			Description: "Get memory usage statistics",
			Response: map[string]string{
				"type":        "object",
				"description": "Memory usage including total, used, free, and percentage",
			},
		},
		{
			Method:      "GET",
			Path:        "cpu",
			Description: "Get CPU usage statistics",
			Response: map[string]string{
				"type":        "object",
				"description": "CPU usage percentage and core information",
			},
		},
		{
			Method:      "GET",
			Path:        "capabilities",
			Description: "Get OS subsystem capabilities",
			Response: map[string]string{
				"type":        "object",
				"description": "Subsystem capabilities and features",
			},
		},
	}
}