package repository

// ConfigRepository handles application configuration persistence
type ConfigRepository struct {
	db *FileDB
}

// NewConfigRepository creates a new ConfigRepository
func NewConfigRepository(db *FileDB) *ConfigRepository {
	return &ConfigRepository{db: db}
}

// Get retrieves a config value
func (r *ConfigRepository) Get(key string) (string, error) {
	var value string
	if err := r.db.Load("config", key, &value); err != nil {
		return "", nil
	}
	return value, nil
}

// Set stores a config value
func (r *ConfigRepository) Set(key, value string) error {
	return r.db.Save("config", key, value)
}
