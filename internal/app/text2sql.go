package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"sync"

	"github.com/dataagent/desktop/internal/model"
	"github.com/dataagent/desktop/internal/service/llm"
	"github.com/dataagent/desktop/internal/service/text2sql"
)

// SessionEventStore buffers events for a session so the frontend can poll
type SessionEventStore struct {
	mu     sync.RWMutex
	events []map[string]interface{}
	done   bool
}

var (
	sessionStores = make(map[string]*SessionEventStore)
	storesMu      sync.RWMutex
)

func getOrCreateStore(sessionID string) *SessionEventStore {
	storesMu.Lock()
	defer storesMu.Unlock()
	if store, ok := sessionStores[sessionID]; ok {
		return store
	}
	store := &SessionEventStore{events: make([]map[string]interface{}, 0)}
	sessionStores[sessionID] = store
	return store
}

func (s *SessionEventStore) Append(event map[string]interface{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, event)
}

func (s *SessionEventStore) GetAndClear() []map[string]interface{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := s.events
	s.events = make([]map[string]interface{}, 0)
	return result
}

func (s *SessionEventStore) IsDone() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.done
}

func (s *SessionEventStore) MarkDone() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.done = true
}

// emitAuthError emits a structured LLM auth error to the session store
func emitAuthError(store *SessionEventStore, sessionID string, authErr *llm.LLMAuthError) {
	store.Append(map[string]interface{}{
		"session_id": sessionID,
		"event":      "error",
		"payload": map[string]interface{}{
			"code":    authErr.Code,
			"message": authErr.Message,
			"detail":  authErr.Detail,
		},
	})
	store.MarkDone()
}

// Text2SqlBindings exposes Text2SQL methods to the frontend
func (a *App) Text2SqlBindings() {}

// Text2SqlExecute starts a Text2SQL pipeline for the given query
func (a *App) Text2SqlExecute(sessionID, connectionID, query string) error {
	conn, err := a.connectionRepo.Get(connectionID)
	if err != nil {
		return fmt.Errorf("connection not found: %w", err)
	}

	password, err := a.keyring.Get(conn.KeyringKey)
	if err != nil {
		return fmt.Errorf("failed to get password: %w", err)
	}

	dsn := buildDSN(*conn, password)

	db, err := sql.Open(conn.DbType, dsn)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	// Create store for polling
	store := getOrCreateStore(sessionID)

	cfg := text2sql.DefaultConfig()

	// Use the user-selected model instead of the hardcoded default
	activeModel, err := a.modelBindings.GetActiveModel()
	if err == nil && activeModel != nil {
		cfg.LLM.Provider = activeModel.Provider
		cfg.LLM.Endpoint = activeModel.BaseURL
		cfg.LLM.Model = activeModel.ModelIdentifier
		if len(activeModel.CustomHeaders) > 0 {
			cfg.LLM.CustomHeaders = activeModel.CustomHeaders
		}
		// Retrieve API key from keyring if the model requires auth
		if activeModel.RequiresAuth {
			config, _ := a.modelRepo.Get(activeModel.ID)
			if config == nil || config.APIKeyKeyringID == "" {
				log.Printf("[Text2Sql] Missing API key for model: %s\n", activeModel.Name)
				emitAuthError(store, sessionID, llm.NewLLMAuthError(
					4601,
					llm.ErrMissingAPIKey.Message,
					fmt.Sprintf("No API key configured for model '%s'", activeModel.Name),
					llm.MissingCredentials,
				))
				return nil
			}
			apiKey, keyErr := a.keyring.Get(config.APIKeyKeyringID)
			if keyErr != nil || apiKey == "" {
				log.Printf("[Text2Sql] Failed to retrieve API key for model: %s\n", activeModel.Name)
				emitAuthError(store, sessionID, llm.NewLLMAuthError(
					4601,
					llm.ErrMissingAPIKey.Message,
					fmt.Sprintf("API key not found in keyring for model '%s'", activeModel.Name),
					llm.MissingCredentials,
				))
				return nil
			}
			cfg.LLM.APIKey = apiKey

			// Pre-flight validation: lightweight ping to verify key validity
			validator := llm.NewAuthValidator(a.keyring)
			result := validator.Validate(activeModel.BaseURL, config.APIKeyKeyringID, activeModel.CustomHeaders)
			if !result.Valid && result.Error != nil {
				log.Printf("[Text2Sql] Pre-flight validation failed for model: %s - %s\n", activeModel.Name, result.Error.Message)
				emitAuthError(store, sessionID, result.Error)
				return nil
			}
		}
		log.Printf("[Text2Sql] Using model: %s (%s) at %s\n", activeModel.Name, activeModel.ModelIdentifier, activeModel.BaseURL)
	} else {
		log.Printf("[Text2Sql] No active model selected, using default: %s\n", cfg.LLM.Model)
	}

	sm := text2sql.NewStreamManager()
	pipeline := text2sql.NewPipeline(cfg, sm)

	sm.CreateSession(sessionID)

	// Forward events to store
	go func() {
		stream, ok := sm.GetSession(sessionID)
		if !ok {
			return
		}
		for event := range stream.EventCh {
			var payloadObj interface{}
			if len(event.Payload) > 0 {
				_ = json.Unmarshal(event.Payload, &payloadObj)
			}
			store.Append(map[string]interface{}{
				"session_id": event.SessionID,
				"event":      event.Event,
				"payload":    payloadObj,
			})
			if event.Event == "complete" || event.Event == "error" {
				store.MarkDone()
				break
			}
		}
	}()

	ctx := context.Background()
	go func() {
		defer db.Close()
		pipeline.Execute(ctx, sessionID, db, conn.DbType, query)
	}()

	return nil
}

// Text2SqlPollEvents returns new events for a session since last poll
func (a *App) Text2SqlPollEvents(sessionID string) ([]map[string]interface{}, bool, error) {
	storesMu.RLock()
	store, ok := sessionStores[sessionID]
	storesMu.RUnlock()
	if !ok {
		// No active pipeline for this session — this is normal, not an error
		return nil, true, nil
	}

	events := store.GetAndClear()
	isDone := store.IsDone()

	// Clean up if done and no more events
	if isDone && len(events) == 0 {
		storesMu.Lock()
		delete(sessionStores, sessionID)
		storesMu.Unlock()
	}

	return events, isDone, nil
}

// Text2SqlCancel cancels a running Text2SQL pipeline
func (a *App) Text2SqlCancel(sessionID string) error {
	return nil
}

// Text2SqlLoadMore loads more results for a paginated query
func (a *App) Text2SqlLoadMore(sessionID, connectionID, sql string, offset int) error {
	return a.Text2SqlExecute(sessionID, connectionID, sql)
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
