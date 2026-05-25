package app

import (
	"fmt"

	"github.com/dataagent/desktop/internal/model"
	"github.com/dataagent/desktop/internal/repository"
)

// SettingsBindings provides Wails bindings for configuration management
type SettingsBindings struct {
	configRepo *repository.ConfigFileRepository
}

// NewSettingsBindings creates a new settings bindings instance
func NewSettingsBindings(configRepo *repository.ConfigFileRepository) *SettingsBindings {
	return &SettingsBindings{configRepo: configRepo}
}

// GetConfig returns the current configuration
func (s *SettingsBindings) GetConfig() (*model.AppConfigFile, error) {
	return s.configRepo.Load()
}

// UpdateConfig updates the configuration and saves to file
func (s *SettingsBindings) UpdateConfig(cfg *model.AppConfigFile) error {
	return s.configRepo.Save(cfg)
}

// UpdateTheme updates only theme settings
func (s *SettingsBindings) UpdateTheme(theme model.ThemeConfig) error {
	cfg, err := s.configRepo.Load()
	if err != nil {
		return err
	}
	cfg.Theme = theme
	return s.configRepo.Save(cfg)
}

// UpdateLLM updates only LLM settings
func (s *SettingsBindings) UpdateLLM(llm model.LLMConfig) error {
	cfg, err := s.configRepo.Load()
	if err != nil {
		return err
	}
	cfg.LLM = llm
	return s.configRepo.Save(cfg)
}

// UpdateSystem updates only system settings
func (s *SettingsBindings) UpdateSystem(system model.SystemConfig) error {
	cfg, err := s.configRepo.Load()
	if err != nil {
		return err
	}
	cfg.System = system
	return s.configRepo.Save(cfg)
}

// ValidateConfig validates a configuration without saving
func (s *SettingsBindings) ValidateConfig(cfg *model.AppConfigFile) error {
	// Validation is done during Save, but we can also validate here
	if cfg.Version == "" {
		return fmt.Errorf("config version is required")
	}
	if cfg.Version != "1.0" {
		return fmt.Errorf("unsupported config version: %s", cfg.Version)
	}
	return nil
}
