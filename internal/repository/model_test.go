package repository

import (
	"os"
	"testing"

	"github.com/dataagent/desktop/internal/model"
)

func TestModelConfigRepository_SaveAndGet(t *testing.T) {
	dir, err := os.MkdirTemp("", "model-config-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(dir)

	db, err := NewFileDB(dir)
	if err != nil {
		t.Fatalf("Failed to create file db: %v", err)
	}

	repo := NewModelConfigRepository(db)

	config := &model.ModelConfiguration{
		Name:            "Test Model",
		Provider:        "remote",
		BaseURL:         "https://api.test.com/v1",
		ModelIdentifier: "test-model",
		Classification:  "free",
		ContextWindow:   4096,
		IsPreconfigured: false,
		IsEnabled:       true,
		RequiresAuth:    false,
	}

	if err := repo.Save(config); err != nil {
		t.Fatalf("Failed to save config: %v", err)
	}

	if config.ID == "" {
		t.Fatal("Config ID should be generated")
	}

	retrieved, err := repo.Get(config.ID)
	if err != nil {
		t.Fatalf("Failed to get config: %v", err)
	}

	if retrieved.Name != config.Name {
		t.Fatalf("Expected name %s, got %s", config.Name, retrieved.Name)
	}
}

func TestModelConfigRepository_ListPreconfigured(t *testing.T) {
	dir, err := os.MkdirTemp("", "model-config-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(dir)

	db, err := NewFileDB(dir)
	if err != nil {
		t.Fatalf("Failed to create file db: %v", err)
	}

	repo := NewModelConfigRepository(db)

	// Create pre-configured model
	preconfigured := &model.ModelConfiguration{
		Name:            "Preconfigured Model",
		Provider:        "remote",
		Classification:  "free",
		IsPreconfigured: true,
		IsEnabled:       true,
	}
	repo.Save(preconfigured)

	// Create custom model
	custom := &model.ModelConfiguration{
		Name:            "Custom Model",
		Provider:        "remote",
		Classification:  "paid",
		IsPreconfigured: false,
		IsEnabled:       true,
	}
	repo.Save(custom)

	preconfiguredList, err := repo.ListPreconfigured()
	if err != nil {
		t.Fatalf("Failed to list preconfigured: %v", err)
	}

	if len(preconfiguredList) != 1 {
		t.Fatalf("Expected 1 preconfigured model, got %d", len(preconfiguredList))
	}

	if preconfiguredList[0].Name != "Preconfigured Model" {
		t.Fatalf("Expected 'Preconfigured Model', got %s", preconfiguredList[0].Name)
	}
}

func TestModelConfigRepository_ListEnabled(t *testing.T) {
	dir, err := os.MkdirTemp("", "model-config-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(dir)

	db, err := NewFileDB(dir)
	if err != nil {
		t.Fatalf("Failed to create file db: %v", err)
	}

	repo := NewModelConfigRepository(db)

	// Create enabled model
	enabled := &model.ModelConfiguration{
		Name:      "Enabled Model",
		Provider:  "remote",
		IsEnabled: true,
	}
	repo.Save(enabled)

	// Create disabled model
	disabled := &model.ModelConfiguration{
		Name:      "Disabled Model",
		Provider:  "remote",
		IsEnabled: false,
	}
	repo.Save(disabled)

	enabledList, err := repo.ListEnabled()
	if err != nil {
		t.Fatalf("Failed to list enabled: %v", err)
	}

	if len(enabledList) != 1 {
		t.Fatalf("Expected 1 enabled model, got %d", len(enabledList))
	}

	if enabledList[0].Name != "Enabled Model" {
		t.Fatalf("Expected 'Enabled Model', got %s", enabledList[0].Name)
	}
}

func TestModelConfigRepository_Delete(t *testing.T) {
	dir, err := os.MkdirTemp("", "model-config-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(dir)

	db, err := NewFileDB(dir)
	if err != nil {
		t.Fatalf("Failed to create file db: %v", err)
	}

	repo := NewModelConfigRepository(db)

	config := &model.ModelConfiguration{
		Name:     "Delete Test",
		Provider: "remote",
	}
	repo.Save(config)

	if err := repo.Delete(config.ID); err != nil {
		t.Fatalf("Failed to delete config: %v", err)
	}

	_, err = repo.Get(config.ID)
	if err == nil {
		t.Fatal("Expected error when getting deleted config")
	}
}
