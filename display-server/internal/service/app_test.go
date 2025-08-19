package service

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewAppService(t *testing.T) {
	tempDir := t.TempDir()
	service := NewAppService(tempDir)
	
	assert.NotNil(t, service)
	assert.Equal(t, tempDir, service.appsDir)
	assert.NotNil(t, service.reloadChan)
	assert.Equal(t, filepath.Join(tempDir, ".active"), service.activeFile)
}

func TestAppService_GetReloadChannel(t *testing.T) {
	tempDir := t.TempDir()
	service := NewAppService(tempDir)
	
	ch := service.GetReloadChannel()
	assert.NotNil(t, ch)
	assert.Equal(t, service.reloadChan, ch)
}

func TestAppService_UploadApp(t *testing.T) {
	tempDir := t.TempDir()
	service := NewAppService(tempDir)
	
	// Create a test ZIP file
	zipData := createTestZip(t)
	
	// Upload the app
	err := service.UploadApp("testapp", bytes.NewReader(zipData), "testapp.zip")
	require.NoError(t, err)
	
	// Verify app directory was created
	appPath := filepath.Join(tempDir, "testapp")
	_, err = os.Stat(appPath)
	assert.NoError(t, err)
	
	// Verify index.html exists
	indexPath := filepath.Join(appPath, "index.html")
	_, err = os.Stat(indexPath)
	assert.NoError(t, err)
}

func TestAppService_UploadApp_InvalidFile(t *testing.T) {
	tempDir := t.TempDir()
	service := NewAppService(tempDir)
	
	// Try to upload non-zip file
	data := bytes.NewReader([]byte("not a zip"))
	err := service.UploadApp("testapp", data, "testapp.txt")
	
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "must be a zip")
}

func TestAppService_ListApps(t *testing.T) {
	tempDir := t.TempDir()
	service := NewAppService(tempDir)
	
	// Create test app directories
	app1Dir := filepath.Join(tempDir, "app1")
	app2Dir := filepath.Join(tempDir, "app2")
	hiddenDir := filepath.Join(tempDir, ".hidden")
	
	os.MkdirAll(app1Dir, 0755)
	os.MkdirAll(app2Dir, 0755)
	os.MkdirAll(hiddenDir, 0755)
	
	// Set app1 as active
	os.WriteFile(service.activeFile, []byte("app1"), 0644)
	
	// List apps
	apps, err := service.ListApps()
	require.NoError(t, err)
	
	// Should have 2 apps (hidden dir excluded)
	assert.Len(t, apps, 2)
	
	// Check app properties
	var app1Found, app2Found bool
	for _, app := range apps {
		if app.Name == "app1" {
			app1Found = true
			assert.True(t, app.Active)
			assert.Equal(t, app1Dir, app.Path)
		}
		if app.Name == "app2" {
			app2Found = true
			assert.False(t, app.Active)
			assert.Equal(t, app2Dir, app.Path)
		}
	}
	assert.True(t, app1Found)
	assert.True(t, app2Found)
}

func TestAppService_ActivateApp(t *testing.T) {
	tempDir := t.TempDir()
	service := NewAppService(tempDir)
	
	// Create test app with index.html
	appDir := filepath.Join(tempDir, "testapp")
	os.MkdirAll(appDir, 0755)
	indexPath := filepath.Join(appDir, "index.html")
	os.WriteFile(indexPath, []byte("<html></html>"), 0644)
	
	// Activate the app
	err := service.ActivateApp("testapp")
	require.NoError(t, err)
	
	// Verify active file was updated
	activeData, err := os.ReadFile(service.activeFile)
	require.NoError(t, err)
	assert.Equal(t, "testapp", string(activeData))
	
	// Test reload channel notification
	select {
	case reload := <-service.reloadChan:
		assert.True(t, reload)
	default:
		t.Error("Expected reload notification")
	}
}

