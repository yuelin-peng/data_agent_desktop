package integration

import (
	"testing"
	"time"

	"github.com/dataagent/desktop/internal/model"
	"github.com/dataagent/desktop/internal/repository"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChatSessionFlow(t *testing.T) {
	// Create in-memory database
	db := repository.MustNewTestSQLiteDB(t)
	defer db.Close()

	migrations := []repository.Migration{
		{Version: "001", SQL: getIntegrationSchemaSQL()},
	}
	require.NoError(t, db.Migrate(migrations))

	sessionRepo := repository.NewChatSessionRepository(db.DB())
	messageRepo := repository.NewChatMessageRepository(db.DB())
	connRepo := repository.NewConnectionSQLiteRepository(db.DB())

	// Create a connection first
	conn := &model.ConnectionProfile{
		ID:         uuid.New().String(),
		Name:       "Test DB",
		DbType:     "sqlite",
		Host:       "localhost",
		KeyringKey: "test_key",
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
	require.NoError(t, connRepo.Create(conn))

	// Create session
	session := &model.ChatSession{
		ID:           uuid.New().String(),
		Name:         "Integration Test Session",
		ConnectionID: conn.ID,
		CreatedAt:    time.Now(),
	}
	require.NoError(t, sessionRepo.Create(session))

	// Send messages
	for i := 0; i < 5; i++ {
		msg := &model.ChatMessage{
			ID:        uuid.New().String(),
			SessionID: session.ID,
			Role:      "user",
			Content:   "Message " + string(rune('A'+i)),
			Timestamp: time.Now(),
			Sequence:  i,
		}
		require.NoError(t, messageRepo.Create(msg))
	}

	// Verify messages
	messages, err := messageRepo.ListBySession(session.ID, 0, 50)
	require.NoError(t, err)
	assert.Len(t, messages, 5)

	// Soft delete session
	require.NoError(t, sessionRepo.SoftDelete(session.ID))

	// Verify session is hidden
	sessions, err := sessionRepo.ListByConnection(conn.ID)
	require.NoError(t, err)
	assert.Empty(t, sessions)

	// Verify session still exists
	found, err := sessionRepo.Get(session.ID)
	require.NoError(t, err)
	assert.True(t, found.IsDeleted())
}

func getIntegrationSchemaSQL() string {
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
	);`
}
