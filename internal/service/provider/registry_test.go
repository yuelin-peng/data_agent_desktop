package provider

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dataagent/desktop/internal/model"
)

func TestNewRegistry(t *testing.T) {
	r := NewRegistry()
	if r == nil {
		t.Fatal("NewRegistry returned nil")
	}
	if r.providers == nil {
		t.Fatal("providers map not initialized")
	}
}

func TestRegisterBuiltinProviders(t *testing.T) {
	r := NewRegistry()
	r.RegisterBuiltinProviders()

	// Check all built-in DB providers are registered
	for _, id := range []string{"mysql", "postgres", "sqlserver", "sqlite"} {
		p, err := r.GetProvider(id)
		if err != nil {
			t.Errorf("built-in DB provider %s not found: %v", id, err)
			continue
		}
		if p.Category != model.ProviderCategoryDB {
			t.Errorf("provider %s has wrong category: got %s, want %s", id, p.Category, model.ProviderCategoryDB)
		}
		if !p.IsBuiltin {
			t.Errorf("provider %s should be builtin", id)
		}
	}

	// Check all built-in LLM providers are registered
	for _, id := range []string{"openai-compatible", "local"} {
		p, err := r.GetProvider(id)
		if err != nil {
			t.Errorf("built-in LLM provider %s not found: %v", id, err)
			continue
		}
		if p.Category != model.ProviderCategoryLLM {
			t.Errorf("provider %s has wrong category: got %s, want %s", id, p.Category, model.ProviderCategoryLLM)
		}
	}
}

func TestGetProvider(t *testing.T) {
	r := NewRegistry()
	r.RegisterBuiltinProviders()

	// Test existing provider
	p, err := r.GetProvider("mysql")
	if err != nil {
		t.Fatalf("failed to get mysql provider: %v", err)
	}
	if p.ID != "mysql" {
		t.Errorf("got provider ID %s, want mysql", p.ID)
	}

	// Test non-existent provider
	_, err = r.GetProvider("nonexistent")
	if err == nil {
		t.Error("expected error for non-existent provider, got nil")
	}
}

func TestListProviders(t *testing.T) {
	r := NewRegistry()
	r.RegisterBuiltinProviders()

	// List all providers
	all := r.ListProviders("")
	if len(all) != 6 {
		t.Errorf("expected 6 providers, got %d", len(all))
	}

	// List DB providers only
	dbProviders := r.ListProviders(model.ProviderCategoryDB)
	if len(dbProviders) != 4 {
		t.Errorf("expected 4 DB providers, got %d", len(dbProviders))
	}

	// List LLM providers only
	llmProviders := r.ListProviders(model.ProviderCategoryLLM)
	if len(llmProviders) != 2 {
		t.Errorf("expected 2 LLM providers, got %d", len(llmProviders))
	}
}

func TestListEnabled(t *testing.T) {
	r := NewRegistry()
	r.RegisterBuiltinProviders()

	// All built-ins are enabled
	enabled := r.ListEnabled("")
	if len(enabled) != 6 {
		t.Errorf("expected 6 enabled providers, got %d", len(enabled))
	}

	// Disable one provider
	mysql, _ := r.GetProvider("mysql")
	mysql.IsEnabled = false

	enabled = r.ListEnabled("")
	if len(enabled) != 5 {
		t.Errorf("expected 5 enabled providers after disabling mysql, got %d", len(enabled))
	}

	// Re-enable for other tests
	mysql.IsEnabled = true
}

func TestLoadFromFile(t *testing.T) {
	r := NewRegistry()

	// Create a temporary provider config file
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "test-provider.json")
	configContent := `{
		"id": "test-db",
		"category": "db",
		"display_name": "Test Database",
		"strategy_impl": "test",
		"is_builtin": false,
		"is_enabled": true
	}`
	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	// Load the config
	if err := r.LoadFromFile(configPath); err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	// Verify it was loaded
	p, err := r.GetProvider("test-db")
	if err != nil {
		t.Fatalf("failed to get test provider: %v", err)
	}
	if p.DisplayName != "Test Database" {
		t.Errorf("got display name %s, want Test Database", p.DisplayName)
	}
}

