package app

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/dataagent/desktop/internal/model"
	"github.com/dataagent/desktop/internal/repository"
	"github.com/dataagent/desktop/internal/service/llm"
)

// ModelConfigDTO represents a model configuration for frontend consumption
// Sensitive fields (API keys) are NEVER included
type ModelConfigDTO struct {
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	Provider        string            `json:"provider"` // "remote" | "local"
	BaseURL         string            `json:"baseUrl,omitempty"`
	ModelIdentifier string            `json:"modelIdentifier"`
	Classification  string            `json:"classification"` // "free" | "paid" | "local"
	ContextWindow   int               `json:"contextWindow"`
	IsPreconfigured bool              `json:"isPreconfigured"`
	IsEnabled       bool              `json:"isEnabled"`
	RequiresAuth    bool              `json:"requiresAuth"`
	CustomHeaders   map[string]string `json:"customHeaders,omitempty"`
}

// AppModelBindings provides Wails bindings for model management
// These methods are bound to the App struct
type AppModelBindings struct {
	ctx            context.Context
	modelRepo      *repository.ModelConfigRepository
	keyring        *repository.KeyringService
	registryLoader *llm.RegistryLoader
	llmClient      *llm.Client
	activeModelID  string // tracks the user-selected model ID
}

// NewAppModelBindings creates model management bindings
func NewAppModelBindings(
	ctx context.Context,
	modelRepo *repository.ModelConfigRepository,
	keyring *repository.KeyringService,
	registryLoader *llm.RegistryLoader,
	llmClient *llm.Client,
) *AppModelBindings {
	return &AppModelBindings{
		ctx:            ctx,
		modelRepo:      modelRepo,
		keyring:        keyring,
		registryLoader: registryLoader,
		llmClient:      llmClient,
	}
}

// toDTO converts a ModelConfiguration to a DTO (without sensitive fields)
func toDTO(config *model.ModelConfiguration) *ModelConfigDTO {
	dto := &ModelConfigDTO{
		ID:              config.ID,
		Name:            config.Name,
		Provider:        config.Provider,
		BaseURL:         config.BaseURL,
		ModelIdentifier: config.ModelIdentifier,
		Classification:  config.Classification,
		ContextWindow:   config.ContextWindow,
		IsPreconfigured: config.IsPreconfigured,
		IsEnabled:       config.IsEnabled,
		RequiresAuth:    config.RequiresAuth,
	}
	if config.CustomHeaders != "" {
		var headers map[string]string
		if err := json.Unmarshal([]byte(config.CustomHeaders), &headers); err == nil {
			dto.CustomHeaders = headers
		}
	}
	return dto
}

// ListModelConfigurations returns all model configurations
func (b *AppModelBindings) ListModelConfigurations() ([]*ModelConfigDTO, error) {
	configs, err := b.modelRepo.ListEnabled()
	if err != nil {
		return nil, err
	}

	var dtos []*ModelConfigDTO
	for _, config := range configs {
		dtos = append(dtos, toDTO(config))
	}
	return dtos, nil
}

// GetActiveModel returns the currently selected model
func (b *AppModelBindings) GetActiveModel() (*ModelConfigDTO, error) {
	// If user has explicitly selected a model, return it
	if b.activeModelID != "" {
		config, err := b.modelRepo.Get(b.activeModelID)
		if err == nil && config.IsEnabled {
			return toDTO(config), nil
		}
		// If the active model is gone/disabled, fall through
	}
	// Fallback: return the first pre-configured free model
	configs, err := b.modelRepo.ListPreconfigured()
	if err != nil {
		return nil, err
	}
	for _, config := range configs {
		if config.IsEnabled && config.Classification == "free" {
			return toDTO(config), nil
		}
	}
	return nil, nil
}

// SetActiveModel sets the currently selected model for chat
func (b *AppModelBindings) SetActiveModel(modelConfigID string) error {
	config, err := b.modelRepo.Get(modelConfigID)
	if err != nil {
		return err
	}
	if !config.IsEnabled {
		return fmt.Errorf("model is disabled")
	}
	b.activeModelID = modelConfigID
	return nil
}

// AddModelConfiguration creates a new model configuration
func (b *AppModelBindings) AddModelConfiguration(name, provider, baseUrl, modelIdentifier, classification string, contextWindow int, customHeadersJSON string) (*ModelConfigDTO, error) {
	config := &model.ModelConfiguration{
		Name:            name,
		Provider:        provider,
		BaseURL:         baseUrl,
		ModelIdentifier: modelIdentifier,
		Classification:  classification,
		ContextWindow:   contextWindow,
		IsPreconfigured: false,
		IsEnabled:       true,
		RequiresAuth:    classification == "paid",
		CustomHeaders:   customHeadersJSON,
	}

	if err := b.modelRepo.Save(config); err != nil {
		return nil, err
	}

	return toDTO(config), nil
}

// UpdateModelConfiguration updates an existing configuration
func (b *AppModelBindings) UpdateModelConfiguration(id, name, baseUrl, modelIdentifier string, contextWindow int, customHeadersJSON string) (*ModelConfigDTO, error) {
	config, err := b.modelRepo.Get(id)
	if err != nil {
		return nil, err
	}

	config.Name = name
	config.BaseURL = baseUrl
	config.ModelIdentifier = modelIdentifier
	config.ContextWindow = contextWindow
	config.CustomHeaders = customHeadersJSON

	if err := b.modelRepo.Save(config); err != nil {
		return nil, err
	}

	return toDTO(config), nil
}

