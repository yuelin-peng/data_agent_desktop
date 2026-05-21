package core

import (
	"context"
	"database/sql"
	"sync"
	"testing"
	"time"

	"github.com/dataagent/desktop/go-text2sql/config"
	"github.com/dataagent/desktop/go-text2sql/internal/topology"
	"github.com/dataagent/desktop/go-text2sql/pkg/events"
	_ "modernc.org/sqlite"
)

// mockLLM is a test double for the LLM generator
type mockLLM struct {
	fixedSQL string
	err      error
}

func (m *mockLLM) Generate(ctx context.Context, dialect string, query string, schemas map[string]string) (string, error) {
	return m.fixedSQL, m.err
}

func (m *mockLLM) GenerateWithContext(ctx context.Context, dialect string, query string, schemas map[string]string, context string) (string, error) {
	return m.fixedSQL, m.err
}

func TestPipeline_InvalidQuery(t *testing.T) {
	cfg := config.DefaultConfig()
	sm := NewStreamManager()
	p := NewPipeline(cfg, sm)

	sessionID := "test-session-invalid"
	ctx := context.Background()

	p.Execute(ctx, sessionID, nil, "mysql", "")

	stream, ok := sm.GetSession(sessionID)
	if ok {
		// Session should have been closed after error
		select {
		case <-stream.DoneCh:
			// Expected
		case <-time.After(100 * time.Millisecond):
			t.Error("Expected session to close after invalid query")
		}
	}
}

func TestPipeline_QueryTooLong(t *testing.T) {
	cfg := config.DefaultConfig()
	sm := NewStreamManager()
	p := NewPipeline(cfg, sm)

	// Create a query longer than 2048 characters
	longQuery := make([]byte, 3000)
	for i := range longQuery {
		longQuery[i] = 'a'
	}

	sessionID := "test-session-long"
	ctx := context.Background()

	p.Execute(ctx, sessionID, nil, "mysql", string(longQuery))

	// Should error immediately without creating a long-running session
	if sm.ActiveCount() > 0 {
		t.Error("Expected no active sessions after invalid query")
	}
}

func TestPipeline_WithMockedTopology(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Security.MaxRows = 10

	sm := NewStreamManager()
	p := NewPipeline(cfg, sm)

	// Override LLM with mock that returns safe SQL
	p.llm = &mockLLM{fixedSQL: "SELECT id, name FROM users LIMIT 10"}

	// Create a real in-memory SQLite database
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("Failed to open in-memory DB: %v", err)
	}
	defer db.Close()

	// Create test table
	_, err = db.Exec("CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT)")
	if err != nil {
		t.Fatalf("Failed to create table: %v", err)
	}
	_, err = db.Exec("INSERT INTO users (id, name) VALUES (1, 'Alice'), (2, 'Bob')")
	if err != nil {
		t.Fatalf("Failed to insert data: %v", err)
	}

	// Pre-populate topology (skip DB scan since sqlite schema queries are complex)
	p.discovery.graph.Tables["users"] = &topology.TableNode{
		Name: "users",
		Columns: []topology.ColumnNode{
			{Name: "id", DataType: "INTEGER"},
			{Name: "name", DataType: "TEXT"},
		},
	}

	sessionID := "test-session-mock"
	ctx := context.Background()

	var collected []events.StreamEvent
	var collectedMu sync.Mutex
	eventsDone := make(chan struct{})

	// Start collector goroutine that polls for session creation
	go func() {
		defer close(eventsDone)
		// Poll until Execute creates the session
		var stream *SessionStream
		for {
			var ok bool
			stream, ok = sm.GetSession(sessionID)
			if ok {
				break
			}
			time.Sleep(5 * time.Millisecond)
		}

		for event := range stream.EventCh {
			collectedMu.Lock()
			collected = append(collected, event)
			collectedMu.Unlock()
			if event.Event == "complete" || event.Event == "error" {
				return
			}
		}
	}()

	// Execute with real DB
	p.Execute(ctx, sessionID, db, "sqlite", "show all users")

	// Wait for collector to finish or timeout
	select {
	case <-eventsDone:
		// Good
	case <-time.After(2 * time.Second):
		// Timeout is OK, we may have gotten some events
	}

	// Verify we got events
	collectedMu.Lock()
	defer collectedMu.Unlock()

	if len(collected) == 0 {
		t.Error("Expected events but got none")
		return
	}

	hasStatus := false
	hasResult := false
	for _, e := range collected {
		if e.Event == "status" {
			hasStatus = true
		}
		if e.Event == "result" {
			hasResult = true
		}
	}
	if !hasStatus {
		t.Error("Expected at least one status event")
	}
	if !hasResult {
		t.Error("Expected a result event")
	}
}
