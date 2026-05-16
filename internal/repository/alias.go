package repository

import (
	"fmt"
	"sort"
	"time"

	"github.com/dataagent/desktop/internal/model"
)

// AliasRepository handles field alias persistence
type AliasRepository struct {
	db *FileDB
}

// NewAliasRepository creates a new AliasRepository
func NewAliasRepository(db *FileDB) *AliasRepository {
	return &AliasRepository{db: db}
}

// List returns aliases for a connection
func (r *AliasRepository) List(connectionID string) ([]model.FieldAlias, error) {
	ids, err := r.db.List("aliases")
	if err != nil {
		return nil, err
	}

	var aliases []model.FieldAlias
	for _, id := range ids {
		var a model.FieldAlias
		if err := r.db.Load("aliases", id, &a); err == nil && a.ConnectionID == connectionID {
			aliases = append(aliases, a)
		}
	}

	sort.Slice(aliases, func(i, j int) bool {
		if aliases[i].TableName == aliases[j].TableName {
			return aliases[i].ColumnName < aliases[j].ColumnName
		}
		return aliases[i].TableName < aliases[j].TableName
	})

	return aliases, nil
}

// GetByColumn returns an alias for a specific column
func (r *AliasRepository) GetByColumn(connectionID, tableName, columnName string) (*model.FieldAlias, error) {
	aliases, err := r.List(connectionID)
	if err != nil {
		return nil, err
	}

	for _, a := range aliases {
		if a.TableName == tableName && a.ColumnName == columnName {
			return &a, nil
		}
	}

	return nil, fmt.Errorf("alias not found")
}

// Create inserts a new alias
func (r *AliasRepository) Create(alias *model.FieldAlias) error {
	if alias.CreatedAt.IsZero() {
		alias.CreatedAt = time.Now()
	}
	return r.db.Save("aliases", alias.ID, alias)
}

// Delete removes an alias
func (r *AliasRepository) Delete(id string) error {
	return r.db.Delete("aliases", id)
}
