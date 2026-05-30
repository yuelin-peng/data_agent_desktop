package model

// ProviderTypeConfig defines the metadata and schema for a provider type.
// Provider types are loaded from external JSON configuration files and describe
// the capabilities, settings schema, and strategy implementation for a database
// or LLM provider.
type ProviderTypeConfig struct {
	ID            string                 `json:"id"`
	Category      string                 `json:"category"` // "db" or "llm"
	DisplayName   string                 `json:"display_name"`
	Description   string                 `json:"description"`
	Schema        map[string]interface{} `json:"schema"`
	DefaultConfig map[string]interface{} `json:"default_config"`
	StrategyImpl  string                 `json:"strategy_impl"`
	IsBuiltin     bool                   `json:"is_builtin"`
	IsEnabled     bool                   `json:"is_enabled"`
}

// ProviderCategory constants for type safety
const (
	ProviderCategoryDB  = "db"
	ProviderCategoryLLM = "llm"
)

// ActiveProviders tracks the user's currently selected providers
type ActiveProviders struct {
	DB  string `json:"db"`
	LLM string `json:"llm"`
}
