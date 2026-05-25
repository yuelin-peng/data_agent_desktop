package repository

import (
	"testing"
	"time"

	"github.com/dataagent/desktop/internal/model"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChatMessageRepository(t *testing.T) {
	db := MustNewTestSQLiteDB(t)
	defer db.Close()

	migrations := []Migration{
		{Version: "001", SQL: getTestSchemaSQL()},
	}
	require.NoError(t, db.Migrate(migrations))

	repo := NewChatMessageRepository(db.DB())
	sessionRepo := NewChatSessionRepository(db.DB())

	// Create a session first
	session := &model.ChatSession{
		ID:           uuid.New().String(),
		Name:         "Test Session",
		ConnectionID: uuid.New().String(),
		CreatedAt:    time.Now(),
	}
	require.NoError(t, sessionRepo.Create(session))

	t.Run("Create and ListBySession", func(t *testing.T) {
		msg := &model.ChatMessage{
			ID:        uuid.New().String(),
			SessionID: session.ID,
			Role:      "user",
			Content:   "Hello world",
			Timestamp: time.Now(),
			Sequence:  0,
		}

		err := repo.Create(msg)
		require.NoError(t, err)

		messages, err := repo.ListBySession(session.ID, 0, 50)
		require.NoError(t, err)
		assert.Len(t, messages, 1)
		assert.Equal(t, "Hello world", messages[0].Content)
	})

	t.Run("Pagination", func(t *testing.T) {
		// Create multiple messages
		for i := 0; i < 10; i++ {
			msg := &model.ChatMessage{
				ID:        uuid.New().String(),
				SessionID: session.ID,
				Role:      "user",
				Content:   "Message " + string(rune('0'+i)),
				Timestamp: time.Now(),
				Sequence:  i + 1,
			}
			require.NoError(t, repo.Create(msg))
		}

		messages, err := repo.ListBySession(session.ID, 0, 5)
		require.NoError(t, err)
		assert.Len(t, messages, 5)

		messages, err = repo.ListBySession(session.ID, 5, 5)
		require.NoError(t, err)
		assert.Len(t, messages, 5)
	})

	t.Run("CountBySession", func(t *testing.T) {
		count, err := repo.CountBySession(session.ID)
		require.NoError(t, err)
		assert.Equal(t, 11, count) // 1 from first test + 10 from pagination test
	})

	t.Run("GetNextSequence", func(t *testing.T) {
		seq, err := repo.GetNextSequence(session.ID)
		require.NoError(t, err)
		assert.Equal(t, 11, seq)
	})
}
