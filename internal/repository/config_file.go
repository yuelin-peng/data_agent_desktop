package repository

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/dataagent/desktop/internal/model"
	"github.com/fsnotify/fsnotify"
)

// ConfigFileRepository handles JSON config file operations
type ConfigFileRepository struct {
	filePath string
}

// NewConfigFileRepository creates a new config file repository
func NewConfigFileRepository(filePath string) *ConfigFileRepository {
	return &ConfigFileRepository{filePath: filePath}
}

// Load reads and validates the config file
func (r *ConfigFileRepository) Load() (*model.AppConfigFile, error) {
	data, err := os.ReadFile(r.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			// Create default config
			cfg := model.DefaultConfig()
			if err := r.Save(cfg); err != nil {
				return nil, fmt.Errorf("failed to create default config: %w", err)
			}
			return cfg, nil
		}
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Verify checksum if checksum file exists
	checksumPath := r.filePath + ".checksum"
	if checksumData, err := os.ReadFile(checksumPath); err == nil {
		expectedChecksum := strings.TrimSpace(string(checksumData))
		actualChecksum := r.computeChecksum(data)
		if expectedChecksum != actualChecksum {
			// Try to restore from backup
			backup, err := r.restoreFromBackup()
			if err != nil {
				return nil, fmt.Errorf("config file checksum mismatch and no valid backup found: %w", err)
			}
			return backup, fmt.Errorf("config file was corrupted or tampered; restored from backup")
		}
	}

	var cfg model.AppConfigFile
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("invalid JSON in config file: %w", err)
	}

	if err := r.validate(&cfg); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return &cfg, nil
}

// Save writes config atomically with checksum and backup
func (r *ConfigFileRepository) Save(cfg *model.AppConfigFile) error {
	if err := r.validate(cfg); err != nil {
		return err
	}

	// Create backup before write
	if err := r.createBackup(); err != nil {
		return fmt.Errorf("failed to create backup: %w", err)
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	// Write to temp file first
	tempPath := r.filePath + ".tmp"
	if err := os.WriteFile(tempPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write temp config: %w", err)
	}

	// Set owner-only permissions
	if err := r.setPermissions(tempPath); err != nil {
		os.Remove(tempPath)
		return fmt.Errorf("failed to set permissions: %w", err)
	}

	// Atomic rename
	if err := os.Rename(tempPath, r.filePath); err != nil {
		os.Remove(tempPath)
		return fmt.Errorf("failed to rename config file: %w", err)
	}

	// Write checksum
	checksum := r.computeChecksum(data)
	if err := os.WriteFile(r.filePath+".checksum", []byte(checksum), 0600); err != nil {
		return fmt.Errorf("failed to write checksum: %w", err)
	}

	return nil
}

// validate checks config values
func (r *ConfigFileRepository) validate(cfg *model.AppConfigFile) error {
	if cfg.Version == "" {
		return fmt.Errorf("config version is required")
	}
	if cfg.Version != "1.0" {
		return fmt.Errorf("unsupported config version: %s (expected 1.0)", cfg.Version)
	}
	if cfg.System.AutoSaveInterval < 1 {
		return fmt.Errorf("auto_save_interval must be at least 1 second")
	}
	validStartup := map[string]bool{"last_session": true, "new_session": true, "welcome": true}
	if !validStartup[cfg.System.StartupBehavior] {
		return fmt.Errorf("invalid startup_behavior: %s", cfg.System.StartupBehavior)
	}
	validSchemes := map[string]bool{"light": true, "dark": true, "system": true}
	if !validSchemes[cfg.Theme.ColorScheme] {
		return fmt.Errorf("invalid color_scheme: %s", cfg.Theme.ColorScheme)
	}
	// Validate active provider categories if set
	if cfg.ActiveProviders.DB != "" && cfg.ActiveProviders.DB != "postgres" &&
		cfg.ActiveProviders.DB != "mysql" && cfg.ActiveProviders.DB != "sqlserver" &&
		cfg.ActiveProviders.DB != "sqlite" {
		// Allow custom providers - validation will happen at runtime via registry
	}
	if cfg.ActiveProviders.LLM != "" && cfg.ActiveProviders.LLM != "openai-compatible" &&
		cfg.ActiveProviders.LLM != "local" {
		// Allow custom providers - validation will happen at runtime via registry
	}
	return nil
}

// computeChecksum computes SHA-256 checksum of data
func (r *ConfigFileRepository) computeChecksum(data []byte) string {
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

// createBackup creates a timestamped backup, keeping last 10
func (r *ConfigFileRepository) createBackup() error {
	if _, err := os.Stat(r.filePath); os.IsNotExist(err) {
		return nil
	}

	timestamp := time.Now().Format("20060102-150405")
	backupPath := r.filePath + ".bak." + timestamp

	data, err := os.ReadFile(r.filePath)
	if err != nil {
		return err
	}

	if err := os.WriteFile(backupPath, data, 0600); err != nil {
		return err
	}

	// Clean up old backups, keep last 10
	return r.cleanupOldBackups()
}

// cleanupOldBackups removes old backups keeping only the 10 most recent
func (r *ConfigFileRepository) cleanupOldBackups() error {
	dir := filepath.Dir(r.filePath)
	base := filepath.Base(r.filePath)

	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	var backups []string
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), base+".bak.") {
			backups = append(backups, filepath.Join(dir, entry.Name()))
		}
	}

	if len(backups) <= 10 {
		return nil
	}

	// Sort by modification time (oldest first)
	sort.Slice(backups, func(i, j int) bool {
		fi, _ := os.Stat(backups[i])
		fj, _ := os.Stat(backups[j])
		return fi.ModTime().Before(fj.ModTime())
	})

	// Remove oldest backups
	for i := 0; i < len(backups)-10; i++ {
		os.Remove(backups[i])
	}

	return nil
}

