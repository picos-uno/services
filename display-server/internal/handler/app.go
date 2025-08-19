package handler

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/picos/display-server/internal/service"
)

type AppHandler struct {
	appService *service.AppService
}

func NewAppHandler(appService *service.AppService) *AppHandler {
	return &AppHandler{appService: appService}
}

func (h *AppHandler) UploadApp(c echo.Context) error {
	name := c.FormValue("name")
	if name == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "name is required"})
	}

	file, err := c.FormFile("file")
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "file is required"})
	}

	src, err := file.Open()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to open file"})
	}
	defer src.Close()

	if err := h.appService.UploadApp(name, src, file.Filename); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "App uploaded successfully",
		"name":    name,
	})
}

func (h *AppHandler) ListApps(c echo.Context) error {
	apps, err := h.appService.ListApps()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, apps)
}

func (h *AppHandler) ActivateApp(c echo.Context) error {
	name := c.Param("name")
	if err := h.appService.ActivateApp(name); err != nil {
		if strings.Contains(err.Error(), "not found") {
			return c.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "App activated",
		"name":    name,
	})
}

func (h *AppHandler) DeleteApp(c echo.Context) error {
	name := c.Param("name")
	if err := h.appService.DeleteApp(name); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "App deleted",
		"name":    name,
	})
}

func (h *AppHandler) GetActiveApp(c echo.Context) error {
	app, err := h.appService.GetActiveApp()
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, app)
}

func (h *AppHandler) ServeActiveApp(c echo.Context) error {
	appPath := h.appService.GetActiveAppPath()
	if appPath == "" {
		return c.HTML(http.StatusOK, getLoadingHTML())
	}

	// Check if app exists
	if _, err := os.Stat(appPath); os.IsNotExist(err) {
		return c.HTML(http.StatusOK, getLoadingHTML())
	}

	// Serve files from active app directory
	requestPath := c.Request().URL.Path
	if requestPath == "/" {
		requestPath = "/index.html"
	}

	filePath := filepath.Join(appPath, requestPath)
	
	// Security check - ensure we're not serving files outside the app directory
	if !strings.HasPrefix(filePath, appPath) {
		return c.String(http.StatusForbidden, "Access denied")
	}

	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return c.String(http.StatusNotFound, "File not found")
	}

	// For HTML files, inject SSE listener
	if strings.HasSuffix(filePath, ".html") {
		content, err := os.ReadFile(filePath)
		if err != nil {
			return c.String(http.StatusInternalServerError, "Failed to read file")
		}

		// Inject SSE script before closing body tag
		htmlStr := string(content)
		sseScript := `
<script>
// Auto-reload injected by display server
(function() {
    if (typeof EventSource !== 'undefined') {
        const eventSource = new EventSource('/api/events');
        eventSource.addEventListener('reload', function() {
            console.log('Display server: reloading app...');
            location.reload();
        });
        eventSource.onerror = function(e) {
            console.error('Display server SSE error:', e);
        };
    }
})();
</script>
</body>`
		
		// Replace closing body tag with script + closing body
		htmlStr = strings.Replace(htmlStr, "</body>", sseScript, 1)
		
		return c.HTML(http.StatusOK, htmlStr)
	}

	return c.File(filePath)
}

func (h *AppHandler) SSEHandler(c echo.Context) error {
	c.Response().Header().Set("Content-Type", "text/event-stream")
	c.Response().Header().Set("Cache-Control", "no-cache")
	c.Response().Header().Set("Connection", "keep-alive")

	reloadChan := h.appService.GetReloadChannel()

	for {
		select {
		case <-reloadChan:
			fmt.Fprintf(c.Response(), "event: reload\ndata: {\"message\":\"reload\"}\n\n")
			c.Response().Flush()
		case <-c.Request().Context().Done():
			return nil
		}
	}
}

func getLoadingHTML() string {
	return `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>System Shell</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body {
            font-family: system-ui, -apple-system, sans-serif;
            background: #0b0f19;
            height: 100vh;
            display: flex;
            align-items: center;
            justify-content: center;
            color: #e5e7eb;
        }
        .brand {
            position: fixed;
            top: 20px;
            left: 20px;
            font-size: 14px;
            opacity: 0.7;
            z-index: 100;
        }
        .container {
            text-align: center;
            padding: 2rem;
        }
        h1 {
            font-size: 2.5rem;
            margin-bottom: 1rem;
            font-weight: 300;
        }
        p {
            opacity: 0.8;
            font-size: 1.1rem;
            margin: 1rem 0;
        }
        .status {
            margin-top: 2rem;
            font-size: 0.95rem;
            opacity: 0.7;
        }
    </style>
    <script>
        // Auto-reload when server signals
        const eventSource = new EventSource('/api/events');
        eventSource.addEventListener('reload', () => {
            location.reload();
        });
        
        // Check for active app periodically
        async function checkActiveApp() {
            try {
                const response = await fetch('/api/apps/active');
                if (response.ok) {
                    location.reload();
                }
            } catch (e) {
                // Server might be starting
            }
        }
        
        // Check every 3 seconds
        setInterval(checkActiveApp, 3000);
    </script>
</head>
<body>
    <div class="brand">picos.uno</div>
    <div class="container">
        <h1>No system shell configured</h1>
        <div class="status">Waiting for system shell to be configured</div>
    </div>
</body>
</html>`
}