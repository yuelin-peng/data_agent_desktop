package app

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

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
	APIKeyURL       string            `json:"apiKeyUrl,omitempty"`
	CustomHeaders   map[string]string `json:"customHeaders,omitempty"`
}

// AppModelBindings provides Wails bindings for model management
// These methods are bound to the App struct
type AppModelBindings struct {
	ctx              context.Context
	modelRepo        *repository.ModelConfigRepository
	keyring          repository.Keyring
	registryLoader   *llm.RegistryLoader
	strategyRegistry *llm.StrategyRegistry
	llmClient        *llm.Client
	activeModelID    string // tracks the user-selected model ID
}

// NewAppModelBindings creates model management bindings
func NewAppModelBindings(
	ctx context.Context,
	modelRepo *repository.ModelConfigRepository,
	keyring repository.Keyring,
	registryLoader *llm.RegistryLoader,
	strategyRegistry *llm.StrategyRegistry,
	llmClient *llm.Client,
) *AppModelBindings {
	return &AppModelBindings{
		ctx:              ctx,
		modelRepo:        modelRepo,
		keyring:          keyring,
		registryLoader:   registryLoader,
		strategyRegistry: strategyRegistry,
		llmClient:        llmClient,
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
		APIKeyURL:       config.APIKeyURL,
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
	log.Printf("[DEBUG] DeleteModelConfiguration called with id=%s", id)
	config, err := b.modelRepo.Get(id)
	if err != nil {
		log.Printf("[DEBUG] modelRepo.Get failed: %v", err)
		return err
	}
	log.Printf("[DEBUG] found config: ID=%s, Name=%s, APIKeyKeyringID=%s", config.ID, config.Name, config.APIKeyKeyringID)

	// Delete associated API key if exists
	if config.APIKeyKeyringID != "" {
		if err := b.keyring.Delete(config.APIKeyKeyringID); err != nil {
			log.Printf("[DEBUG] keyring.Delete failed: %v", err)
			// Don't fail deletion if key cleanup fails
		}
	}

	if err := b.modelRepo.Delete(id); err != nil {
		log.Printf("[DEBUG] modelRepo.Delete failed: %v", err)
		return err
	}
	log.Printf("[DEBUG] DeleteModelConfiguration succeeded")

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

	strategyConfig := llm.StrategyConfig{
		BaseURL:       config.BaseURL,
		APIKey:        apiKey,
		CustomHeaders: headers,
	}

	strategy, err := b.strategyRegistry.Get(config.Provider)
	if err != nil {
		// Fallback to direct client for backward compatibility
		return b.llmClient.TestEndpointWithAuth(config.BaseURL, apiKey, headers)
	}
	return strategy.TestEndpointWithAuth(strategyConfig)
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

// DiscoverLocalModels scans for available local models (Ollama, generic local endpoints).
// Returns discovered models that have not yet been imported.
func (b *AppModelBindings) DiscoverLocalModels() ([]*model.LocalModelInfo, error) {
	discovery := llm.NewLocalDiscovery()

	models, err := discovery.DiscoverAll()
	if err != nil {
		log.Printf("[DiscoverLocalModels] Discovery error: %v\n", err)
		return nil, fmt.Errorf("failed to scan for local models: %w", err)
	}

	// Build a set of already-imported local models to filter duplicates
	existing, err := b.modelRepo.List()
	if err != nil {
		log.Printf("[DiscoverLocalModels] Failed to list existing models: %v\n", err)
		return nil, fmt.Errorf("failed to load existing models: %w", err)
	}

	imported := make(map[string]bool)
	for _, config := range existing {
		if config.Provider == "local" {
			imported[config.ModelIdentifier] = true
		}
	}

	var result []*model.LocalModelInfo
	for _, m := range models {
		if !imported[m.Name] {
			result = append(result, m)
		}
	}

	log.Printf("[DiscoverLocalModels] Discovered %d new local model(s)\n", len(result))
	return result, nil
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

// RefreshRegistry validates the embedded registry data and returns its version.
// In the future this may download an updated registry from a remote source.
func (b *AppModelBindings) RefreshRegistry() error {
	version := b.registryLoader.GetVersion()
	if version == "" {
		return fmt.Errorf("registry version is empty")
	}
	entries := b.registryLoader.GetEntries()
	if len(entries) == 0 {
		return fmt.Errorf("registry contains no endpoints")
	}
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

// SwitchModel handles mid-conversation model switching with full validation.
// It verifies the new model is enabled, reachable, and properly configured before switching.
func (b *AppModelBindings) SwitchModel(sessionID, newModelConfigID string) (*model.SwitchModelResult, error) {
	if sessionID == "" {
		return nil, fmt.Errorf("session ID is required")
	}
	if newModelConfigID == "" {
		return nil, fmt.Errorf("new model ID is required")
	}

	newModel, err := b.modelRepo.Get(newModelConfigID)
	if err != nil {
		return nil, fmt.Errorf("model not found: %w", err)
	}
	if !newModel.IsEnabled {
		return nil, fmt.Errorf("model '%s' is disabled", newModel.Name)
	}

	// Verify API key is present if required
	if newModel.RequiresAuth {
		if newModel.APIKeyKeyringID == "" {
			return nil, fmt.Errorf("model '%s' requires an API key but none is configured", newModel.Name)
		}
		_, err := b.keyring.Get(newModel.APIKeyKeyringID)
		if err != nil {
			return nil, fmt.Errorf("failed to retrieve API key for model '%s': %w", newModel.Name, err)
		}
	}

	// Parse custom headers for endpoint test
	var headers map[string]string
	if newModel.CustomHeaders != "" {
		_ = json.Unmarshal([]byte(newModel.CustomHeaders), &headers)
	}

	// Test endpoint reachability before switching
	strategyConfig := llm.StrategyConfig{
		BaseURL:       newModel.BaseURL,
		CustomHeaders: headers,
	}
	if newModel.RequiresAuth {
		strategyConfig.APIKey, _ = b.keyring.Get(newModel.APIKeyKeyringID)
	}

	strategy, err := b.strategyRegistry.Get(newModel.Provider)
	if err != nil {
		// Fallback to direct client for backward compatibility
		if newModel.RequiresAuth {
			apiKey, _ := b.keyring.Get(newModel.APIKeyKeyringID)
			if err := b.llmClient.TestEndpointWithAuth(newModel.BaseURL, apiKey, headers); err != nil {
				return nil, fmt.Errorf("model endpoint unreachable: %w", err)
			}
		} else {
			if err := b.llmClient.TestEndpoint(newModel.BaseURL, headers); err != nil {
				return nil, fmt.Errorf("model endpoint unreachable: %w", err)
			}
		}
	} else {
		if newModel.RequiresAuth {
			if err := strategy.TestEndpointWithAuth(strategyConfig); err != nil {
				return nil, fmt.Errorf("model endpoint unreachable: %w", err)
			}
		} else {
			if err := strategy.TestEndpoint(strategyConfig); err != nil {
				return nil, fmt.Errorf("model endpoint unreachable: %w", err)
			}
		}
	}

	// Remember previous model for comparison
	previousModelID := b.activeModelID
	var previousModel *model.ModelConfiguration
	if previousModelID != "" && previousModelID != newModelConfigID {
		previousModel, _ = b.modelRepo.Get(previousModelID)
	}

	// Actually switch the active model
	if err := b.SetActiveModel(newModelConfigID); err != nil {
		return nil, fmt.Errorf("failed to activate model: %w", err)
	}

	result := &model.SwitchModelResult{
		Success:       true,
		NewModelID:    newModel.ID,
		ContextTokens: 0, // Would require conversation history store for accurate count
		MaxTokens:     newModel.ContextWindow,
	}

	// Build contextual warning messages
	var warnings []string

	if newModel.ContextWindow < 4096 {
		warnings = append(warnings, fmt.Sprintf(
			"This model has a small context window (%d tokens). Earlier conversation context may be truncated.",
			newModel.ContextWindow,
		))
	}

	if previousModel != nil && previousModel.ContextWindow > 0 {
		ratio := float64(newModel.ContextWindow) / float64(previousModel.ContextWindow)
		if ratio < 0.5 {
			warnings = append(warnings, fmt.Sprintf(
				"Context window is %.0f%% smaller than the previous model (%d → %d tokens).",
				ratio*100, previousModel.ContextWindow, newModel.ContextWindow,
			))
		}
	}

	if newModel.RequiresAuth && newModel.Classification == "paid" {
		warnings = append(warnings, "This is a paid model. Usage will incur charges.")
	}

	if newModel.Provider == "local" {
		warnings = append(warnings, "This is a local model. Make sure it is running before sending messages.")
	}

	if len(warnings) > 0 {
		result.Warning = strings.Join(warnings, " ")
	}

	log.Printf("[SwitchModel] Switched session %s to model %s (%s)\n", sessionID, newModel.Name, newModel.ID)
	return result, nil
}
