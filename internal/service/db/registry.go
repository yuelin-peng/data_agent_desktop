package db

import (
	"fmt"

	"github.com/dataagent/desktop/internal/model"
	"github.com/dataagent/desktop/internal/service/provider"
)

// ProviderRegistry wraps the shared provider registry with DB-specific helpers.
type ProviderRegistry struct {
	registry *provider.Registry
}

// NewProviderRegistry creates a new DB provider registry wrapper.
func NewProviderRegistry(registry *provider.Registry) *ProviderRegistry {
	return &ProviderRegistry{registry: registry}
}

// GetConnectorType returns the strategy implementation identifier for a given db_type.
func (r *ProviderRegistry) GetConnectorType(dbType string) (string, error) {
	p, err := r.registry.GetProvider(dbType)
	if err != nil {
		return "", err
	}
	if p.Category != model.ProviderCategoryDB {
		return "", fmt.Errorf("provider %s is not a database provider", dbType)
	}
	return p.StrategyImpl, nil
}

// ListAvailableDBTypes returns the IDs of all enabled database providers.
func (r *ProviderRegistry) ListAvailableDBTypes() []string {
	providers := r.registry.ListEnabled(model.ProviderCategoryDB)
	ids := make([]string, 0, len(providers))
	for _, p := range providers {
		ids = append(ids, p.ID)
	}
	return ids
}

// IsValidDBType checks if a db_type is registered and enabled.
func (r *ProviderRegistry) IsValidDBType(dbType string) bool {
	p, err := r.registry.GetProvider(dbType)
	if err != nil {
		return false
	}
	return p.Category == model.ProviderCategoryDB && p.IsEnabled
}
