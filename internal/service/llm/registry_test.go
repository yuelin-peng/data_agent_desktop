package llm

import (
	"testing"
)

func TestNewRegistryLoader(t *testing.T) {
	loader, err := NewRegistryLoader()
	if err != nil {
		t.Fatalf("Failed to create registry loader: %v", err)
	}

	if loader == nil {
		t.Fatal("Registry loader should not be nil")
	}
}

func TestRegistryLoader_GetEntries(t *testing.T) {
	loader, err := NewRegistryLoader()
	if err != nil {
		t.Fatalf("Failed to create registry loader: %v", err)
	}

	entries := loader.GetEntries()
	if len(entries) == 0 {
		t.Fatal("Registry should have entries")
	}

	// Verify at least one free endpoint exists
	foundFree := false
	for _, entry := range entries {
		if entry.Classification == "free" {
			foundFree = true
			break
		}
	}
	if !foundFree {
		t.Fatal("Registry should contain at least one free endpoint")
	}
}

func TestRegistryLoader_GetVersion(t *testing.T) {
	loader, err := NewRegistryLoader()
	if err != nil {
		t.Fatalf("Failed to create registry loader: %v", err)
	}

	version := loader.GetVersion()
	if version == "" {
		t.Fatal("Registry version should not be empty")
	}
}

func TestRegistryLoader_Classify(t *testing.T) {
	loader, err := NewRegistryLoader()
	if err != nil {
		t.Fatalf("Failed to create registry loader: %v", err)
	}

	entries := loader.GetEntries()
	if len(entries) == 0 {
		t.Fatal("Registry should have entries for classify test")
	}

	// Test known endpoint
	entry := entries[0]
	classification := loader.Classify(entry.BaseURL, entry.ModelIdentifier)
	if classification != entry.Classification {
		t.Fatalf("Expected classification %s, got %s", entry.Classification, classification)
	}

	// Test unknown endpoint
	classification = loader.Classify("https://unknown.example.com", "unknown-model")
	if classification != "unknown" {
		t.Fatalf("Expected 'unknown' for unregistered endpoint, got %s", classification)
	}
}
