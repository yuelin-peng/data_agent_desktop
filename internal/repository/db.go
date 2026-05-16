package repository

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// FileDB provides simple JSON file-based storage
type FileDB struct {
	dataDir string
	mu      sync.RWMutex
}

// NewFileDB creates a new file database
func NewFileDB(dataDir string) (*FileDB, error) {
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}
	return &FileDB{dataDir: dataDir}, nil
}

// Save writes data to a JSON file
func (db *FileDB) Save(collection, id string, data interface{}) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	dir := filepath.Join(db.dataDir, collection)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	filePath := filepath.Join(dir, id+".json")
	bytes, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filePath, bytes, 0644)
}

// Load reads data from a JSON file
func (db *FileDB) Load(collection, id string, data interface{}) error {
	db.mu.RLock()
	defer db.mu.RUnlock()

	filePath := filepath.Join(db.dataDir, collection, id+".json")
	bytes, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	return json.Unmarshal(bytes, data)
}

// Delete removes a JSON file
func (db *FileDB) Delete(collection, id string) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	filePath := filepath.Join(db.dataDir, collection, id+".json")
	return os.Remove(filePath)
}

// List returns all IDs in a collection
func (db *FileDB) List(collection string) ([]string, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	dir := filepath.Join(db.dataDir, collection)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, err
	}

	var ids []string
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".json" {
			ids = append(ids, entry.Name()[:len(entry.Name())-5])
		}
	}

	return ids, nil
}

// ListAll loads all items in a collection
func (db *FileDB) ListAll(collection string, factory func() interface{}) ([]interface{}, error) {
	ids, err := db.List(collection)
	if err != nil {
		return nil, err
	}

	var items []interface{}
	for _, id := range ids {
		item := factory()
		if err := db.Load(collection, id, item); err == nil {
			items = append(items, item)
		}
	}

	return items, nil
}

// GetDataDir returns the data directory path
func (db *FileDB) GetDataDir() string {
	return db.dataDir
}

// DataDir returns the application data directory
func DataDir() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	dataDir := filepath.Join(homeDir, ".dataagent")
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return "", err
	}

	return dataDir, nil
}
