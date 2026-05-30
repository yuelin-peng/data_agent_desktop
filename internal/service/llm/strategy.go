package llm

import (
	"fmt"
)

// LLMStrategy defines the contract for all LLM provider implementations.
type LLMStrategy interface {
	// Provider identification
	ProviderType() string
	DisplayName() string

	// SendChat sends messages to the LLM and returns the response.
	SendChat(config StrategyConfig, messages []ChatMessage, temperature float64, maxTokens int) (*ChatResponse, error)

	// Validation methods
	TestEndpoint(config StrategyConfig) error
	TestEndpointWithAuth(config StrategyConfig) error

	// Capability queries
	SupportsStreaming() bool
	SupportsFunctionCalling() bool
}

// StrategyConfig contains instance-level configuration for an LLM strategy.
type StrategyConfig struct {
	BaseURL         string
	ModelIdentifier string
	APIKey          string
	CustomHeaders   map[string]string
	ExtraParams     map[string]interface{}
}

// StrategyRegistry manages LLM strategy implementations.
type StrategyRegistry struct {
	strategies map[string]LLMStrategy
}

// NewStrategyRegistry creates a new strategy registry.
func NewStrategyRegistry() *StrategyRegistry {
	return &StrategyRegistry{
		strategies: make(map[string]LLMStrategy),
	}
}

// Register adds a strategy to the registry.
func (r *StrategyRegistry) Register(strategy LLMStrategy) {
	r.strategies[strategy.ProviderType()] = strategy
}

// Get returns a strategy by provider type.
func (r *StrategyRegistry) Get(providerType string) (LLMStrategy, error) {
	s, ok := r.strategies[providerType]
	if !ok {
		return nil, fmt.Errorf("strategy not found for provider type: %s", providerType)
	}
	return s, nil
}

// List returns all registered strategies.
func (r *StrategyRegistry) List() []LLMStrategy {
	var result []LLMStrategy
	for _, s := range r.strategies {
		result = append(result, s)
	}
	return result
}

// DefaultStrategyRegistry creates a registry with all built-in strategies.
func DefaultStrategyRegistry() *StrategyRegistry {
	registry := NewStrategyRegistry()
	client := NewClient()
	registry.Register(NewOpenAICompatibleStrategy("openai-compatible", "OpenAI Compatible", client))
	registry.Register(NewOpenAICompatibleStrategy("local", "Local Model", client))
	return registry
}
