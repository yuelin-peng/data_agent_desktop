package provider

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dataagent/desktop/internal/model"
)

// Registry manages provider type configurations loaded from external files.
type Registry struct {
	providers map[string]*model.ProviderTypeConfig
}

// NewRegistry creates an empty provider registry.
func NewRegistry() *Registry {
	return &Registry{
		providers: make(map[string]*model.ProviderTypeConfig),
	}
}

// RegisterBuiltinProviders adds the built-in provider definitions.
// These are hardcoded to ensure the application always has base providers
// even if config files are missing or corrupted.
func (r *Registry) RegisterBuiltinProviders() {
	builtins := []*model.ProviderTypeConfig{
		{
			ID:           "mysql",
			Category:     model.ProviderCategoryDB,
			DisplayName:  "MySQL",
			Description:  "Open-source relational database management system",
			StrategyImpl: "mysql",
			IsBuiltin:    true,
			IsEnabled:    true,
			Schema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"host":     map[string]interface{}{"type": "string"},
					"port":     map[string]interface{}{"type": "integer", "default": 3306},
					"database": map[string]interface{}{"type": "string"},
					"username": map[string]interface{}{"type": "string"},
				},
				"required": []string{"host", "database"},
			},
			DefaultConfig: map[string]interface{}{
				"port": 3306,
			},
		},
		{
			ID:           "postgres",
			Category:     model.ProviderCategoryDB,
			DisplayName:  "PostgreSQL",
			Description:  "Advanced open-source relational database",
			StrategyImpl: "postgres",
			IsBuiltin:    true,
			IsEnabled:    true,
			Schema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"host":     map[string]interface{}{"type": "string"},
					"port":     map[string]interface{}{"type": "integer", "default": 5432},
					"database": map[string]interface{}{"type": "string"},
					"username": map[string]interface{}{"type": "string"},
				},
				"required": []string{"host", "database"},
			},
			DefaultConfig: map[string]interface{}{
				"port": 5432,
			},
		},
		{
			ID:           "sqlserver",
			Category:     model.ProviderCategoryDB,
			DisplayName:  "SQL Server",
			Description:  "Microsoft relational database management system",
			StrategyImpl: "sqlserver",
			IsBuiltin:    true,
			IsEnabled:    true,
			Schema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"host":     map[string]interface{}{"type": "string"},
					"port":     map[string]interface{}{"type": "integer", "default": 1433},
					"database": map[string]interface{}{"type": "string"},
					"username": map[string]interface{}{"type": "string"},
				},
				"required": []string{"host", "database"},
			},
			DefaultConfig: map[string]interface{}{
				"port": 1433,
			},
		},
		{
			ID:           "sqlite",
			Category:     model.ProviderCategoryDB,
			DisplayName:  "SQLite",
			Description:  "Self-contained, serverless SQL database engine",
			StrategyImpl: "sqlite",
			IsBuiltin:    true,
			IsEnabled:    true,
			Schema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"database": map[string]interface{}{"type": "string"},
				},
				"required": []string{"database"},
			},
			DefaultConfig: map[string]interface{}{},
		},
		{
			ID:           "openai-compatible",
			Category:     model.ProviderCategoryLLM,
			DisplayName:  "OpenAI Compatible",
			Description:  "Any provider using the OpenAI API format",
			StrategyImpl: "openai-compatible",
			IsBuiltin:    true,
			IsEnabled:    true,
			Schema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"base_url":         map[string]interface{}{"type": "string"},
					"model_identifier": map[string]interface{}{"type": "string"},
					"temperature":      map[string]interface{}{"type": "number", "default": 0.7},
					"max_tokens":       map[string]interface{}{"type": "integer", "default": 2048},
				},
				"required": []string{"base_url", "model_identifier"},
			},
			DefaultConfig: map[string]interface{}{
				"temperature": 0.7,
				"max_tokens":  2048,
			},
		},
		{
			ID:           "local",
			Category:     model.ProviderCategoryLLM,
			DisplayName:  "Local Model",
			Description:  "Locally hosted model via Ollama, LM Studio, etc.",
			StrategyImpl: "local",
			IsBuiltin:    true,
			IsEnabled:    true,
			Schema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"base_url":         map[string]interface{}{"type": "string"},
					"model_identifier": map[string]interface{}{"type": "string"},
					"temperature":      map[string]interface{}{"type": "number", "default": 0.7},
					"max_tokens":       map[string]interface{}{"type": "integer", "default": 2048},
				},
				"required": []string{"base_url", "model_identifier"},
			},
			DefaultConfig: map[string]interface{}{
				"temperature": 0.7,
				"max_tokens":  2048,
			},
		},
	}

	for _, p := range builtins {
		r.providers[p.ID] = p
	}
}

