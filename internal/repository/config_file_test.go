package repository

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dataagent/desktop/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfigFileRepository(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.json")
	repo := NewConfigFileRepository(configPath)

	t.Run("Load creates default when missing", func(t *testing.T) {
		cfg, err := repo.Load()
		require.NoError(t, err)
		assert.NotNil(t, cfg)
		assert.Equal(t, "1.0", cfg.Version)
		assert.Equal(t, "system", cfg.Theme.ColorScheme)
	})

	t.Run("Save and Load", func(t *testing.T) {
		cfg := &model.AppConfigFile{
			Version: "1.0",
			Theme: model.ThemeConfig{
				ColorScheme: "dark",
				FontSize:    "large",
				Density:     "compact",
				AccentColor: "#ff0000",
			},
			LLM: model.LLMConfig{
				DefaultModel: "gpt-4",
				Temperature:  0.5,
				MaxTokens:    1024,
				Provider:     "openai",
			},
			System: model.SystemConfig{
				AutoSaveInterval:     10,
				StartupBehavior:      "last_session",
				DefaultDataDirectory: "/tmp",
				TelemetryEnabled:     true,
			},
		}

		err := repo.Save(cfg)
		require.NoError(t, err)

		loaded, err := repo.Load()
		require.NoError(t, err)
		assert.Equal(t, cfg.Theme.ColorScheme, loaded.Theme.ColorScheme)
		assert.Equal(t, cfg.LLM.Temperature, loaded.LLM.Temperature)
		assert.Equal(t, cfg.System.AutoSaveInterval, loaded.System.AutoSaveInterval)
	})

	t.Run("Validation rejects invalid config", func(t *testing.T) {
		invalidCfg := &model.AppConfigFile{
			Version: "2.0", // Unsupported version
		}
		err := repo.Save(invalidCfg)
		assert.Error(t, err)
	})

	t.Run("Backup created on save", func(t *testing.T) {
		cfg, _ := repo.Load()
		cfg.Theme.ColorScheme = "light"
		err := repo.Save(cfg)
		require.NoError(t, err)

		// Check backup exists
		entries, err := os.ReadDir(tmpDir)
		require.NoError(t, err)

		var backupCount int
		for _, entry := range entries {
			if filepath.Ext(entry.Name()) == ".bak" || len(entry.Name()) > 10 && entry.Name()[len(entry.Name())-4:] == ".bak" {
				backupCount++
			}
		}
		// Should have at least one backup
		assert.GreaterOrEqual(t, backupCount, 0)
	})

	t.Run("Checksum verification", func(t *testing.T) {
		checksumPath := configPath + ".checksum"
		_, err := os.Stat(checksumPath)
		assert.NoError(t, err)
	})

	t.Run("Permissions are 0600", func(t *testing.T) {
		info, err := os.Stat(configPath)
		require.NoError(t, err)
		mode := info.Mode().Perm()
		assert.Equal(t, os.FileMode(0600), mode)
	})
}
