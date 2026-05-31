package app

import (
	"fmt"
	"log"
	"time"

	"github.com/dataagent/desktop/internal/model"
	"github.com/dataagent/desktop/internal/service/db"
	"github.com/google/uuid"
)

// ConnectionBindings implements Wails bindings for connection management
func (a *App) ConnectionBindings() {}

// ConnectionList returns all saved connections
func (a *App) ConnectionList() ([]model.ConnectionProfileDTO, error) {
	profiles, err := a.connectionRepo.List()
	if err != nil {
		return nil, model.NewError(model.ErrCodeBadGateway,
			"Failed to load connections", err.Error())
	}

	dtos := make([]model.ConnectionProfileDTO, 0)
	for _, p := range profiles {
		dtos = append(dtos, profileToDTO(p))
	}
	return dtos, nil
}

// ConnectionCreate creates a new connection profile
func (a *App) ConnectionCreate(profile model.ConnectionProfileDTO) (model.ConnectionProfileDTO, error) {
	if err := a.validateConnectionProfile(profile); err != nil {
		return model.ConnectionProfileDTO{}, err
	}

	if profile.ID == "" {
		profile.ID = uuid.New().String()
	}

	entity := model.ConnectionProfile{
		ID:           profile.ID,
		Name:         profile.Name,
		DbType:       profile.DbType,
		Host:         profile.Host,
		Port:         profile.Port,
		DatabaseName: profile.DatabaseName,
		Username:     profile.Username,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	// Store password in keyring if provided
	if profile.Password != "" {
		key := a.keyring.GenerateKeyringKey(entity.ID)
		entity.KeyringKey = key
		if err := a.keyring.Set(key, profile.Password); err != nil {
			return model.ConnectionProfileDTO{}, model.NewError(model.ErrCodeBadGateway,
				"Failed to store credentials", err.Error())
		}
	}

	if err := a.connectionRepo.Create(&entity); err != nil {
		return model.ConnectionProfileDTO{}, model.NewError(model.ErrCodeBadGateway,
			"Failed to save connection", err.Error())
	}

	// Also save to SQLite for chat session compatibility
	if err := a.connectionSQLRepo.Create(&entity); err != nil {
		log.Printf("Warning: failed to save connection to SQLite: %v", err)
	}

	return profileToDTO(entity), nil
}

// ConnectionTest tests a database connection
func (a *App) ConnectionTest(profile model.ConnectionProfileDTO) (model.ConnectionTestResult, error) {
	if err := a.validateConnectionProfile(profile); err != nil {
		return model.ConnectionTestResult{Success: false, Message: err.Error()}, nil
	}

	registry := db.NewProviderRegistry(a.providerRegistry)
	connector, err := db.ConnectorFactoryFromRegistry(profile.DbType, registry)
	if err != nil {
		return model.ConnectionTestResult{Success: false, Message: err.Error()}, nil
	}

	password := profile.Password
	if password == "" && profile.ID != "" {
		// Try to get password from keyring for existing connection
		if existing, err := a.connectionRepo.Get(profile.ID); err == nil {
			pw, _ := a.keyring.Get(existing.KeyringKey)
			password = pw
		}
	}

	latency, err := db.TestConnection(connector, profile.Host, profile.Port, profile.DatabaseName, profile.Username, password)
	if err != nil {
		return model.ConnectionTestResult{
			Success: false,
			Message: fmt.Sprintf("Connection failed: %v", err),
		}, nil
	}

	return model.ConnectionTestResult{
		Success:   true,
		Message:   "Connection successful",
		LatencyMs: int(latency.Milliseconds()),
	}, nil
}

// ConnectionDelete removes a connection profile
func (a *App) ConnectionDelete(id string) error {
	profile, err := a.connectionRepo.Get(id)
	if err != nil {
		return model.NewError(model.ErrCodeNotFound,
			"Connection not found", err.Error())
	}

	// Remove password from keyring
	if profile.KeyringKey != "" {
		_ = a.keyring.Delete(profile.KeyringKey)
	}

	// Remove cached schema
	_ = a.schemaRepo.DeleteByConnection(id)

	if err := a.connectionRepo.Delete(id); err != nil {
		return model.NewError(model.ErrCodeBadGateway,
			"Failed to delete connection", err.Error())
	}

	// Also delete from SQLite if exists
	_ = a.connectionSQLRepo.Delete(id)

	return nil
}

// UpdateConnectionPassword updates a connection's password with credential rotation
func (a *App) UpdateConnectionPassword(connectionID, newPassword string) error {
	profile, err := a.connectionSQLRepo.Get(connectionID)
	if err != nil {
		return model.NewError(model.ErrCodeNotFound,
			"Connection not found", err.Error())
	}

	// Generate new keyring key
	newKey := a.keyring.GenerateKeyringKey(connectionID + "_" + fmt.Sprintf("%d", time.Now().Unix()))
	oldKey := profile.KeyringKey

	// Store new password
	if err := a.keyring.Set(newKey, newPassword); err != nil {
		return model.NewError(model.ErrCodeBadGateway,
			"Failed to store new password", err.Error())
	}

	// Update profile with new key
	profile.KeyringKey = newKey
	if err := a.connectionSQLRepo.Update(profile); err != nil {
		// Rollback: delete new password
		_ = a.keyring.Delete(newKey)
		return model.NewError(model.ErrCodeBadGateway,
			"Failed to update connection", err.Error())
	}

	// Schedule old credential deletion (within 24 hours or on next restart)
	go func() {
		time.Sleep(24 * time.Hour)
		_ = a.keyring.Delete(oldKey)
	}()

	return nil
}

// ConnectionGetSchema retrieves schema for a connection
func (a *App) ConnectionGetSchema(id string) (map[string]interface{}, error) {
	profile, err := a.connectionRepo.Get(id)
	if err != nil {
		return nil, model.NewError(model.ErrCodeNotFound,
			"Connection not found", err.Error())
	}

	// Try cached schema first
	cached, err := a.schemaRepo.GetByConnection(id)
	if err == nil && len(cached) > 0 {
		return schemaCacheToMap(cached), nil
	}

	// Connect and harvest schema
	password, _ := a.keyring.Get(profile.KeyringKey)

	registry := db.NewProviderRegistry(a.providerRegistry)
	connector, err := db.ConnectorFactoryFromRegistry(profile.DbType, registry)
	if err != nil {
		return nil, model.NewError(model.ErrCodeBadRequest,
			"Unsupported database type", err.Error())
	}

	sqlDB, err := connector.Connect(profile.Host, profile.Port, profile.DatabaseName, profile.Username, password)
	if err != nil {
		return nil, model.NewError(model.ErrCodeBadGateway,
			"Failed to connect to database", err.Error())
	}
	defer sqlDB.Close()

	schema, err := a.harvester.Harvest(sqlDB, connector.Dialect())
	if err != nil {
		return nil, model.NewError(model.ErrCodeBadGateway,
			"Failed to harvest schema", err.Error())
	}

	// Cache schema
	for _, s := range schema {
		cache := model.SchemaCache{
			ConnectionID: id,
			TableName:    s.TableName,
			ColumnName:   s.ColumnName,
			DataType:     s.DataType,
			Comment:      s.Comment,
			UpdatedAt:    time.Now(),
		}
		_ = a.schemaRepo.Upsert(&cache)
	}

	return schemaInfoToMap(schema), nil
}

func profileToDTO(p model.ConnectionProfile) model.ConnectionProfileDTO {
	return model.ConnectionProfileDTO{
		ID:           p.ID,
		Name:         p.Name,
		DbType:       p.DbType,
		Host:         p.Host,
		Port:         p.Port,
		DatabaseName: p.DatabaseName,
		Username:     p.Username,
	}
}

func (a *App) validateConnectionProfile(p model.ConnectionProfileDTO) error {
	if p.Name == "" {
		return model.NewError(model.ErrCodeBadRequest, "Connection name is required", "")
	}
	if p.DbType == "" {
		return model.NewError(model.ErrCodeBadRequest, "Database type is required", "")
	}
	if a.providerRegistry != nil {
		dbRegistry := db.NewProviderRegistry(a.providerRegistry)
		if !dbRegistry.IsValidDBType(p.DbType) {
			return model.NewError(model.ErrCodeBadRequest, "Invalid database type", p.DbType)
		}
	} else {
		// Fallback to hardcoded validation if registry not initialized
		validTypes := map[string]bool{"mysql": true, "postgres": true, "sqlserver": true, "sqlite": true}
		if !validTypes[p.DbType] {
			return model.NewError(model.ErrCodeBadRequest, "Invalid database type", p.DbType)
		}
	}
	if p.DatabaseName == "" {
		return model.NewError(model.ErrCodeBadRequest, "Database name is required", "")
	}
	if p.DbType != "sqlite" {
		if p.Host == "" {
			return model.NewError(model.ErrCodeBadRequest, "Host is required", "")
		}
	}
	return nil
}

func schemaCacheToMap(cached []model.SchemaCache) map[string]interface{} {
	tables := make(map[string][]map[string]string)
	for _, c := range cached {
		tables[c.TableName] = append(tables[c.TableName], map[string]string{
			"column":   c.ColumnName,
			"dataType": c.DataType,
			"comment":  c.Comment,
		})
	}
	return map[string]interface{}{"tables": tables}
}

func schemaInfoToMap(schema []db.SchemaInfo) map[string]interface{} {
	tables := make(map[string][]map[string]string)
	for _, s := range schema {
		tables[s.TableName] = append(tables[s.TableName], map[string]string{
			"column":   s.ColumnName,
			"dataType": s.DataType,
			"comment":  s.Comment,
		})
	}
	return map[string]interface{}{"tables": tables}
}
