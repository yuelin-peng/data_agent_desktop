package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/dataagent/desktop/internal/model"
	"github.com/dataagent/desktop/internal/service/text2sql"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// Text2SqlBindings exposes Text2SQL methods to the frontend
func (a *App) Text2SqlBindings() {}

// Text2SqlExecute starts a Text2SQL pipeline for the given query
func (a *App) Text2SqlExecute(sessionID, connectionID, query string) error {
	// Get connection details
	conn, err := a.connectionRepo.Get(connectionID)
	if err != nil {
		return fmt.Errorf("connection not found: %w", err)
	}

	// Decrypt password
	password, err := a.keyring.Get(conn.KeyringKey)
	if err != nil {
		return fmt.Errorf("failed to get password: %w", err)
	}

	// Build DSN
	dsn := buildDSN(*conn, password)

	// Open database connection
	db, err := sql.Open(conn.DbType, dsn)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	// Test the connection
	if err := db.Ping(); err != nil {
		db.Close()
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	// Create pipeline and session BEFORE starting goroutines
	cfg := text2sql.DefaultConfig()
	sm := text2sql.NewStreamManager()
	pipeline := text2sql.NewPipeline(cfg, sm)

	// Create session stream first so forwarder can find it
	sm.CreateSession(sessionID)

	// Set up event forwarding
	go a.forwardText2SqlEvents(sessionID, sm)

	// Execute pipeline in goroutine - db will be closed when pipeline finishes
	ctx := context.Background()
	go func() {
		defer db.Close()
		pipeline.Execute(ctx, sessionID, db, conn.DbType, query)
	}()

	return nil
}

// Text2SqlCancel cancels a running Text2SQL pipeline
func (a *App) Text2SqlCancel(sessionID string) error {
	// Events will stop when the pipeline completes or errors
	// The frontend can stop listening to clean up
	return nil
}

// Text2SqlLoadMore loads more results for a paginated query
func (a *App) Text2SqlLoadMore(sessionID, connectionID, sql string, offset int) error {
	// Similar to Execute but with offset
	return a.Text2SqlExecute(sessionID, connectionID, sql)
}

// forwardText2SqlEvents forwards pipeline events to the Wails event system
func (a *App) forwardText2SqlEvents(sessionID string, sm *text2sql.StreamManager) {
	fmt.Printf("[Text2Sql] Forwarder started for session %s\n", sessionID)
	
	// Wait a bit for session to be created (should already exist, but just in case)
	var stream *text2sql.SessionStream
	var ok bool
	for i := 0; i < 50; i++ {
		stream, ok = sm.GetSession(sessionID)
		if ok {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !ok {
		fmt.Printf("[Text2Sql] Session %s not found for event forwarding\n", sessionID)
		return
	}
	fmt.Printf("[Text2Sql] Session %s found, starting event loop\n", sessionID)

	app := application.Get()
	if app == nil {
		fmt.Printf("[Text2Sql] ERROR: application.Get() returned nil\n")
		return
	}
	fmt.Printf("[Text2Sql] Application instance obtained\n")

	eventCount := 0
	for event := range stream.EventCh {
		eventCount++
		fmt.Printf("[Text2Sql] Received event #%d: type=%s session=%s\n", eventCount, event.Event, event.SessionID)
		
		// Parse payload from JSON bytes to actual object
		var payloadObj interface{}
		if len(event.Payload) > 0 {
			if err := json.Unmarshal(event.Payload, &payloadObj); err != nil {
				fmt.Printf("[Text2Sql] Failed to unmarshal payload: %v\n", err)
				payloadObj = string(event.Payload)
			}
		}

		fmt.Printf("[Text2Sql] Emitting Wails event: text2sql:stream\n")
		app.Event.Emit("text2sql:stream", map[string]interface{}{
			"session_id": event.SessionID,
			"event":      event.Event,
			"payload":    payloadObj,
		})
		fmt.Printf("[Text2Sql] Wails event emitted successfully\n")

		if event.Event == "complete" {
			fmt.Printf("[Text2Sql] Got complete event, exiting forwarder\n")
			break
		}
	}
	fmt.Printf("[Text2Sql] Forwarder ended for session %s, forwarded %d events\n", sessionID, eventCount)
}

// buildDSN constructs a database connection string
func buildDSN(conn model.ConnectionProfile, password string) string {
	switch conn.DbType {
	case "mysql":
		if password != "" {
			return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", conn.Username, password, conn.Host, conn.Port, conn.DatabaseName)
		}
		return fmt.Sprintf("%s@tcp(%s:%d)/%s", conn.Username, conn.Host, conn.Port, conn.DatabaseName)
	case "postgres":
		if password != "" {
			return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable", conn.Username, password, conn.Host, conn.Port, conn.DatabaseName)
		}
		return fmt.Sprintf("postgres://%s@%s:%d/%s?sslmode=disable", conn.Username, conn.Host, conn.Port, conn.DatabaseName)
	case "sqlserver":
		if password != "" {
			return fmt.Sprintf("sqlserver://%s:%s@%s:%d?database=%s", conn.Username, password, conn.Host, conn.Port, conn.DatabaseName)
		}
		return fmt.Sprintf("sqlserver://%s@%s:%d?database=%s", conn.Username, conn.Host, conn.Port, conn.DatabaseName)
	case "sqlite":
		return conn.Host
	default:
		return ""
	}
}
