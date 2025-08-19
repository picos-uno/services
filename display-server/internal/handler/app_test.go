package handler

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/picos/display-server/internal/models"
	"github.com/picos/display-server/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestHandler(t *testing.T) (*AppHandler, *echo.Echo, string) {
	tempDir := t.TempDir()
	appService := service.NewAppService(tempDir)
	handler := NewAppHandler(appService)
	e := echo.New()
	return handler, e, tempDir
}

func TestAppHandler_UploadApp(t *testing.T) {
	handler, e, tempDir := setupTestHandler(t)
	
	// Create multipart form data
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	
	// Add name field
	writer.WriteField("name", "testapp")
	
	// Add file field
	part, err := writer.CreateFormFile("file", "testapp.zip")
	require.NoError(t, err)
	
	// Write a minimal ZIP file
	zipData := createMinimalZip(t)
	_, err = io.Copy(part, bytes.NewReader(zipData))
	require.NoError(t, err)
	
	err = writer.Close()
	require.NoError(t, err)
	
	// Create request and context
	req := httptest.NewRequest(http.MethodPost, "/api/apps/upload", body)
	req.Header.Set(echo.HeaderContentType, writer.FormDataContentType())
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	
	// Call handler
	if err := handler.UploadApp(c); err != nil {
		t.Fatal(err)
	}
	
	// Check response
	assert.Equal(t, http.StatusOK, rec.Code)
	
	var response map[string]string
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "App uploaded successfully", response["message"])
	assert.Equal(t, "testapp", response["name"])
	
	// Verify app was created
	appPath := filepath.Join(tempDir, "testapp")
	_, err = os.Stat(appPath)
	assert.NoError(t, err)
}

func TestAppHandler_UploadApp_MissingName(t *testing.T) {
	handler, e, _ := setupTestHandler(t)
	
	// Create multipart form without name
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	
	part, err := writer.CreateFormFile("file", "testapp.zip")
	require.NoError(t, err)
	
	zipData := createMinimalZip(t)
	io.Copy(part, bytes.NewReader(zipData))
	writer.Close()
	
	req := httptest.NewRequest(http.MethodPost, "/api/apps/upload", body)
	req.Header.Set(echo.HeaderContentType, writer.FormDataContentType())
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	
	if err := handler.UploadApp(c); err != nil {
		t.Fatal(err)
	}
	
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	
	var response map[string]string
	json.Unmarshal(rec.Body.Bytes(), &response)
	assert.Equal(t, "name is required", response["error"])
}

func TestAppHandler_UploadApp_MissingFile(t *testing.T) {
	handler, e, _ := setupTestHandler(t)
	
	// Create multipart form without file
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	writer.WriteField("name", "testapp")
	writer.Close()
	
	req := httptest.NewRequest(http.MethodPost, "/api/apps/upload", body)
	req.Header.Set(echo.HeaderContentType, writer.FormDataContentType())
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	
	if err := handler.UploadApp(c); err != nil {
		t.Fatal(err)
	}
	
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	
	var response map[string]string
	json.Unmarshal(rec.Body.Bytes(), &response)
	assert.Equal(t, "file is required", response["error"])
}

