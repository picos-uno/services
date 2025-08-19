package logger

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Logger struct {
	db *sql.DB
	mu sync.Mutex
}

type LogEntry struct {
	ID        int64                  `json:"id"`
	Timestamp time.Time              `json:"timestamp"`
	Level     string                 `json:"level"`
	Category  string                 `json:"category"`
	Message   string                 `json:"message"`
	Source    string                 `json:"source"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

type LogLevel string

const (
	DEBUG   LogLevel = "DEBUG"
	INFO    LogLevel = "INFO"
	WARNING LogLevel = "WARNING"
	ERROR   LogLevel = "ERROR"
	SYSTEM  LogLevel = "SYSTEM"
)

func NewLogger(dbPath string) (*Logger, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	logger := &Logger{
		db: db,
	}

	if err := logger.createTables(); err != nil {
		return nil, fmt.Errorf("failed to create tables: %w", err)
	}

	return logger, nil
}

func (l *Logger) createTables() error {
	// Create table first
	tableQuery := `
	CREATE TABLE IF NOT EXISTS logs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
		level TEXT NOT NULL,
		category TEXT NOT NULL,
		message TEXT NOT NULL,
		source TEXT,
		metadata TEXT
	);`
	
	if _, err := l.db.Exec(tableQuery); err != nil {
		return err
	}

	// Create indexes separately
	indexes := []string{
		"CREATE INDEX IF NOT EXISTS idx_timestamp ON logs(timestamp);",
		"CREATE INDEX IF NOT EXISTS idx_level ON logs(level);",
		"CREATE INDEX IF NOT EXISTS idx_category ON logs(category);",
	}

	for _, idx := range indexes {
		if _, err := l.db.Exec(idx); err != nil {
			return err
		}
	}

	return nil
}

func (l *Logger) Log(level LogLevel, category, source, message string, metadata map[string]interface{}) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	var metadataJSON []byte
	var err error
	if metadata != nil {
		metadataJSON, err = json.Marshal(metadata)
		if err != nil {
			return fmt.Errorf("failed to marshal metadata: %w", err)
		}
	}

	query := `INSERT INTO logs (level, category, source, message, metadata) VALUES (?, ?, ?, ?, ?)`
	_, err = l.db.Exec(query, string(level), category, source, message, string(metadataJSON))
	return err
}

func (l *Logger) Debug(category, source, message string, metadata map[string]interface{}) error {
	return l.Log(DEBUG, category, source, message, metadata)
}

func (l *Logger) Info(category, source, message string, metadata map[string]interface{}) error {
	return l.Log(INFO, category, source, message, metadata)
}

func (l *Logger) Warning(category, source, message string, metadata map[string]interface{}) error {
	return l.Log(WARNING, category, source, message, metadata)
}

func (l *Logger) Error(category, source, message string, metadata map[string]interface{}) error {
	return l.Log(ERROR, category, source, message, metadata)
}

func (l *Logger) System(category, source, message string, metadata map[string]interface{}) error {
	return l.Log(SYSTEM, category, source, message, metadata)
}

type QueryOptions struct {
	StartTime *time.Time
	EndTime   *time.Time
	Level     *string
	Category  *string
	Source    *string
	Limit     int
	Offset    int
}

func (l *Logger) Query(opts QueryOptions) ([]LogEntry, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	query := `SELECT id, timestamp, level, category, source, message, metadata FROM logs WHERE 1=1`
	args := []interface{}{}

	if opts.StartTime != nil {
		query += " AND timestamp >= ?"
		args = append(args, *opts.StartTime)
	}

	if opts.EndTime != nil {
		query += " AND timestamp <= ?"
		args = append(args, *opts.EndTime)
	}

	if opts.Level != nil {
		query += " AND level = ?"
		args = append(args, *opts.Level)
	}

	if opts.Category != nil {
		query += " AND category = ?"
		args = append(args, *opts.Category)
	}

	if opts.Source != nil {
		query += " AND source = ?"
		args = append(args, *opts.Source)
	}

	query += " ORDER BY timestamp DESC"

	if opts.Limit > 0 {
		query += " LIMIT ?"
		args = append(args, opts.Limit)
	} else {
		query += " LIMIT 100" // Default limit
	}

	if opts.Offset > 0 {
		query += " OFFSET ?"
		args = append(args, opts.Offset)
	}

	rows, err := l.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []LogEntry
	for rows.Next() {
		var log LogEntry
		var metadataStr sql.NullString
		
		err := rows.Scan(&log.ID, &log.Timestamp, &log.Level, &log.Category, 
			&log.Source, &log.Message, &metadataStr)
		if err != nil {
			return nil, err
		}

		if metadataStr.Valid && metadataStr.String != "" {
			if err := json.Unmarshal([]byte(metadataStr.String), &log.Metadata); err != nil {
				// Log parsing error but continue
				log.Metadata = map[string]interface{}{
					"parse_error": err.Error(),
					"raw": metadataStr.String,
				}
			}
		}

		logs = append(logs, log)
	}

	return logs, nil
}

func (l *Logger) GetStats() (map[string]interface{}, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	stats := make(map[string]interface{})

	// Total count
	var totalCount int
	err := l.db.QueryRow("SELECT COUNT(*) FROM logs").Scan(&totalCount)
	if err != nil {
		return nil, err
	}
	stats["total_count"] = totalCount

	// Count by level
	levelCounts := make(map[string]int)
	rows, err := l.db.Query("SELECT level, COUNT(*) FROM logs GROUP BY level")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var level string
		var count int
		if err := rows.Scan(&level, &count); err != nil {
			return nil, err
		}
		levelCounts[level] = count
	}
	stats["by_level"] = levelCounts

	// Count by category
	categoryCounts := make(map[string]int)
	rows, err = l.db.Query("SELECT category, COUNT(*) FROM logs GROUP BY category")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var category string
		var count int
		if err := rows.Scan(&category, &count); err != nil {
			return nil, err
		}
		categoryCounts[category] = count
	}
	stats["by_category"] = categoryCounts

	return stats, nil
}

func (l *Logger) Close() error {
	return l.db.Close()
}