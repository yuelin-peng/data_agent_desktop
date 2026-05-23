package llm

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/dataagent/desktop/internal/model"
)

//go:embed registry_data.json
var registryDataJSON []byte

// RegistryLoader loads and provides access to the free endpoint registry
type RegistryLoader struct {
	entries []model.RegistryEntry
	version string
}

// NewRegistryLoader creates a new registry loader from embedded data
func NewRegistryLoader() (*RegistryLoader, error) {
	var data struct {
		Version   string                `json:"version"`
		Endpoints []model.RegistryEntry `json:"endpoints"`
	}

	if err := json.Unmarshal(registryDataJSON, &data); err != nil {
		return nil, fmt.Errorf("failed to parse registry data: %w", err)
	}

	return &RegistryLoader{
		entries: data.Endpoints,
		version: data.Version,
	}, nil
}

// GetEntries returns all registry entries
func (r *RegistryLoader) GetEntries() []model.RegistryEntry {
	return r.entries
}

// GetVersion returns the registry version
func (r *RegistryLoader) GetVersion() string {
	return r.version
}

// Classify checks if a base URL + model identifier is known in the registry
func (r *RegistryLoader) Classify(baseURL, modelIdentifier string) string {
	for _, entry := range r.entries {
		if entry.BaseURL == baseURL && entry.ModelIdentifier == modelIdentifier {
			return entry.Classification
		}
	}
	return "unknown"
}