func TestAppService_ActivateApp_NotFound(t *testing.T) {
	tempDir := t.TempDir()
	service := NewAppService(tempDir)
	
	err := service.ActivateApp("nonexistent")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestAppService_ActivateApp_NoIndex(t *testing.T) {
	tempDir := t.TempDir()
	service := NewAppService(tempDir)
	
	// Create app directory without index.html
	appDir := filepath.Join(tempDir, "testapp")
	os.MkdirAll(appDir, 0755)
	
	err := service.ActivateApp("testapp")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no index.html")
}

func TestAppService_DeleteApp(t *testing.T) {
	tempDir := t.TempDir()
	service := NewAppService(tempDir)
	
	// Create test app
	appDir := filepath.Join(tempDir, "testapp")
	os.MkdirAll(appDir, 0755)
	
	// Set as active
	os.WriteFile(service.activeFile, []byte("testapp"), 0644)
	
	// Delete the app
	err := service.DeleteApp("testapp")
	require.NoError(t, err)
	
	// Verify app directory was removed
	_, err = os.Stat(appDir)
	assert.True(t, os.IsNotExist(err))
	
	// Verify active file was removed
	_, err = os.Stat(service.activeFile)
	assert.True(t, os.IsNotExist(err))
}

func TestAppService_GetActiveApp(t *testing.T) {
	tempDir := t.TempDir()
	service := NewAppService(tempDir)
	
	// No active app initially
	app, err := service.GetActiveApp()
	assert.Error(t, err)
	assert.Nil(t, app)
	
	// Create and activate an app
	appDir := filepath.Join(tempDir, "testapp")
	os.MkdirAll(appDir, 0755)
	os.WriteFile(service.activeFile, []byte("testapp"), 0644)
	
	// Get active app
	app, err = service.GetActiveApp()
	require.NoError(t, err)
	require.NotNil(t, app)
	
	assert.Equal(t, "testapp", app.Name)
	assert.Equal(t, appDir, app.Path)
	assert.True(t, app.Active)
}

func TestAppService_GetActiveAppPath(t *testing.T) {
	tempDir := t.TempDir()
	service := NewAppService(tempDir)
	
	// No active app initially
	path := service.GetActiveAppPath()
	assert.Empty(t, path)
	
	// Set active app
	os.WriteFile(service.activeFile, []byte("testapp"), 0644)
	
	// Get active app path
	path = service.GetActiveAppPath()
	assert.Equal(t, filepath.Join(tempDir, "testapp"), path)
}

func TestAppService_ValidateAndExtractApp(t *testing.T) {
	tempDir := t.TempDir()
	service := NewAppService(tempDir)
	
	// Create a test ZIP file
	zipData := createTestZip(t)
	zipPath := filepath.Join(tempDir, "testapp.zip")
	os.WriteFile(zipPath, zipData, 0644)
	
	// Validate and extract
	err := service.ValidateAndExtractApp("testapp")
	require.NoError(t, err)
	
	// Verify app was extracted
	appPath := filepath.Join(tempDir, "testapp")
	_, err = os.Stat(appPath)
	assert.NoError(t, err)
	
	// Verify index.html exists
	indexPath := filepath.Join(appPath, "index.html")
	_, err = os.Stat(indexPath)
	assert.NoError(t, err)
	
	// Verify ZIP was removed
	_, err = os.Stat(zipPath)
	assert.True(t, os.IsNotExist(err))
}

func TestAppService_ValidateAndExtractApp_NoZip(t *testing.T) {
	tempDir := t.TempDir()
	service := NewAppService(tempDir)
	
	err := service.ValidateAndExtractApp("nonexistent")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "ZIP file not found")
}

func TestAppService_ValidateAndExtractApp_NoIndex(t *testing.T) {
	tempDir := t.TempDir()
	service := NewAppService(tempDir)
	
	// Create a ZIP without index.html
	zipData := createTestZipWithoutIndex(t)
	zipPath := filepath.Join(tempDir, "testapp.zip")
	os.WriteFile(zipPath, zipData, 0644)
	
	err := service.ValidateAndExtractApp("testapp")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "index.html not found")
	
	// Verify app directory was cleaned up
	appPath := filepath.Join(tempDir, "testapp")
	_, err = os.Stat(appPath)
	assert.True(t, os.IsNotExist(err))
}

// Helper function to create a test ZIP file
func createTestZip(t *testing.T) []byte {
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

func createTestZipWithoutIndex(t *testing.T) []byte {
	// Create a ZIP without index.html (has other.html instead)
	buf := new(bytes.Buffer)
	w := zip.NewWriter(buf)
	
	// Add other.html instead of index.html
	f, err := w.Create("other.html")
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.Write([]byte("<!DOCTYPE html><html><body>Other</body></html>"))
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