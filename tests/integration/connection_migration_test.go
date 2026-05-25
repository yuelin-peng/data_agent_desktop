package integration

import (
	"path/filepath"
	"testing"

	"github.com/dataagent/desktop/internal/model"
	"github.com/dataagent/desktop/internal/repository"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConnectionMigration(t *testing.T) {
	tmpDir := t.TempDir()

	// Create old FileDB with connections
	fileDB, err := repository.NewFileDB(tmpDir)
	require.NoError(t, err)

	oldRepo := repository.NewConnectionRepository(fileDB)
	oldConn := &model.ConnectionProfile{
		ID:           uuid.New().String(),
		Name:         "Test Connection",
		DbType:       "postgres",
		Host:         "localhost",
		Port:         5432,
		DatabaseName: "testdb",
		Username:     "admin",
		KeyringKey:   "test_key",
	}
	require.NoError(t, oldRepo.Create(oldConn))

	// Create SQLite DB (should trigger migration)
	dbPath := filepath.Join(tmpDir, "test.db")
	sqliteDB, err := repository.NewSQLiteDB(dbPath)
	require.NoError(t, err)
	defer sqliteDB.Close()

	migrations := []repository.Migration{
		{Version: "001", SQL: getConnectionMigrationSchemaSQL()},
	}
	require.NoError(t, sqliteDB.Migrate(migrations))

	sqlRepo := repository.NewConnectionSQLiteRepository(sqliteDB.DB())

	// Simulate migration
	oldConns, _ := oldRepo.List()
	for _, conn := range oldConns {
		err := sqlRepo.Create(&conn)
		require.NoError(t, err)
	}

	// Verify migration
	migrated, err := sqlRepo.List()
	require.NoError(t, err)
	assert.Len(t, migrated, 1)
	assert.Equal(t, oldConn.Name, migrated[0].Name)
	assert.Equal(t, oldConn.Host, migrated[0].Host)
}

func getConnectionMigrationSchemaSQL() string {
	return `CREATE TABLE IF NOT EXISTS connection_profiles (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		db_type TEXT NOT NULL,
		host TEXT NOT NULL,
		port INTEGER,
		database_name TEXT,
		username TEXT,
		keyring_key TEXT NOT NULL,
		sampling_config TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`
}
