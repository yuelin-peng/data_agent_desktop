package text2sql

import (
	"encoding/json"
	"fmt"
	"sync"

	"github.com/dataagent/desktop/internal/service/text2sql/pkg/events"
)

// StreamManager handles per-session event streaming
type StreamManager struct {
	mu       sync.RWMutex
	sessions map[string]*SessionStream
}

// SessionStream represents an active pipeline stream
type SessionStream struct {
	SessionID string
	EventCh   chan events.StreamEvent
	DoneCh    chan struct{}
}

// NewStreamManager creates a new stream manager
func NewStreamManager() *StreamManager {
	return &StreamManager{
		sessions: make(map[string]*SessionStream),
	}
}

// CreateSession creates a new session stream
func (sm *StreamManager) CreateSession(sessionID string) *SessionStream {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	stream := &SessionStream{
		SessionID: sessionID,
		EventCh:   make(chan events.StreamEvent, 100),
		DoneCh:    make(chan struct{}),
	}
	sm.sessions[sessionID] = stream
	return stream
}

// GetSession retrieves a session stream
func (sm *StreamManager) GetSession(sessionID string) (*SessionStream, bool) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	stream, ok := sm.sessions[sessionID]
	return stream, ok
}

// Emit sends an event to a session
func (sm *StreamManager) Emit(sessionID string, event events.StreamEvent) bool {
	sm.mu.RLock()
	stream, ok := sm.sessions[sessionID]
	sm.mu.RUnlock()

	if !ok {
		fmt.Printf("[StreamManager] Emit failed: session %s not found\n", sessionID)
		return false
	}

	select {
	case stream.EventCh <- event:
		fmt.Printf("[StreamManager] Event emitted to session %s: type=%s\n", sessionID, event.Event)
		return true
	case <-stream.DoneCh:
		fmt.Printf("[StreamManager] Emit failed: session %s is done\n", sessionID)
		return false
	default:
		// Channel full, drop event
		fmt.Printf("[StreamManager] Emit failed: session %s channel is full\n", sessionID)
		return false
	}
}

// CloseSession closes and removes a session
func (sm *StreamManager) CloseSession(sessionID string) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if stream, ok := sm.sessions[sessionID]; ok {
		close(stream.DoneCh)
		close(stream.EventCh)
		delete(sm.sessions, sessionID)
	}
}

// ActiveCount returns the number of active sessions
func (sm *StreamManager) ActiveCount() int {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	return len(sm.sessions)
}

// EmitStatus emits a status event
func (sm *StreamManager) EmitStatus(sessionID string, stage string, message string) {
	payload, _ := json.Marshal(events.StatusPayload{
		Stage:   stage,
		Message: message,
	})
	sm.Emit(sessionID, events.StreamEvent{
		SessionID: sessionID,
		Event:     "status",
		Payload:   payload,
	})
}

// EmitTables emits a tables event
func (sm *StreamManager) EmitTables(sessionID string, tables []string, matchScores map[string]float64) {
	payload, _ := json.Marshal(events.TablesPayload{
		Tables:      tables,
		MatchScores: matchScores,
	})
	sm.Emit(sessionID, events.StreamEvent{
		SessionID: sessionID,
		Event:     "tables",
		Payload:   payload,
	})
}

// EmitTablesWithDetails emits a tables event with confidence and reasoning
func (sm *StreamManager) EmitTablesWithDetails(sessionID string, tables []string, matchScores map[string]float64, confidence float64, reasoning string, fromCache bool, fromLLM bool) {
	payload, _ := json.Marshal(events.TablesPayload{
		Tables:      tables,
		MatchScores: matchScores,
		Confidence:  confidence,
		Reasoning:   reasoning,
		FromCache:   fromCache,
		FromLLM:     fromLLM,
	})
	sm.Emit(sessionID, events.StreamEvent{
		SessionID: sessionID,
		Event:     "tables",
		Payload:   payload,
	})
}

// EmitSQL emits a sql event
func (sm *StreamManager) EmitSQL(sessionID string, sql string, modified bool) {
	payload, _ := json.Marshal(events.SqlPayload{
		SQL:      sql,
		Modified: modified,
	})
	sm.Emit(sessionID, events.StreamEvent{
		SessionID: sessionID,
		Event:     "sql",
		Payload:   payload,
	})
}

// EmitResult emits a result event
func (sm *StreamManager) EmitResult(sessionID string, result events.ResultPayload) {
	payload, _ := json.Marshal(result)
	sm.Emit(sessionID, events.StreamEvent{
		SessionID: sessionID,
		Event:     "result",
		Payload:   payload,
	})
}

// EmitError emits an error event
func (sm *StreamManager) EmitError(sessionID string, code int, message string, detail string) {
	payload, _ := json.Marshal(events.ErrorPayload{
		Code:    code,
		Message: message,
		Detail:  detail,
	})
	sm.Emit(sessionID, events.StreamEvent{
		SessionID: sessionID,
		Event:     "error",
		Payload:   payload,
	})
}

// EmitComplete emits a complete event
func (sm *StreamManager) EmitComplete(sessionID string, status string, durationMs int64) {
	payload, _ := json.Marshal(events.CompletePayload{
		Status:               status,
		TotalExecutionTimeMs: durationMs,
	})
	sm.Emit(sessionID, events.StreamEvent{
		SessionID: sessionID,
		Event:     "complete",
		Payload:   payload,
	})
}

// EmitRetry emits a retry event
func (sm *StreamManager) EmitRetry(sessionID string, attempt int, maxRetries int, backoffMs int64, reason string) {
	payload, _ := json.Marshal(events.RetryPayload{
		Attempt:    attempt,
		MaxRetries: maxRetries,
		BackoffMs:  backoffMs,
		Reason:     reason,
	})
	sm.Emit(sessionID, events.StreamEvent{
		SessionID: sessionID,
		Event:     "retry",
		Payload:   payload,
	})
}
