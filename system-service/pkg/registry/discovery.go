package registry

import (
	"fmt"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/picos-uno/system-service/pkg/hateoas"
)

// SetupDiscoveryRoutes sets up auto-discovery routes for the API
func (r *Registry) SetupDiscoveryRoutes(e *echo.Echo) {
	api := e.Group("/api")
	
	// Root API discovery
	api.GET("", r.handleAPIRoot)
	api.GET("/", r.handleAPIRoot)
	
	// Set up discovery for each level of the namespace hierarchy
	r.setupNamespaceDiscovery(api)
}

func (r *Registry) handleAPIRoot(c echo.Context) error {
	discovery := hateoas.CreateDiscoveryResource(c, "api", "", "System Service API", 
		"Root API endpoint providing access to all system subsystems")
	
	// Group subsystems by top-level namespace
	namespaces := make(map[string][]SubsystemInfo)
	for _, sub := range r.ListSubsystems() {
		parts := strings.Split(sub.Namespace, ".")
		if len(parts) > 0 {
			topLevel := parts[0]
			namespaces[topLevel] = append(namespaces[topLevel], sub)
		}
	}
	
	// Add links to top-level namespaces
	for ns := range namespaces {
		discovery.AddLink(ns, c.Request().URL.Path+"/"+ns, "GET", 
			fmt.Sprintf("Access %s subsystems", ns))
		discovery.AddChild(ns)
	}
	
	// Add system endpoints
	discovery.AddLink("subsystems", "/api/system/subsystems", "GET", 
		"List all registered subsystems")
	discovery.AddLink("info", "/api/system/info", "GET", 
		"Get system information")
	
	return hateoas.SendDiscovery(c, discovery)
}

func (r *Registry) setupNamespaceDiscovery(api *echo.Group) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	// Track all namespace paths we need to create discovery for
	discoveryPaths := make(map[string]bool)
	subsystemsByPath := make(map[string][]SubsystemInfo)
	
	for _, sub := range r.ListSubsystems() {
		// Convert namespace to path
		namespacePath := strings.ReplaceAll(sub.Namespace, ".", "/")
		parts := strings.Split(namespacePath, "/")
		
		// Build all parent paths
		for i := 1; i <= len(parts); i++ {
			path := strings.Join(parts[:i], "/")
			discoveryPaths[path] = true
			
			// Track subsystems for each path
			if i == len(parts) {
				subsystemsByPath[path] = append(subsystemsByPath[path], sub)
			}
		}
	}
	
	// Create discovery handlers for each path
	for path := range discoveryPaths {
		pathCopy := path // Capture for closure
		api.GET("/"+pathCopy, func(c echo.Context) error {
			return r.handleNamespaceDiscovery(c, pathCopy, subsystemsByPath)
		})
		api.GET("/"+pathCopy+"/", func(c echo.Context) error {
			return r.handleNamespaceDiscovery(c, pathCopy, subsystemsByPath)
		})
	}
	
	// Add version-specific discovery for each subsystem
	for _, sub := range r.ListSubsystems() {
		subCopy := sub // Capture for closure
		namespacePath := strings.ReplaceAll(sub.Namespace, ".", "/")
		versionPath := fmt.Sprintf("/%s/%s", namespacePath, sub.Version)
		
		api.GET(versionPath, func(c echo.Context) error {
			return r.handleSubsystemDiscovery(c, subCopy)
		})
		api.GET(versionPath+"/", func(c echo.Context) error {
			return r.handleSubsystemDiscovery(c, subCopy)
		})
	}
}

func (r *Registry) handleNamespaceDiscovery(c echo.Context, path string, subsystemsByPath map[string][]SubsystemInfo) error {
	parts := strings.Split(path, "/")
	namespace := strings.Join(parts, ".")
	
	discovery := hateoas.CreateDiscoveryResource(c, namespace, "", 
		fmt.Sprintf("%s Namespace", strings.Title(parts[len(parts)-1])),
		fmt.Sprintf("Access to %s subsystems and child namespaces", namespace))
	
	// Check for subsystems at this exact path
	if subs, exists := subsystemsByPath[path]; exists {
		for _, sub := range subs {
			// Add version links
			discovery.AddLink(sub.Version, c.Request().URL.Path+"/"+sub.Version, "GET",
				fmt.Sprintf("%s (version %s)", sub.DisplayName, sub.Version))
		}
	}
	
	// Check for child namespaces
	children := make(map[string]bool)
	for otherPath := range subsystemsByPath {
		if strings.HasPrefix(otherPath, path+"/") {
			remaining := strings.TrimPrefix(otherPath, path+"/")
			parts := strings.Split(remaining, "/")
			if len(parts) > 0 && parts[0] != "" {
				children[parts[0]] = true
			}
		}
	}
	
	for child := range children {
		discovery.AddChild(child)
		discovery.AddLink(child, c.Request().URL.Path+"/"+child, "GET",
			fmt.Sprintf("Access %s namespace", child))
	}
	
	return hateoas.SendDiscovery(c, discovery)
}

func (r *Registry) handleSubsystemDiscovery(c echo.Context, sub SubsystemInfo) error {
	discovery := hateoas.CreateDiscoveryResource(c, sub.Namespace, sub.Version,
		sub.DisplayName, sub.Capabilities.Description)
	
	// Get the actual subsystem to get endpoint information
	if subsystem, exists := r.GetSubsystem(sub.Namespace); exists {
		endpoints := subsystem.GetEndpoints()
		for _, endpoint := range endpoints {
			discovery.AddEndpoint(endpoint.Path, endpoint.Path, endpoint.Method, endpoint.Description)
		}
	}
	
	// Add capability information
	discovery.Data = map[string]interface{}{
		"capabilities": sub.Capabilities,
	}
	
	return hateoas.SendDiscovery(c, discovery)
}

// AddHATEOASLinks adds HATEOAS links to responses
func AddHATEOASLinks(c echo.Context, response interface{}, links ...hateoas.Link) interface{} {
	resource := hateoas.CreateResponse(c, "resource", response)
	for _, link := range links {
		resource.Links = append(resource.Links, link)
	}
	return resource
}