// LoadFromDirectory scans a directory for provider config files (*.json)
// and loads them into the registry.
func (r *Registry) LoadFromDirectory(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("failed to read provider directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		path := filepath.Join(dir, entry.Name())
		if err := r.LoadFromFile(path); err != nil {
			// Log warning but continue loading other providers
			fmt.Printf("Warning: failed to load provider config %s: %v\n", path, err)
		}
	}

	return nil
}

// LoadFromFile loads a single provider configuration from a JSON file.
func (r *Registry) LoadFromFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	var config model.ProviderTypeConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("invalid JSON: %w", err)
	}

	if err := r.validateConfig(&config); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	r.providers[config.ID] = &config
	return nil
}

// validateConfig ensures a provider config meets minimum requirements
// and does not contain credential fields.
func (r *Registry) validateConfig(config *model.ProviderTypeConfig) error {
	if config.ID == "" {
		return fmt.Errorf("provider id is required")
	}
	if config.Category != model.ProviderCategoryDB && config.Category != model.ProviderCategoryLLM {
		return fmt.Errorf("invalid category: %s", config.Category)
	}
	if config.DisplayName == "" {
		return fmt.Errorf("display_name is required")
	}
	if config.StrategyImpl == "" {
		return fmt.Errorf("strategy_impl is required")
	}

	// Security check: reject configs that contain credential fields
	if config.Schema != nil {
		if r.schemaContainsCredentialFields(config.Schema) {
			return fmt.Errorf("provider schema must not define credential fields")
		}
	}

	return nil
}

// schemaContainsCredentialFields recursively checks if a JSON schema
// defines fields that could hold credentials.
func (r *Registry) schemaContainsCredentialFields(schema map[string]interface{}) bool {
	if props, ok := schema["properties"].(map[string]interface{}); ok {
		for key := range props {
			lower := strings.ToLower(key)
			if lower == "password" || lower == "api_key" || lower == "apikey" ||
				lower == "secret" || lower == "token" || lower == "credential" {
				return true
			}
		}
	}
	return false
}

// GetProvider returns a provider type config by ID.
func (r *Registry) GetProvider(id string) (*model.ProviderTypeConfig, error) {
	p, ok := r.providers[id]
	if !ok {
		return nil, fmt.Errorf("provider not found: %s", id)
	}
	return p, nil
}

// ListProviders returns all providers, optionally filtered by category.
// Pass empty string for category to return all.
func (r *Registry) ListProviders(category string) []*model.ProviderTypeConfig {
	var result []*model.ProviderTypeConfig
	for _, p := range r.providers {
		if category == "" || p.Category == category {
			result = append(result, p)
		}
	}
	return result
}

// ListEnabled returns enabled providers, optionally filtered by category.
func (r *Registry) ListEnabled(category string) []*model.ProviderTypeConfig {
	var result []*model.ProviderTypeConfig
	for _, p := range r.providers {
		if !p.IsEnabled {
			continue
		}
		if category == "" || p.Category == category {
			result = append(result, p)
		}
	}
	return result
}

// RegisterProvider adds a provider at runtime.
func (r *Registry) RegisterProvider(config *model.ProviderTypeConfig) error {
	if err := r.validateConfig(config); err != nil {
		return err
	}
	r.providers[config.ID] = config
	return nil
}

// UnregisterProvider removes a provider from the registry.
func (r *Registry) UnregisterProvider(id string) error {
	if _, ok := r.providers[id]; !ok {
		return fmt.Errorf("provider not found: %s", id)
	}
	delete(r.providers, id)
	return nil
}
