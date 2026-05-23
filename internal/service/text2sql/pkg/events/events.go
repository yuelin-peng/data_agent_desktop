package events

import (
	"encoding/json"
	"time"
)

// StreamEvent is the unified event type emitted during pipeline execution
type StreamEvent struct {
	SessionID string          `json:"session_id"`
	Event     string          `json:"event"` // status, tables, sql, result, error, complete
	Payload   json.RawMessage `json:"payload"`
	Timestamp time.Time       `json:"timestamp"`
}

// StatusPayload indicates a pipeline stage transition
type StatusPayload struct {
	Stage   string `json:"stage"` // discovery, generation, audit, execution, self-correction
	Message string `json:"message"`
}

// TablesPayload carries matched table names with confidence scores
type TablesPayload struct {
	Tables      []string           `json:"tables"`
	MatchScores map[string]float64 `json:"match_scores,omitempty"`
	Confidence  float64            `json:"confidence,omitempty"`
	Reasoning   string             `json:"reasoning,omitempty"`
	FromCache   bool               `json:"from_cache,omitempty"`
	FromLLM     bool               `json:"from_llm,omitempty"`
}

// SqlPayload carries the generated SQL
type SqlPayload struct {
	SQL                string `json:"sql"`
	Modified           bool   `json:"modified"`
	ModificationReason string `json:"modification_reason,omitempty"`
}

// ResultPayload carries query execution results
type ResultPayload struct {
	Headers         []ColumnHeader           `json:"headers"`
	Rows            []map[string]interface{} `json:"rows"`
	ExecutionTimeMs int64                    `json:"execution_time_ms"`
	HasMore         bool                     `json:"has_more"`
}

// ErrorPayload carries error information
type ErrorPayload struct {
	Code        int    `json:"code"`
	Message     string `json:"message"`
	Detail      string `json:"detail,omitempty"`
	Recoverable bool   `json:"recoverable"`
	RetryCount  int    `json:"retry_count,omitempty"`
}

// RetryPayload signals an LLM generation retry attempt
type RetryPayload struct {
	Attempt    int    `json:"attempt"`     // 1-based attempt number
	MaxRetries int    `json:"max_retries"` // total allowed retries
	BackoffMs  int64  `json:"backoff_ms"`  // wait time before this retry
	Reason     string `json:"reason"`      // e.g., "timeout"
}

// CompletePayload signals pipeline completion
type CompletePayload struct {
	Status               string `json:"status"` // success, error, cancelled, rejected
	TotalExecutionTimeMs int64  `json:"total_execution_time_ms"`
	RowCount             int    `json:"row_count,omitempty"`
	Cached               bool   `json:"cached,omitempty"`
}

// ColumnHeader describes a result column
type ColumnHeader struct {
	Key         string `json:"key"`
	DisplayName string `json:"display_name"`
	DataType    string `json:"data_type"` // string, number, boolean, datetime
}

// Request is the incoming request from Electron
type Request struct {
	Action           string `json:"action"` // execute, cancel
	SessionID        string `json:"session_id"`
	ConnectionString string `json:"connection_string,omitempty"`
	Dialect          string `json:"dialect,omitempty"` // mysql, postgres, sqlserver, sqlite
	Query            string `json:"query,omitempty"`
	Offset           int    `json:"offset,omitempty"`
}
