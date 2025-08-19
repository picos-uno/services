package registry

import (
	"fmt"
	"strings"
	"sync"

	"github.com/labstack/echo/v4"
	"github.com/picos-uno/system-service/pkg/subsystem"
)

type Registry struct {
	subsystems map[string]subsystem.Subsystem
	mu         sync.RWMutex
}

func NewRegistry() *Registry {
	return &Registry{
		subsystems: make(map[string]subsystem.Subsystem),
	}
}

func (r *Registry) Register(sub subsystem.Subsystem) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	namespace := sub.GetNamespace()
	if _, exists := r.subsystems[namespace]; exists {
		return fmt.Errorf("subsystem with namespace %s already registered", namespace)
	}
	
	if err := sub.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize subsystem %s: %w", namespace, err)
	}
	
	r.subsystems[namespace] = sub
	return nil
}

func (r *Registry) RegisterRoutes(e *echo.Echo) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	// Set up discovery routes first
	r.SetupDiscoveryRoutes(e)
	
	api := e.Group("/api")
	
	// Group subsystems by their path structure to handle shared namespaces
	routeGroups := make(map[string]*echo.Group)
	
	for _, sub := range r.subsystems {
		// Convert namespace dots to slashes: sys.network.wifi -> sys/network/wifi
		namespace := sub.GetNamespace()
		namespacePath := strings.ReplaceAll(namespace, ".", "/")
		version := sub.GetVersion()
		
		// Full path for this subsystem: sys/network/wifi/v1.0
		fullPath := fmt.Sprintf("%s/%s", namespacePath, version)
		
		// Create or reuse the group for this path
		if _, exists := routeGroups[fullPath]; !exists {
			// Create the full path group relative to /api
			routeGroups[fullPath] = api.Group("/" + fullPath)
		}
		
		// Let the subsystem register its routes
		sub.RegisterRoutes(routeGroups[fullPath])
	}
}

func (r *Registry) GetSubsystem(namespace string) (subsystem.Subsystem, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	sub, exists := r.subsystems[namespace]
	return sub, exists
}

func (r *Registry) ListSubsystems() []SubsystemInfo {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	var list []SubsystemInfo
	for _, sub := range r.subsystems {
		list = append(list, SubsystemInfo{
			Namespace:    sub.GetNamespace(),
			Version:      sub.GetVersion(),
			DisplayName:  sub.GetDisplayName(),
			Capabilities: sub.GetCapabilities(),
		})
	}
	return list
}

func (r *Registry) Shutdown() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	var lastErr error
	for namespace, sub := range r.subsystems {
		if err := sub.Shutdown(); err != nil {
			lastErr = fmt.Errorf("failed to shutdown subsystem %s: %w", namespace, err)
		}
	}
	return lastErr
}

type SubsystemInfo struct {
	Namespace    string                  `json:"namespace"`
	Version      string                  `json:"version"`
	DisplayName  string                  `json:"display_name"`
	Capabilities subsystem.Capabilities  `json:"capabilities"`
}