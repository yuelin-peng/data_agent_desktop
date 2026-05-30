package llm

import (
	"testing"
)

func TestDefaultStrategyRegistry(t *testing.T) {
	reg := DefaultStrategyRegistry()
	if reg == nil {
		t.Fatal("DefaultStrategyRegistry returned nil")
	}

	// Check openai-compatible strategy
	strategy, err := reg.Get("openai-compatible")
	if err != nil {
		t.Fatalf("failed to get openai-compatible strategy: %v", err)
	}
	if strategy.ProviderType() != "openai-compatible" {
		t.Errorf("got provider type %s, want openai-compatible", strategy.ProviderType())
	}
	if strategy.DisplayName() != "OpenAI Compatible" {
		t.Errorf("got display name %s, want OpenAI Compatible", strategy.DisplayName())
	}

	// Check local strategy
	strategy, err = reg.Get("local")
	if err != nil {
		t.Fatalf("failed to get local strategy: %v", err)
	}
	if strategy.ProviderType() != "local" {
		t.Errorf("got provider type %s, want local", strategy.ProviderType())
	}
	if strategy.DisplayName() != "Local Model" {
		t.Errorf("got display name %s, want Local Model", strategy.DisplayName())
	}
}

func TestStrategyRegistryGetNotFound(t *testing.T) {
	reg := NewStrategyRegistry()
	_, err := reg.Get("nonexistent")
	if err == nil {
		t.Error("expected error for non-existent strategy, got nil")
	}
}

func TestStrategyRegistryRegister(t *testing.T) {
	reg := NewStrategyRegistry()
	client := NewClient()
	strategy := NewOpenAICompatibleStrategy("test", "Test Strategy", client)

	reg.Register(strategy)

	retrieved, err := reg.Get("test")
	if err != nil {
		t.Fatalf("failed to get registered strategy: %v", err)
	}
	if retrieved.ProviderType() != "test" {
		t.Errorf("got provider type %s, want test", retrieved.ProviderType())
	}
}

func TestStrategyRegistryList(t *testing.T) {
	reg := NewStrategyRegistry()
	client := NewClient()

	reg.Register(NewOpenAICompatibleStrategy("s1", "Strategy 1", client))
	reg.Register(NewOpenAICompatibleStrategy("s2", "Strategy 2", client))

	strategies := reg.List()
	if len(strategies) != 2 {
		t.Errorf("expected 2 strategies, got %d", len(strategies))
	}
}

func TestOpenAICompatibleStrategyCapabilities(t *testing.T) {
	client := NewClient()
	strategy := NewOpenAICompatibleStrategy("test", "Test", client)

	if strategy.SupportsStreaming() {
		t.Error("expected SupportsStreaming to be false")
	}
	if strategy.SupportsFunctionCalling() {
		t.Error("expected SupportsFunctionCalling to be false")
	}
}
