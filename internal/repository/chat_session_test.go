package repository

import (
	"testing"
	"time"

	"github.com/dataagent/desktop/internal/model"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChatSessionRepository(t *testing.T) {
	db := MustNewTestSQLiteDB(t)
	defer db.Close()

	// Run migration
	migrations := []Migration{
		{Version: "001", SQL: getTestSchemaSQL()},
	}
	require.NoError(t, db.Migrate(migrations))

	repo := NewChatSessionRepository(db.DB())

	t.Run("Create and Get", func(t *testing.T) {
		session := &model.ChatSession{
			ID:           uuid.New().String(),
			Name:         "Test Session",
			ConnectionID: uuid.New().String(),
			CreatedAt:    time.Now(),
		}

		err := repo.Create(session)
		require.NoError(t, err)

		found, err := repo.Get(session.ID)
		require.NoError(t, err)
		assert.Equal(t, session.Name, found.Name)
		assert.Equal(t, session.ConnectionID, found.ConnectionID)
	})

	t.Run("Search", func(t *testing.T) {
		sessions, err := repo.Search("Test")
		require.NoError(t, err)
		assert.Len(t, sessions, 1)
	})

	t.Run("SoftDelete", func(t *testing.T) {
		session := &model.ChatSession{
			ID:           uuid.New().String(),
			Name:         "To Delete",
			ConnectionID: uuid.New().String(),
			CreatedAt:    time.Now(),
		}
		err := repo.Create(session)
		require.NoError(t, err)

		err = repo.SoftDelete(session.ID)
		require.NoError(t, err)

		// Should not appear in list
		sessions, err := repo.ListByConnection(session.ConnectionID)
		require.NoError(t, err)
		assert.Empty(t, sessions)
	})

	t.Run("UpdateName", func(t *testing.T) {
		session := &model.ChatSession{
			ID:           uuid.New().String(),
			Name:         "Old Name",
			ConnectionID: uuid.New().String(),
			CreatedAt:    time.Now(),
		}
		err := repo.Create(session)
		require.NoError(t, err)

		err = repo.UpdateName(session.ID, "New Name")
		require.NoError(t, err)

		found, err := repo.Get(session.ID)
		require.NoError(t, err)
		assert.Equal(t, "New Name", found.Name)
	})
}

func getTestSchemaSQL() string {
	return `CREATE TABLE IF NOT EXISTS chat_sessions (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		connection_id TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		deleted_at TIMESTAMP
	);
	CREATE TABLE IF NOT EXISTS chat_messages (
		id TEXT PRIMARY KEY,
		session_id TEXT NOT NULL,
		role TEXT NOT NULL CHECK(role IN ('user', 'assistant')),
		content TEXT NOT NULL,
		model_id TEXT,
		timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		sequence INTEGER NOT NULL DEFAULT 0
	);
	CREATE TABLE IF NOT EXISTS connection_profiles (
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
	);
	CREATE TABLE IF NOT EXISTS audit_logs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		event_type TEXT NOT NULL,
		details_json TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`
}
