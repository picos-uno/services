package repository

import (
	"database/sql"
	"time"

	"github.com/picos/display-server/internal/models"
)

type ConfigRepository struct {
	db *sql.DB
}

func NewConfigRepository(db *sql.DB) *ConfigRepository {
	return &ConfigRepository{db: db}
}

// CreateTables creates the config table
func (r *ConfigRepository) CreateTables() error {
	query := `
	CREATE TABLE IF NOT EXISTS config (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		key TEXT UNIQUE NOT NULL,
		value TEXT NOT NULL,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`
	
	_, err := r.db.Exec(query)
	return err
}

// Get retrieves a config value by key
func (r *ConfigRepository) Get(key string) (string, error) {
	var value string
	err := r.db.QueryRow("SELECT value FROM config WHERE key = ?", key).Scan(&value)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return value, err
}

// Set sets a config value
func (r *ConfigRepository) Set(key, value string) error {
	_, err := r.db.Exec(
		"INSERT OR REPLACE INTO config (key, value, updated_at) VALUES (?, ?, ?)",
		key, value, time.Now(),
	)
	return err
}

// GetAll retrieves all config items
func (r *ConfigRepository) GetAll() ([]models.Config, error) {
	rows, err := r.db.Query("SELECT id, key, value, updated_at FROM config")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var configs []models.Config
	for rows.Next() {
		var c models.Config
		err := rows.Scan(&c.ID, &c.Key, &c.Value, &c.UpdatedAt)
		if err != nil {
			continue
		}
		configs = append(configs, c)
	}
	return configs, nil
}

// Delete removes a config item
func (r *ConfigRepository) Delete(key string) error {
	_, err := r.db.Exec("DELETE FROM config WHERE key = ?", key)
	return err
}

// InitDefaults initializes default configuration values if they don't exist
func (r *ConfigRepository) InitDefaults(defaults map[string]string) error {
	for key, value := range defaults {
		// Only set if not already exists
		existing, err := r.Get(key)
		if err != nil {
			return err
		}
		if existing == "" {
			if err := r.Set(key, value); err != nil {
				return err
			}
		}
	}
	return nil
}