// restoreFromBackup restores from the most recent backup
func (r *ConfigFileRepository) restoreFromBackup() (*model.AppConfigFile, error) {
	dir := filepath.Dir(r.filePath)
	base := filepath.Base(r.filePath)

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var backups []string
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), base+".bak.") {
			backups = append(backups, filepath.Join(dir, entry.Name()))
		}
	}

	if len(backups) == 0 {
		return nil, fmt.Errorf("no backups found")
	}

	// Sort by modification time (newest first)
	sort.Slice(backups, func(i, j int) bool {
		fi, _ := os.Stat(backups[i])
		fj, _ := os.Stat(backups[j])
		return fi.ModTime().After(fj.ModTime())
	})

	data, err := os.ReadFile(backups[0])
	if err != nil {
		return nil, err
	}

	var cfg model.AppConfigFile
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	// Restore the backup file
	if err := os.WriteFile(r.filePath, data, 0600); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// setPermissions sets owner-only permissions (0600 on Unix)
func (r *ConfigFileRepository) setPermissions(path string) error {
	return os.Chmod(path, 0600)
}

// FilePath returns the config file path
func (r *ConfigFileRepository) FilePath() string {
	return r.filePath
}

// Watch watches the config file for external changes and calls the callback
func (r *ConfigFileRepository) Watch(onChange func()) error {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("failed to create file watcher: %w", err)
	}

	go func() {
		defer watcher.Close()
		for {
			select {
			case event, ok := <-watcher.Events:
				if !ok {
					return
				}
				if event.Op&fsnotify.Write == fsnotify.Write || event.Op&fsnotify.Create == fsnotify.Create {
					if event.Name == r.filePath {
						time.Sleep(100 * time.Millisecond) // Debounce
						onChange()
					}
				}
			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}
				fmt.Printf("Config file watcher error: %v\n", err)
			}
		}
	}()

	return watcher.Add(r.filePath)
}

// MigrateFromFileDB migrates existing FileDB config entries to JSON config file
func (r *ConfigFileRepository) MigrateFromFileDB(fileDB *FileDB) error {
	// Check if config file already exists
	if _, err := os.Stat(r.filePath); err == nil {
		return nil // Already migrated
	}

	// Read existing config from FileDB
	oldRepo := NewConfigRepository(fileDB)
	colorScheme, _ := oldRepo.Get("theme_color_scheme")
	if colorScheme == "" {
		return nil // No old config to migrate
	}

	cfg := model.DefaultConfig()

	// Migrate theme settings
	if colorScheme, err := oldRepo.Get("theme_color_scheme"); err == nil && colorScheme != "" {
		cfg.Theme.ColorScheme = colorScheme
	}
	if fontSize, err := oldRepo.Get("theme_font_size"); err == nil && fontSize != "" {
		cfg.Theme.FontSize = fontSize
	}

	// Migrate LLM settings
	if model, err := oldRepo.Get("llm_default_model"); err == nil && model != "" {
		cfg.LLM.DefaultModel = model
	}

	// Migrate system settings
	if behavior, err := oldRepo.Get("startup_behavior"); err == nil && behavior != "" {
		cfg.System.StartupBehavior = behavior
	}

	return r.Save(cfg)
}
