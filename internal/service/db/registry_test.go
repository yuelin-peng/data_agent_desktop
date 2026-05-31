package db

import (
	"testing"

	"github.com/dataagent/desktop/internal/service/provider"
)

func TestNewProviderRegistry(t *testing.T) {
	providerReg := provider.NewRegistry()
	providerReg.RegisterBuiltinProviders()

	dbReg := NewProviderRegistry(providerReg)
	if dbReg == nil {
		t.Fatal("NewProviderRegistry returned nil")
	}
	if dbReg.registry != providerReg {
		t.Error("registry not set correctly")
	}
}

func TestProviderRegistryGetConnectorType(t *testing.T) {
	providerReg := provider.NewRegistry()
	providerReg.RegisterBuiltinProviders()
	dbReg := NewProviderRegistry(providerReg)

	tests := []struct {
		dbType   string
		expected string
		wantErr  bool
	}{
		{"mysql", "mysql", false},
		{"postgres", "postgres", false},
		{"sqlserver", "sqlserver", false},
		{"sqlite", "sqlite", false},
		{"nonexistent", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.dbType, func(t *testing.T) {
			strategyImpl, err := dbReg.GetConnectorType(tt.dbType)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetConnectorType(%q) error = %v, wantErr %v", tt.dbType, err, tt.wantErr)
				return
			}
			if strategyImpl != tt.expected {
				t.Errorf("GetConnectorType(%q) = %q, want %q", tt.dbType, strategyImpl, tt.expected)
			}
		})
	}
}

func TestProviderRegistryGetConnectorTypeWrongCategory(t *testing.T) {
	providerReg := provider.NewRegistry()
	providerReg.RegisterBuiltinProviders()
	dbReg := NewProviderRegistry(providerReg)

	// Try to get an LLM provider as a DB connector
	_, err := dbReg.GetConnectorType("openai-compatible")
	if err == nil {
		t.Error("expected error when getting LLM provider as DB connector")
	}
}

func TestProviderRegistryListAvailableDBTypes(t *testing.T) {
	providerReg := provider.NewRegistry()
	providerReg.RegisterBuiltinProviders()
	dbReg := NewProviderRegistry(providerReg)

	types := dbReg.ListAvailableDBTypes()
	if len(types) != 4 {
		t.Errorf("expected 4 DB types, got %d", len(types))
	}

	expected := map[string]bool{"mysql": true, "postgres": true, "sqlserver": true, "sqlite": true}
	for _, dbType := range types {
		if !expected[dbType] {
			t.Errorf("unexpected DB type: %s", dbType)
		}
	}
}

func TestProviderRegistryIsValidDBType(t *testing.T) {
	providerReg := provider.NewRegistry()
	providerReg.RegisterBuiltinProviders()
	dbReg := NewProviderRegistry(providerReg)

	if !dbReg.IsValidDBType("mysql") {
		t.Error("mysql should be valid")
	}
	if !dbReg.IsValidDBType("postgres") {
		t.Error("postgres should be valid")
	}
	if dbReg.IsValidDBType("openai-compatible") {
		t.Error("openai-compatible should not be valid as DB type")
	}
	if dbReg.IsValidDBType("nonexistent") {
		t.Error("nonexistent should not be valid")
	}
}

func TestConnectorFactoryFromRegistry(t *testing.T) {
	providerReg := provider.NewRegistry()
	providerReg.RegisterBuiltinProviders()
	dbReg := NewProviderRegistry(providerReg)

	tests := []struct {
		dbType  string
		wantErr bool
	}{
		{"mysql", false},
		{"postgres", false},
		{"sqlserver", false},
		{"sqlite", false},
		{"nonexistent", true},
	}

	for _, tt := range tests {
		t.Run(tt.dbType, func(t *testing.T) {
			connector, err := ConnectorFactoryFromRegistry(tt.dbType, dbReg)
			if (err != nil) != tt.wantErr {
				t.Errorf("ConnectorFactoryFromRegistry(%q) error = %v, wantErr %v", tt.dbType, err, tt.wantErr)
				return
			}
			if !tt.wantErr && connector == nil {
				t.Errorf("ConnectorFactoryFromRegistry(%q) returned nil connector", tt.dbType)
			}
		})
	}
}

func TestConnectorFactoryFromRegistryNilRegistry(t *testing.T) {
	// Should fall back to legacy factory
	connector, err := ConnectorFactoryFromRegistry("mysql", nil)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if connector == nil {
		t.Error("expected connector, got nil")
	}
}
