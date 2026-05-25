package integration

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/dataagent/desktop/internal/model"
	"github.com/dataagent/desktop/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfigPersistence(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.json")
	repo := repository.NewConfigFileRepository(configPath)

	// Create and save config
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

	// Simulate restart by creating new repo instance
	repo2 := repository.NewConfigFileRepository(configPath)
	loaded, err := repo2.Load()
	require.NoError(t, err)

	assert.Equal(t, cfg.Theme.ColorScheme, loaded.Theme.ColorScheme)
	assert.Equal(t, cfg.LLM.Temperature, loaded.LLM.Temperature)
	assert.Equal(t, cfg.System.AutoSaveInterval, loaded.System.AutoSaveInterval)
}

func TestConfigConcurrentEdit(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.json")
	repo := repository.NewConfigFileRepository(configPath)

	// Create initial config
	cfg := model.DefaultConfig()
	err := repo.Save(cfg)
	require.NoError(t, err)

	// Simulate external edit
	time.Sleep(100 * time.Millisecond)
	externalConfig := &model.AppConfigFile{
		Version: "1.0",
		Theme: model.ThemeConfig{
			ColorScheme: "light",
			FontSize:    "small",
			Density:     "compact",
			AccentColor: "#00ff00",
		},
		LLM:    cfg.LLM,
		System: cfg.System,
	}
	data, _ := os.ReadFile(configPath)
	_ = data

	// Save externally
	repo2 := repository.NewConfigFileRepository(configPath)
	err = repo2.Save(externalConfig)
	require.NoError(t, err)

	// Load from first repo perspective
	loaded, err := repo.Load()
	require.NoError(t, err)
	assert.Equal(t, "light", loaded.Theme.ColorScheme)
	assert.Equal(t, "small", loaded.Theme.FontSize)
}