// DeleteModelConfiguration removes a configuration and its API key
func (b *AppModelBindings) DeleteModelConfiguration(id string) error {
	config, err := b.modelRepo.Get(id)
	if err != nil {
		return err
	}

	// Delete associated API key if exists
	if config.APIKeyKeyringID != "" {
		b.keyring.Delete(config.APIKeyKeyringID)
	}

	if err := b.modelRepo.Delete(id); err != nil {
		return err
	}

	return nil
}

// SetModelAPIKey stores an API key for a paid model configuration
func (b *AppModelBindings) SetModelAPIKey(modelConfigID, apiKey string) error {
	config, err := b.modelRepo.Get(modelConfigID)
	if err != nil {
		return err
	}

	keyringID := fmt.Sprintf("model_%s_apikey", modelConfigID)
	if err := b.keyring.Set(keyringID, apiKey); err != nil {
		return err
	}

	config.APIKeyKeyringID = keyringID
	return b.modelRepo.Save(config)
}

// ValidateModelAPIKey tests an API key against the configured endpoint
func (b *AppModelBindings) ValidateModelAPIKey(modelConfigID string) error {
	config, err := b.modelRepo.Get(modelConfigID)
	if err != nil {
		return err
	}

	if config.APIKeyKeyringID == "" {
		return fmt.Errorf("no API key configured for this model")
	}

	apiKey, err := b.keyring.Get(config.APIKeyKeyringID)
	if err != nil {
		return fmt.Errorf("failed to retrieve API key: %w", err)
	}

	var headers map[string]string
	if config.CustomHeaders != "" {
		_ = json.Unmarshal([]byte(config.CustomHeaders), &headers)
	}

	return b.llmClient.TestEndpointWithAuth(config.BaseURL, apiKey, headers)
}

// RemoveModelAPIKey deletes the stored API key for a configuration
func (b *AppModelBindings) RemoveModelAPIKey(modelConfigID string) error {
	config, err := b.modelRepo.Get(modelConfigID)
	if err != nil {
		return err
	}

	if config.APIKeyKeyringID != "" {
		if err := b.keyring.Delete(config.APIKeyKeyringID); err != nil {
			return err
		}
		config.APIKeyKeyringID = ""
		return b.modelRepo.Save(config)
	}

	return nil
}

// SetModelEnabled enables or disables a configuration
func (b *AppModelBindings) SetModelEnabled(id string, enabled bool) error {
	config, err := b.modelRepo.Get(id)
	if err != nil {
		return err
	}

	config.IsEnabled = enabled
	if err := b.modelRepo.Save(config); err != nil {
		return err
	}

	return nil
}

// DiscoverLocalModels scans for available local models
func (b *AppModelBindings) DiscoverLocalModels() ([]*model.LocalModelInfo, error) {
	// TODO: Implement Ollama detection and generic local endpoint scanning
	return []*model.LocalModelInfo{}, nil
}

// ImportLocalModel creates a ModelConfiguration from a detected local model
func (b *AppModelBindings) ImportLocalModel(name, provider, baseUrl string) (*ModelConfigDTO, error) {
	config := &model.ModelConfiguration{
		Name:            name,
		Provider:        "local",
		BaseURL:         baseUrl,
		ModelIdentifier: name,
		Classification:  "local",
		ContextWindow:   4096,
		IsPreconfigured: false,
		IsEnabled:       true,
		RequiresAuth:    false,
	}

	if err := b.modelRepo.Save(config); err != nil {
		return nil, err
	}

	return toDTO(config), nil
}

// RefreshRegistry updates the local cache of the free endpoint registry
func (b *AppModelBindings) RefreshRegistry() error {
	// For MVP, registry is embedded and refreshed on app startup
	return nil
}

// GetRegistryVersion returns the current registry version
func (b *AppModelBindings) GetRegistryVersion() (string, error) {
	return b.registryLoader.GetVersion(), nil
}

// ClassifyEndpoint checks the registry for a known classification
func (b *AppModelBindings) ClassifyEndpoint(baseUrl, modelIdentifier string) (string, error) {
	classification := b.registryLoader.Classify(baseUrl, modelIdentifier)
	return classification, nil
}

// SwitchModel handles mid-conversation model switching with context preservation
func (b *AppModelBindings) SwitchModel(sessionID, newModelConfigID string) (*model.SwitchModelResult, error) {
	newModel, err := b.modelRepo.Get(newModelConfigID)
	if err != nil {
		return nil, err
	}

	// For MVP, we return success with a warning if context might be large
	// In future iterations, token counting with tiktoken-go would go here
	result := &model.SwitchModelResult{
		Success:       true,
		NewModelID:    newModel.ID,
		ContextTokens: 0, // Would be calculated from conversation history
		MaxTokens:     newModel.ContextWindow,
	}

	// If context window is small, warn user
	if newModel.ContextWindow < 4096 {
		result.Warning = fmt.Sprintf("This model has a smaller context window (%d tokens). Earlier conversation context may be truncated.", newModel.ContextWindow)
	}

	return result, nil
}
