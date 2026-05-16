package repository

import (
	"time"

	"github.com/dataagent/desktop/internal/model"
)

// SchemaRepository handles schema cache persistence
type SchemaRepository struct {
	db *FileDB
}

// NewSchemaRepository creates a new SchemaRepository
func NewSchemaRepository(db *FileDB) *SchemaRepository {
	return &SchemaRepository{db: db}
}

// GetByConnection returns schema cache for a connection
func (r *SchemaRepository) GetByConnection(connectionID string) ([]model.SchemaCache, error) {
	ids, err := r.db.List("schema")
	if err != nil {
		return nil, err
	}

	var items []model.SchemaCache
	for _, id := range ids {
		var s model.SchemaCache
		if err := r.db.Load("schema", id, &s); err == nil && s.ConnectionID == connectionID {
			items = append(items, s)
		}
	}

	return items, nil
}

// Upsert inserts or updates a schema cache entry
func (r *SchemaRepository) Upsert(item *model.SchemaCache) error {
	if item.UpdatedAt.IsZero() {
		item.UpdatedAt = time.Now()
	}
	key := item.ConnectionID + "_" + item.TableName + "_" + item.ColumnName
	return r.db.Save("schema", key, item)
}

// DeleteByConnection removes all schema cache for a connection
func (r *SchemaRepository) DeleteByConnection(connectionID string) error {
	items, err := r.GetByConnection(connectionID)
	if err != nil {
		return err
	}

	for _, item := range items {
		key := item.ConnectionID + "_" + item.TableName + "_" + item.ColumnName
		r.db.Delete("schema", key)
	}
	return nil
}

// GetTableNames returns unique table names for a connection
func (r *SchemaRepository) GetTableNames(connectionID string) ([]string, error) {
	items, err := r.GetByConnection(connectionID)
	if err != nil {
		return nil, err
	}

	tableMap := make(map[string]bool)
	for _, item := range items {
		tableMap[item.TableName] = true
	}

	var names []string
	for name := range tableMap {
		names = append(names, name)
	}
	return names, nil
}