func TestAppHandler_ListApps(t *testing.T) {
	handler, e, tempDir := setupTestHandler(t)
	
	// Create test apps
	app1Dir := filepath.Join(tempDir, "app1")
	app2Dir := filepath.Join(tempDir, "app2")
	os.MkdirAll(app1Dir, 0755)
	os.MkdirAll(app2Dir, 0755)
	
	// Set app1 as active
	activeFile := filepath.Join(tempDir, ".active")
	os.WriteFile(activeFile, []byte("app1"), 0644)
	
	// Create request and context
	req := httptest.NewRequest(http.MethodGet, "/api/apps", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	
	// Call handler
	err := handler.ListApps(c)
	require.NoError(t, err)
	
	// Check response
	assert.Equal(t, http.StatusOK, rec.Code)
	
	var apps []models.App
	err = json.Unmarshal(rec.Body.Bytes(), &apps)
	require.NoError(t, err)
	
	assert.Len(t, apps, 2)
	
	// Verify app properties
	for _, app := range apps {
		if app.Name == "app1" {
			assert.True(t, app.Active)
		} else if app.Name == "app2" {
			assert.False(t, app.Active)
		}
	}
}

func TestAppHandler_ActivateApp(t *testing.T) {
	handler, e, tempDir := setupTestHandler(t)
	
	// Create test app with index.html
	appDir := filepath.Join(tempDir, "testapp")
	os.MkdirAll(appDir, 0755)
	indexPath := filepath.Join(appDir, "index.html")
	os.WriteFile(indexPath, []byte("<html></html>"), 0644)
	
	// Create request and context
	req := httptest.NewRequest(http.MethodPut, "/api/apps/testapp/activate", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("name")
	c.SetParamValues("testapp")
	
	// Call handler
	err := handler.ActivateApp(c)
	require.NoError(t, err)
	
	// Check response
	assert.Equal(t, http.StatusOK, rec.Code)
	
	var response map[string]string
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "App activated", response["message"])
	
	// Verify active file was updated
	activeFile := filepath.Join(tempDir, ".active")
	activeData, err := os.ReadFile(activeFile)
	require.NoError(t, err)
	assert.Equal(t, "testapp", string(activeData))
}

func TestAppHandler_ActivateApp_NotFound(t *testing.T) {
	handler, e, _ := setupTestHandler(t)
	
	req := httptest.NewRequest(http.MethodPut, "/api/apps/nonexistent/activate", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("name")
	c.SetParamValues("nonexistent")
	
	err := handler.ActivateApp(c)
	require.NoError(t, err)
	
	assert.Equal(t, http.StatusNotFound, rec.Code)
	
	var response map[string]string
	json.Unmarshal(rec.Body.Bytes(), &response)
	assert.Contains(t, response["error"], "not found")
}

func TestAppHandler_DeleteApp(t *testing.T) {
	handler, e, tempDir := setupTestHandler(t)
	
	// Create test app
	appDir := filepath.Join(tempDir, "testapp")
	os.MkdirAll(appDir, 0755)
	
	// Create request and context
	req := httptest.NewRequest(http.MethodDelete, "/api/apps/testapp", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("name")
	c.SetParamValues("testapp")
	
	// Call handler
	err := handler.DeleteApp(c)
	require.NoError(t, err)
	
	// Check response
	assert.Equal(t, http.StatusOK, rec.Code)
	
	var response map[string]string
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "App deleted", response["message"])
	
	// Verify app was deleted
	_, err = os.Stat(appDir)
	assert.True(t, os.IsNotExist(err))
}

func TestAppHandler_GetActiveApp(t *testing.T) {
	handler, e, tempDir := setupTestHandler(t)
	
	// No active app initially
	req := httptest.NewRequest(http.MethodGet, "/api/apps/active", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	
	err := handler.GetActiveApp(c)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, rec.Code)
	
	// Create and activate an app
	appDir := filepath.Join(tempDir, "testapp")
	os.MkdirAll(appDir, 0755)
	activeFile := filepath.Join(tempDir, ".active")
	os.WriteFile(activeFile, []byte("testapp"), 0644)
	
	// Get active app
	req = httptest.NewRequest(http.MethodGet, "/api/apps/active", nil)
	rec = httptest.NewRecorder()
	c = e.NewContext(req, rec)
	
	err = handler.GetActiveApp(c)
	require.NoError(t, err)
	
	assert.Equal(t, http.StatusOK, rec.Code)
	
	var app models.App
	err = json.Unmarshal(rec.Body.Bytes(), &app)
	require.NoError(t, err)
	assert.Equal(t, "testapp", app.Name)
	assert.True(t, app.Active)
}

func TestAppHandler_ServeActiveApp(t *testing.T) {
	handler, e, tempDir := setupTestHandler(t)
	
	// Create test app with files
	appDir := filepath.Join(tempDir, "testapp")
	os.MkdirAll(appDir, 0755)
	
	// Create index.html
	indexPath := filepath.Join(appDir, "index.html")
	indexContent := []byte("<!DOCTYPE html><html><body>Test App</body></html>")
	os.WriteFile(indexPath, indexContent, 0644)
	
	// Create a CSS file
	cssPath := filepath.Join(appDir, "style.css")
	cssContent := []byte("body { color: red; }")
	os.WriteFile(cssPath, cssContent, 0644)
	
	// Set as active app
	activeFile := filepath.Join(tempDir, ".active")
	os.WriteFile(activeFile, []byte("testapp"), 0644)
	
	// Test serving index.html
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	
	err := handler.ServeActiveApp(c)
	require.NoError(t, err)
	
	assert.Equal(t, http.StatusOK, rec.Code)
	// The actual content has auto-reload script injected, so check it contains the original
	assert.Contains(t, rec.Body.String(), "Test App")
	
	// Test serving CSS file
	req = httptest.NewRequest(http.MethodGet, "/style.css", nil)
	rec = httptest.NewRecorder()
	c = e.NewContext(req, rec)
	c.SetPath("/*")
	c.SetParamNames("*")
	c.SetParamValues("style.css")
	
	err = handler.ServeActiveApp(c)
	require.NoError(t, err)
	
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, cssContent, rec.Body.Bytes())
}

func TestAppHandler_ServeActiveApp_NoActiveApp(t *testing.T) {
	handler, e, _ := setupTestHandler(t)
	
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	
	err := handler.ServeActiveApp(c)
	require.NoError(t, err)
	
	// Should serve the loading HTML
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "No system shell configured")
	assert.Contains(t, rec.Body.String(), "/api/apps/active")
}

func TestAppHandler_SSEHandler(t *testing.T) {
	handler, e, _ := setupTestHandler(t)
	
	req := httptest.NewRequest(http.MethodGet, "/api/reload", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	
	// Start SSE in background
	done := make(chan bool)
	go func() {
		handler.SSEHandler(c)
		done <- true
	}()
	
	// Give it time to set up
	// In a real test, we'd send a reload signal and verify the SSE message
	
	// For now, just verify it doesn't crash
	// The actual SSE testing would require more sophisticated setup
	
	select {
	case <-done:
		// Handler finished (shouldn't happen quickly for SSE)
		t.Error("SSE handler finished unexpectedly")
	default:
		// Expected - SSE should keep running
	}
}

// Helper function to create a minimal valid ZIP
func createMinimalZip(t *testing.T) []byte {
	// Create a proper ZIP file using archive/zip
	buf := new(bytes.Buffer)
	w := zip.NewWriter(buf)
	
	// Add index.html
	f, err := w.Create("index.html")
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.Write([]byte("<!DOCTYPE html><html><body>Test</body></html>"))
	if err != nil {
		t.Fatal(err)
	}
	
	// Close the zip
	err = w.Close()
	if err != nil {
		t.Fatal(err)
	}
	
	return buf.Bytes()
}