func TestLoadFromFileInvalid(t *testing.T) {
	r := NewRegistry()

	tmpDir := t.TempDir()

	// Test missing required field
	configPath := filepath.Join(tmpDir, "invalid.json")
	configContent := `{
		"id": "invalid",
		"category": "db"
	}`
	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	if err := r.LoadFromFile(configPath); err == nil {
		t.Error("expected error for missing display_name, got nil")
	}

	// Test invalid category
	configContent = `{
		"id": "invalid",
		"category": "invalid",
		"display_name": "Invalid",
		"strategy_impl": "test"
	}`
	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	if err := r.LoadFromFile(configPath); err == nil {
		t.Error("expected error for invalid category, got nil")
	}

	// Test credential field in schema
	configContent = `{
		"id": "invalid",
		"category": "db",
		"display_name": "Invalid",
		"strategy_impl": "test",
		"schema": {
			"type": "object",
			"properties": {
				"password": {"type": "string"}
			}
		}
	}`
	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	if err := r.LoadFromFile(configPath); err == nil {
		t.Error("expected error for credential field in schema, got nil")
	}
}

func TestLoadFromDirectory(t *testing.T) {
	r := NewRegistry()

	tmpDir := t.TempDir()

	// Create multiple config files
	configs := map[string]string{
		"provider1.json": `{
			"id": "provider1",
			"category": "db",
			"display_name": "Provider 1",
			"strategy_impl": "test",
			"is_enabled": true
		}`,
		"provider2.json": `{
			"id": "provider2",
			"category": "llm",
			"display_name": "Provider 2",
			"strategy_impl": "test",
			"is_enabled": true
		}`,
		"invalid.txt": "not a json file",
	}

	for name, content := range configs {
		path := filepath.Join(tmpDir, name)
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatalf("failed to write %s: %v", name, err)
		}
	}

	if err := r.LoadFromDirectory(tmpDir); err != nil {
		t.Fatalf("failed to load directory: %v", err)
	}

	// Should have loaded 2 providers (skipped .txt file)
	if len(r.providers) != 2 {
		t.Errorf("expected 2 providers, got %d", len(r.providers))
	}

	// Verify provider1
	if _, err := r.GetProvider("provider1"); err != nil {
		t.Errorf("provider1 not found: %v", err)
	}

	// Verify provider2
	if _, err := r.GetProvider("provider2"); err != nil {
		t.Errorf("provider2 not found: %v", err)
	}
}

func TestLoadFromDirectoryNotExist(t *testing.T) {
	r := NewRegistry()

	// Should not error for non-existent directory
	if err := r.LoadFromDirectory("/nonexistent/path/12345"); err != nil {
		t.Errorf("expected no error for non-existent directory, got: %v", err)
	}
}

func TestRegisterAndUnregisterProvider(t *testing.T) {
	r := NewRegistry()

	config := &model.ProviderTypeConfig{
		ID:           "custom",
		Category:     model.ProviderCategoryDB,
		DisplayName:  "Custom Provider",
		StrategyImpl: "custom",
		IsEnabled:    true,
	}

	if err := r.RegisterProvider(config); err != nil {
		t.Fatalf("failed to register provider: %v", err)
	}

	if _, err := r.GetProvider("custom"); err != nil {
		t.Errorf("custom provider not found after registration: %v", err)
	}

	if err := r.UnregisterProvider("custom"); err != nil {
		t.Fatalf("failed to unregister provider: %v", err)
	}

	if _, err := r.GetProvider("custom"); err == nil {
		t.Error("expected error after unregistering provider, got nil")
	}
}
