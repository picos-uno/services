package service

import (
	"archive/zip"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/picos/display-server/internal/models"
	"github.com/rs/zerolog/log"
)

type AppService struct {
	appsDir   string
	activeFile string
	reloadChan chan bool
}

func NewAppService(appsDir string) *AppService {
	return &AppService{
		appsDir:   appsDir,
		activeFile: filepath.Join(appsDir, ".active"),
		reloadChan: make(chan bool, 1),
	}
}

func (s *AppService) GetReloadChannel() chan bool {
	return s.reloadChan
}

func (s *AppService) UploadApp(name string, data io.Reader, filename string) error {
	if !strings.HasSuffix(filename, ".zip") {
		return fmt.Errorf("file must be a zip")
	}

	appPath := filepath.Join(s.appsDir, name)
	if err := os.RemoveAll(appPath); err != nil {
		log.Error().Err(err).Str("path", appPath).Msg("Failed to remove existing app")
	}
	if err := os.MkdirAll(appPath, 0755); err != nil {
		return fmt.Errorf("failed to create app directory: %w", err)
	}

	// Save zip temporarily
	tempZip := filepath.Join(os.TempDir(), filename)
	dst, err := os.Create(tempZip)
	if err != nil {
		return fmt.Errorf("failed to save file: %w", err)
	}
	defer os.Remove(tempZip)

	if _, err = io.Copy(dst, data); err != nil {
		dst.Close()
		return fmt.Errorf("failed to save file: %w", err)
	}
	dst.Close()

	// Extract zip
	if err := extractZip(tempZip, appPath); err != nil {
		return fmt.Errorf("failed to extract zip: %w", err)
	}

	log.Info().Str("name", name).Str("path", appPath).Msg("App uploaded")
	return nil
}

func (s *AppService) DownloadAndUploadApp(name, url string) error {
	// Download the zip file
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("failed to download app: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to download app: status %d", resp.StatusCode)
	}

	// Extract filename from URL or use default
	filename := name + ".zip"
	if parts := strings.Split(url, "/"); len(parts) > 0 {
		if lastPart := parts[len(parts)-1]; strings.HasSuffix(lastPart, ".zip") {
			filename = lastPart
		}
	}

	return s.UploadApp(name, resp.Body, filename)
}

func (s *AppService) ListApps() ([]models.App, error) {
	entries, err := os.ReadDir(s.appsDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read apps directory: %w", err)
	}

	activeAppBytes, _ := os.ReadFile(s.activeFile)
	activeApp := strings.TrimSpace(string(activeAppBytes))

	var apps []models.App
	for _, entry := range entries {
		if entry.IsDir() && !strings.HasPrefix(entry.Name(), ".") {
			info, _ := entry.Info()
			app := models.App{
				Name:     entry.Name(),
				Path:     filepath.Join(s.appsDir, entry.Name()),
				Active:   entry.Name() == activeApp,
				Modified: info.ModTime(),
			}
			apps = append(apps, app)
		}
	}
	return apps, nil
}

func (s *AppService) ActivateApp(name string) error {
	appPath := filepath.Join(s.appsDir, name)
	if _, err := os.Stat(appPath); os.IsNotExist(err) {
		return fmt.Errorf("app not found")
	}

	indexPath := filepath.Join(appPath, "index.html")
	if _, err := os.Stat(indexPath); os.IsNotExist(err) {
		return fmt.Errorf("app has no index.html")
	}

	if err := os.WriteFile(s.activeFile, []byte(name), 0644); err != nil {
		return fmt.Errorf("failed to set active app: %w", err)
	}

	log.Info().Str("name", name).Msg("App activated")

	// Trigger reload
	select {
	case s.reloadChan <- true:
	default:
	}

	return nil
}

func (s *AppService) DeleteApp(name string) error {
	activeAppBytes, _ := os.ReadFile(s.activeFile)
	activeApp := strings.TrimSpace(string(activeAppBytes))
	
	if name == activeApp {
		os.Remove(s.activeFile)
	}

	appPath := filepath.Join(s.appsDir, name)
	if err := os.RemoveAll(appPath); err != nil {
		return fmt.Errorf("failed to delete app: %w", err)
	}

	log.Info().Str("name", name).Msg("App deleted")
	return nil
}

func (s *AppService) GetActiveApp() (*models.App, error) {
	activeAppBytes, err := os.ReadFile(s.activeFile)
	if err != nil || string(activeAppBytes) == "" {
		return nil, fmt.Errorf("no active app")
	}

	activeApp := strings.TrimSpace(string(activeAppBytes))
	appPath := filepath.Join(s.appsDir, activeApp)
	info, err := os.Stat(appPath)
	if err != nil {
		return nil, fmt.Errorf("active app not found")
	}

	return &models.App{
		Name:     activeApp,
		Path:     appPath,
		Modified: info.ModTime(),
		Active:   true,
	}, nil
}

func (s *AppService) GetActiveAppPath() string {
	activeAppBytes, _ := os.ReadFile(s.activeFile)
	if len(activeAppBytes) == 0 {
		return ""
	}
	activeApp := strings.TrimSpace(string(activeAppBytes))
	return filepath.Join(s.appsDir, activeApp)
}

func extractZip(src, dest string) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer r.Close()

	for _, f := range r.File {
		rc, err := f.Open()
		if err != nil {
			return err
		}
		defer rc.Close()

		path := filepath.Join(dest, f.Name)

		if f.FileInfo().IsDir() {
			os.MkdirAll(path, f.Mode())
			continue
		}

		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}

		outFile, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
		if err != nil {
			return err
		}
		defer outFile.Close()

		_, err = io.Copy(outFile, rc)
		if err != nil {
			return err
		}
	}

	return nil
}

// ValidateAndExtractApp validates and extracts a downloaded ZIP file
func (s *AppService) ValidateAndExtractApp(name string) error {
	zipPath := filepath.Join(s.appsDir, name+".zip")
	
	// Check if ZIP file exists
	if _, err := os.Stat(zipPath); os.IsNotExist(err) {
		return fmt.Errorf("ZIP file not found: %s", zipPath)
	}
	
	// Extract ZIP to app directory
	appPath := filepath.Join(s.appsDir, name)
	if err := os.RemoveAll(appPath); err != nil {
		log.Error().Err(err).Str("path", appPath).Msg("Failed to remove existing app")
	}
	if err := os.MkdirAll(appPath, 0755); err != nil {
		return fmt.Errorf("failed to create app directory: %w", err)
	}
	
	// Extract the ZIP
	if err := extractZip(zipPath, appPath); err != nil {
		os.RemoveAll(appPath)
		return fmt.Errorf("failed to extract ZIP: %w", err)
	}
	
	// Validate index.html exists
	indexPath := filepath.Join(appPath, "index.html")
	if _, err := os.Stat(indexPath); os.IsNotExist(err) {
		os.RemoveAll(appPath)
		return fmt.Errorf("index.html not found in ZIP")
	}
	
	// Clean up ZIP file after successful extraction
	os.Remove(zipPath)
	
	log.Info().Str("page", name).Msg("App validated and extracted successfully")
	return nil
}