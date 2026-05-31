package app

import (
	"fmt"
	"path/filepath"

	"github.com/dataagent/desktop/internal/model"
	"github.com/dataagent/desktop/internal/repository"
	"github.com/dataagent/desktop/internal/service/provider"
)

// ProviderTypeDTO represents a provider type for frontend consumption
type ProviderTypeDTO struct {
	ID            string                 `json:"id"`
	DisplayName   string                 `json:"displayName"`
	Description   string                 `json:"description"`
	Category      string                 `json:"category"`
	Schema        map[string]interface{} `json:"schema"`
	DefaultConfig map[string]interface{} `json:"defaultConfig"`
	IsBuiltin     bool                   `json:"isBuiltin"`
	IsEnabled     bool                   `json:"isEnabled"`
}

// ActiveProvidersDTO represents the currently active providers
type ActiveProvidersDTO struct {
	DBProvider  string `json:"dbProvider"`
	LLMProvider string `json:"llmProvider"`
}

func toProviderTypeDTO(p *model.ProviderTypeConfig) ProviderTypeDTO {
	return ProviderTypeDTO{
		ID:            p.ID,
		DisplayName:   p.DisplayName,
		Description:   p.Description,
		Category:      p.Category,
		Schema:        p.Schema,
		DefaultConfig: p.DefaultConfig,
		IsBuiltin:     p.IsBuiltin,
		IsEnabled:     p.IsEnabled,
	}
}

// ListAvailableDBProviders returns all enabled database provider types
func (a *App) ListAvailableDBProviders() ([]ProviderTypeDTO, error) {
	providers := a.providerRegistry.ListEnabled(model.ProviderCategoryDB)
	dtos := make([]ProviderTypeDTO, 0, len(providers))
	for _, p := range providers {
		dtos = append(dtos, toProviderTypeDTO(p))
	}
	return dtos, nil
}

// ListAvailableLLMProviders returns all enabled LLM provider types
func (a *App) ListAvailableLLMProviders() ([]ProviderTypeDTO, error) {
	providers := a.providerRegistry.ListEnabled(model.ProviderCategoryLLM)
	dtos := make([]ProviderTypeDTO, 0, len(providers))
	for _, p := range providers {
		dtos = append(dtos, toProviderTypeDTO(p))
	}
	return dtos, nil
}

// GetActiveProviders returns the currently active DB and LLM provider types
func (a *App) GetActiveProviders() (*ActiveProvidersDTO, error) {
	cfg, err := a.configFileRepo.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	return &ActiveProvidersDTO{
		DBProvider:  cfg.ActiveProviders.DB,
		LLMProvider: cfg.ActiveProviders.LLM,
	}, nil
}

// SetActiveDBProvider sets the active database provider type
func (a *App) SetActiveDBProvider(providerType string) error {
	if _, err := a.providerRegistry.GetProvider(providerType); err != nil {
		return fmt.Errorf("invalid db provider: %w", err)
	}

	cfg, err := a.configFileRepo.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	cfg.ActiveProviders.DB = providerType
	if err := a.configFileRepo.Save(cfg); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	return nil
}

// SetActiveLLMProvider sets the active LLM provider type
func (a *App) SetActiveLLMProvider(providerType string) error {
	if _, err := a.providerRegistry.GetProvider(providerType); err != nil {
		return fmt.Errorf("invalid llm provider: %w", err)
	}

	cfg, err := a.configFileRepo.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	cfg.ActiveProviders.LLM = providerType
	if err := a.configFileRepo.Save(cfg); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	return nil
}

// ValidateProviderConfig validates a provider configuration against its schema
func (a *App) ValidateProviderConfig(providerType string, config map[string]interface{}) error {
	provider, err := a.providerRegistry.GetProvider(providerType)
	if err != nil {
		return err
	}

	// Check required fields from schema
	if schema, ok := provider.Schema["properties"].(map[string]interface{}); ok {
		if required, ok := provider.Schema["required"].([]interface{}); ok {
			for _, req := range required {
				if key, ok := req.(string); ok {
					if _, exists := config[key]; !exists {
						return fmt.Errorf("missing required field: %s", key)
					}
				}
			}
		}

		// Type checking (basic)
		for key, value := range config {
			if propDef, ok := schema[key].(map[string]interface{}); ok {
				expectedType, _ := propDef["type"].(string)
				if expectedType != "" {
					if !isValidType(value, expectedType) {
						return fmt.Errorf("field %s must be of type %s", key, expectedType)
					}
				}
			}
		}
	}

	return nil
}

// ReloadProviderRegistry forces a reload of provider configurations from disk
func (a *App) ReloadProviderRegistry() error {
	a.providerRegistry = provider.NewRegistry()
	a.providerRegistry.RegisterBuiltinProviders()

	dataDir, err := repository.DataDir()
	if err != nil {
		return fmt.Errorf("failed to get data directory: %w", err)
	}

	providersDir := filepath.Join(dataDir, "providers")
	if err := a.providerRegistry.LoadFromDirectory(providersDir); err != nil {
		return fmt.Errorf("failed to reload providers: %w", err)
	}

	return nil
}

// isValidType performs basic type validation
func isValidType(value interface{}, expectedType string) bool {
	switch expectedType {
	case "string":
		_, ok := value.(string)
		return ok
	case "integer":
		switch value.(type) {
		case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
			return true
		case float64:
			// JSON numbers unmarshal as float64
			v := value.(float64)
			return v == float64(int64(v))
		default:
			return false
		}
	case "number":
		switch value.(type) {
		case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
			return true
		case float32, float64:
			return true
		default:
			return false
		}
	case "boolean":
		_, ok := value.(bool)
		return ok
	default:
		return true
	}
}
