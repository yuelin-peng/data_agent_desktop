package text2sql

import (
	"testing"
	"time"

	"github.com/dataagent/desktop/internal/service/text2sql/pkg/events"
)

func TestStreamManager_EventOrder(t *testing.T) {
	sm := NewStreamManager()
	sessionID := "test-order"

	sm.CreateSession(sessionID)
	defer sm.CloseSession(sessionID)

	// Emit events in pipeline order
	sm.EmitStatus(sessionID, "discovery", "Analyzing...")
	sm.EmitTables(sessionID, []string{"users", "orders"}, map[string]float64{"users": 0.9, "orders": 0.8})
	sm.EmitSQL(sessionID, "SELECT * FROM users", false)
	sm.EmitResult(sessionID, events.ResultPayload{
		Headers:         []events.ColumnHeader{{Key: "id", DisplayName: "ID", DataType: "number"}},
		Rows:            []map[string]interface{}{{"id": 1}},
		ExecutionTimeMs: 100,
		HasMore:         false,
	})
	sm.EmitComplete(sessionID, "success", 500)

	stream, ok := sm.GetSession(sessionID)
	if !ok {
		t.Fatal("Expected session to exist")
	}

	expectedEvents := []string{"status", "tables", "sql", "result", "complete"}
	for i, expected := range expectedEvents {
		select {
		case event := <-stream.EventCh:
			if event.Event != expected {
				t.Errorf("Event %d: expected %s, got %s", i, expected, event.Event)
			}
		case <-time.After(100 * time.Millisecond):
			t.Fatalf("Timeout waiting for event %d (%s)", i, expected)
		}
	}
}

func TestStreamManager_SessionIsolation(t *testing.T) {
	sm := NewStreamManager()

	session1 := "session-1"
	session2 := "session-2"

	sm.CreateSession(session1)
	sm.CreateSession(session2)
	defer sm.CloseSession(session1)
	defer sm.CloseSession(session2)

	// Emit to session 1
	sm.EmitStatus(session1, "discovery", "Session 1")

	// Emit to session 2
	sm.EmitStatus(session2, "execution", "Session 2")

	stream1, _ := sm.GetSession(session1)
	stream2, _ := sm.GetSession(session2)

	select {
	case event := <-stream1.EventCh:
		if event.SessionID != session1 {
			t.Errorf("Expected session %s, got %s", session1, event.SessionID)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("Timeout waiting for session 1 event")
	}

	select {
	case event := <-stream2.EventCh:
		if event.SessionID != session2 {
			t.Errorf("Expected session %s, got %s", session2, event.SessionID)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("Timeout waiting for session 2 event")
	}
}

func TestStreamManager_ConcurrentSessions(t *testing.T) {
	sm := NewStreamManager()

	// Create 3 sessions (max allowed)
	for i := 0; i < 3; i++ {
		sessionID := string(rune('a' + i))
		sm.CreateSession(sessionID)
	}

	if sm.ActiveCount() != 3 {
		t.Errorf("Expected 3 active sessions, got %d", sm.ActiveCount())
	}

	// Close one
	sm.CloseSession("a")

	if sm.ActiveCount() != 2 {
		t.Errorf("Expected 2 active sessions after close, got %d", sm.ActiveCount())
	}
}
