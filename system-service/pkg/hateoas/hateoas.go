package hateoas

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
)

// Link represents a HATEOAS link
type Link struct {
	Rel         string `json:"rel"`
	Href        string `json:"href"`
	Method      string `json:"method"`
	Description string `json:"description,omitempty"`
}

// Resource represents a HATEOAS resource with links
type Resource struct {
	Type        string                 `json:"_type"`
	Self        string                 `json:"_self"`
	Links       []Link                 `json:"_links"`
	Embedded    map[string]interface{} `json:"_embedded,omitempty"`
	Data        interface{}            `json:"data,omitempty"`
	Description string                 `json:"description,omitempty"`
}

// DiscoveryResource represents API discovery information
type DiscoveryResource struct {
	Resource
	Namespace   string   `json:"namespace"`
	Version     string   `json:"version,omitempty"`
	DisplayName string   `json:"display_name,omitempty"`
	Children    []string `json:"children,omitempty"`
	Endpoints   []Link   `json:"endpoints,omitempty"`
}

// CreateDiscoveryResource creates a discovery resource for a given path
func CreateDiscoveryResource(c echo.Context, namespace, version, displayName, description string) *DiscoveryResource {
	baseURL := getBaseURL(c)
	currentPath := c.Request().URL.Path
	
	return &DiscoveryResource{
		Resource: Resource{
			Type:        "discovery",
			Self:        baseURL + currentPath,
			Description: description,
			Links:       []Link{},
		},
		Namespace:   namespace,
		Version:     version,
		DisplayName: displayName,
	}
}

// AddLink adds a link to the resource
func (r *Resource) AddLink(rel, href, method, description string) {
	r.Links = append(r.Links, Link{
		Rel:         rel,
		Href:        href,
		Method:      method,
		Description: description,
	})
}

// AddChild adds a child namespace to discovery resource
func (d *DiscoveryResource) AddChild(child string) {
	d.Children = append(d.Children, child)
}

// AddEndpoint adds an endpoint to discovery resource
func (d *DiscoveryResource) AddEndpoint(rel, path, method, description string) {
	href := d.Self
	if !strings.HasSuffix(href, "/") && !strings.HasPrefix(path, "/") {
		href += "/"
	}
	href += strings.TrimPrefix(path, "/")
	
	d.Endpoints = append(d.Endpoints, Link{
		Rel:         rel,
		Href:        href,
		Method:      method,
		Description: description,
	})
}

// CreateResponse creates a HATEOAS response
func CreateResponse(c echo.Context, resourceType string, data interface{}) *Resource {
	baseURL := getBaseURL(c)
	currentPath := c.Request().URL.Path
	
	return &Resource{
		Type: resourceType,
		Self: baseURL + currentPath,
		Data: data,
		Links: []Link{
			{
				Rel:    "self",
				Href:   baseURL + currentPath,
				Method: c.Request().Method,
			},
		},
	}
}

// SendDiscovery sends a discovery response
func SendDiscovery(c echo.Context, discovery *DiscoveryResource) error {
	return c.JSON(http.StatusOK, discovery)
}

// SendResource sends a HATEOAS resource response
func SendResource(c echo.Context, resource *Resource) error {
	return c.JSON(http.StatusOK, resource)
}

func getBaseURL(c echo.Context) string {
	scheme := "http"
	if c.Request().TLS != nil {
		scheme = "https"
	}
	
	// Check for X-Forwarded-Host header (proxy scenarios)
	host := c.Request().Header.Get("X-Forwarded-Host")
	if host == "" {
		host = c.Request().Host
	}
	
	return fmt.Sprintf("%s://%s", scheme, host)
}