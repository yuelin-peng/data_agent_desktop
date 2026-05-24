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

func TestMessageWritePerformance(t *testing.T) {
	db := repository.MustNewTestSQLiteDB(t)
	defer db.Close()

	migrations := []repository.Migration{
		{Version: "001", SQL: getPerformanceSchemaSQL()},
	}
	require.NoError(t, db.Migrate(migrations))

	messageRepo := repository.NewChatMessageRepository(db.DB())
	sessionRepo := repository.NewChatSessionRepository(db.DB())

	// Create a session
	session := &model.ChatSession{
		ID:           uuid.New().String(),
		Name:         "Performance Test",
		ConnectionID: uuid.New().String(),
		CreatedAt:    time.Now(),
	}
	require.NoError(t, sessionRepo.Create(session))

	// Measure write latency for 100 messages
	latencies := make([]time.Duration, 100)
	for i := 0; i < 100; i++ {
		msg := &model.ChatMessage{
			ID:        uuid.New().String(),
			SessionID: session.ID,
			Role:      "user",
			Content:   "Performance test message content that is reasonably long to simulate real usage",
			Timestamp: time.Now(),
			Sequence:  i,
		}

		start := time.Now()
		err := messageRepo.Create(msg)
		latencies[i] = time.Since(start)
		require.NoError(t, err)
	}

	// Calculate 95th percentile
	sorted := make([]time.Duration, len(latencies))
	copy(sorted, latencies)
	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[i] > sorted[j] {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}

	p95Index := int(float64(len(sorted)) * 0.95)
	p95Latency := sorted[p95Index]

	t.Logf("Message write latencies - Min: %v, Max: %v, P95: %v", sorted[0], sorted[len(sorted)-1], p95Latency)

	// Assert 95th percentile is under 200ms
	assert.Less(t, p95Latency, 200*time.Millisecond, "95th percentile write latency should be under 200ms")
}

func getPerformanceSchemaSQL() string {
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
	);`
}
