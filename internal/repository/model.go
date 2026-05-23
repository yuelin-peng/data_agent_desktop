package repository

import (
	"fmt"
	"time"

	"github.com/dataagent/desktop/internal/model"
	"github.com/google/uuid"
)

// ModelConfigRepository provides persistence for model configurations
type ModelConfigRepository struct {
	db *FileDB
}

// NewModelConfigRepository creates a new model config repository
func NewModelConfigRepository(db *FileDB) *ModelConfigRepository {
	return &ModelConfigRepository{db: db}
}

// Save persists a model configuration
func (r *ModelConfigRepository) Save(config *model.ModelConfiguration) error {
	if config.ID == "" {
		config.ID = uuid.New().String()
		config.CreatedAt = time.Now()
	}
	config.UpdatedAt = time.Now()
	return r.db.Save("models", config.ID, config)
}

// Get retrieves a model configuration by ID
func (r *ModelConfigRepository) Get(id string) (*model.ModelConfiguration, error) {
	var config model.ModelConfiguration
	if err := r.db.Load("models", id, &config); err != nil {
		return nil, fmt.Errorf("model configuration not found: %w", err)
	}
	return &config, nil
}

// List returns all model configurations
func (r *ModelConfigRepository) List() ([]*model.ModelConfiguration, error) {
	ids, err := r.db.List("models")
	if err != nil {
		return nil, err
	}

	var configs []*model.ModelConfiguration
	for _, id := range ids {
		config, err := r.Get(id)
		if err == nil {
			configs = append(configs, config)
		}
	}
	return configs, nil
}

// Delete removes a model configuration
func (r *ModelConfigRepository) Delete(id string) error {
	return r.db.Delete("models", id)
}

// ListPreconfigured returns only pre-configured model configurations
func (r *ModelConfigRepository) ListPreconfigured() ([]*model.ModelConfiguration, error) {
	all, err := r.List()
	if err != nil {
		return nil, err
	}

	var preconfigured []*model.ModelConfiguration
	for _, config := range all {
		if config.IsPreconfigured {
			preconfigured = append(preconfigured, config)
		}
	}
	return preconfigured, nil
}

// ListEnabled returns only enabled model configurations
func (r *ModelConfigRepository) ListEnabled() ([]*model.ModelConfiguration, error) {
	all, err := r.List()
	if err != nil {
		return nil, err
	}

	var enabled []*model.ModelConfiguration
	for _, config := range all {
		if config.IsEnabled {
			enabled = append(enabled, config)
		}
	}
	return enabled, nil
}
