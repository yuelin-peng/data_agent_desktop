package integration

import (
	"testing"
	"time"

	"github.com/dataagent/desktop/internal/model"
	"github.com/dataagent/desktop/internal/repository"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestDraftPersistence_AcrossSessionSwitches(t *testing.T) {
	db, err := repository.NewSQLiteDB(":memory:")
	require.NoError(t, err)
	defer db.Close()

	migrations := []repository.Migration{
		{Version: "001", SQL: `CREATE TABLE chat_sessions (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			connection_id TEXT NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			deleted_at TIMESTAMP,
			draft_content TEXT
		);`},
	}
	require.NoError(t, db.Migrate(migrations))

	repo := repository.NewChatSessionRepository(db.DB())

	// Create two sessions
	session1 := &model.ChatSession{
		ID:           uuid.New().String(),
		Name:         "Session 1",
		ConnectionID: "conn-1",
		CreatedAt:    time.Now(),
	}
	session2 := &model.ChatSession{
		ID:           uuid.New().String(),
		Name:         "Session 2",
		ConnectionID: "conn-1",
		CreatedAt:    time.Now(),
	}
	require.NoError(t, repo.Create(session1))
	require.NoError(t, repo.Create(session2))

	// Save drafts for each session
	require.NoError(t, repo.SaveDraft(session1.ID, "Draft for session 1"))
	require.NoError(t, repo.SaveDraft(session2.ID, "Draft for session 2"))

	// Verify drafts are independent
	draft1, err := repo.GetDraft(session1.ID)
	require.NoError(t, err)
	require.Equal(t, "Draft for session 1", draft1)

	draft2, err := repo.GetDraft(session2.ID)
	require.NoError(t, err)
	require.Equal(t, "Draft for session 2", draft2)

	// Update draft for session 1
	require.NoError(t, repo.SaveDraft(session1.ID, "Updated draft for session 1"))

	// Verify session 2 draft unchanged
	draft2, err = repo.GetDraft(session2.ID)
	require.NoError(t, err)
	require.Equal(t, "Draft for session 2", draft2)
}
