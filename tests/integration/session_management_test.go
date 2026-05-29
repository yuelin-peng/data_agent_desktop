package integration

import (
	"testing"
	"time"

	"github.com/dataagent/desktop/internal/model"
	"github.com/dataagent/desktop/internal/repository"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestSessionManagement_RenameAndDelete(t *testing.T) {
	db, err := repository.NewSQLiteDB(":memory:")
	require.NoError(t, err)
	defer db.Close()

	// Run migrations
	migrations := []repository.Migration{
		{Version: "001", SQL: `CREATE TABLE chat_sessions (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			connection_id TEXT NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			deleted_at TIMESTAMP,
			draft_content TEXT
		);
		CREATE TABLE connection_profiles (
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
		CREATE TABLE chat_messages (
			id TEXT PRIMARY KEY,
			session_id TEXT NOT NULL,
			role TEXT NOT NULL,
			content TEXT NOT NULL,
			model_id TEXT,
			timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			sequence INTEGER NOT NULL DEFAULT 0
		);`},
	}
	require.NoError(t, db.Migrate(migrations))

	repo := repository.NewChatSessionRepository(db.DB())

	// Create session
	session := &model.ChatSession{
		ID:           uuid.New().String(),
		Name:         "Test Session",
		ConnectionID: "conn-1",
		CreatedAt:    time.Now(),
	}
	require.NoError(t, repo.Create(session))

	// Rename session
	require.NoError(t, repo.UpdateName(session.ID, "Renamed Session"))

	// Verify rename
	updated, err := repo.Get(session.ID)
	require.NoError(t, err)
	require.Equal(t, "Renamed Session", updated.Name)

	// Soft delete session
	require.NoError(t, repo.SoftDelete(session.ID))

	// Verify soft delete - should not appear in list
	sessions, err := repo.ListByConnection("conn-1")
	require.NoError(t, err)
	require.Len(t, sessions, 0)

	// Verify session still exists but is deleted
	deleted, err := repo.Get(session.ID)
	require.NoError(t, err)
	require.NotNil(t, deleted.DeletedAt)
	require.True(t, deleted.IsDeleted())
}
