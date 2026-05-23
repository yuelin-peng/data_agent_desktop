package model

import "time"

// ConnectionProfileDTO represents a database connection for transport
type ConnectionProfileDTO struct {
	ID           string `json:"id,omitempty"`
	Name         string `json:"name"`
	DbType       string `json:"dbType"`
	Host         string `json:"host,omitempty"`
	Port         int    `json:"port,omitempty"`
	DatabaseName string `json:"databaseName,omitempty"`
	Username     string `json:"username,omitempty"`
	Password     string `json:"password,omitempty"` // Only provided during creation/test
}

// QueryRequestDTO represents a natural language query request
type QueryRequestDTO struct {
	ConnectionID      string `json:"connectionId"`
	NaturalLanguage   string `json:"naturalLanguage"`
	VisualizationType string `json:"visualizationType,omitempty"`
}

// QueryResultDTO represents the result of a query execution
type QueryResultDTO struct {
	SessionID         string          `json:"sessionId"`
	SQL               string          `json:"sql"`
	Status            string          `json:"status"`
	Columns           []string        `json:"columns"`
	Rows              [][]interface{} `json:"rows"`
	VisualizationType string          `json:"visualizationType,omitempty"`
	ExecutionTimeMs   int             `json:"executionTimeMs"`
}

// ErrorDTO represents a structured error response
type ErrorDTO struct {
	Code      int       `json:"code"`
	Message   string    `json:"message"`
	Detail    string    `json:"detail,omitempty"`
	Timestamp time.Time `json:"timestamp"`
	Severity  string    `json:"severity"` // info, warning, error, fatal
}

// DashboardDTO represents a dashboard
type DashboardDTO struct {
	ID          string       `json:"id,omitempty"`
	Name        string       `json:"name"`
	Description string       `json:"description,omitempty"`
	Layout      []LayoutItem `json:"layout"`
	Widgets     []WidgetDTO  `json:"widgets"`
}

// WidgetDTO represents a dashboard widget
type WidgetDTO struct {
	ID             string                 `json:"id,omitempty"`
	QuerySessionID string                 `json:"querySessionId"`
	WidgetType     string                 `json:"widgetType"`
	Title          string                 `json:"title"`
	Config         map[string]interface{} `json:"config"`
	Position       Position               `json:"position"`
}

// LayoutItem represents a react-grid-layout item
type LayoutItem struct {
	I string `json:"i"`
	X int    `json:"x"`
	Y int    `json:"y"`
	W int    `json:"w"`
	H int    `json:"h"`
}

// Position represents widget position
type Position struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
}

// BusinessMetricDTO represents a custom business metric
type BusinessMetricDTO struct {
	ID           string `json:"id,omitempty"`
	Name         string `json:"name"`
	Description  string `json:"description,omitempty"`
	Formula      string `json:"formula"`
	ConnectionID string `json:"connectionId,omitempty"`
}

// FieldAliasDTO represents a field alias mapping
type FieldAliasDTO struct {
	ID           string `json:"id,omitempty"`
	ConnectionID string `json:"connectionId"`
	TableName    string `json:"tableName"`
	ColumnName   string `json:"columnName"`
	Alias        string `json:"alias"`
	Description  string `json:"description,omitempty"`
}

// SystemStatusDTO represents system health
type SystemStatusDTO struct {
	Version           string `json:"version"`
	LLMConnected      bool   `json:"llmConnected"`
	StorageUsedBytes  int64  `json:"storageUsedBytes"`
	StorageQuotaBytes int64  `json:"storageQuotaBytes"`
	Platform          string `json:"platform"`
}

// ConnectionTestResult represents a connection test result
type ConnectionTestResult struct {
	Success   bool   `json:"success"`
	Message   string `json:"message"`
	LatencyMs int    `json:"latencyMs"`
}

// ExportResultDTO represents an export result
type ExportResultDTO struct {
	FilePath      string `json:"filePath"`
	FileSizeBytes int64  `json:"fileSizeBytes"`
}

// QuerySessionSummaryDTO represents a query session summary for history
type QuerySessionSummaryDTO struct {
	ID              string    `json:"id"`
	NaturalLanguage string    `json:"naturalLanguage"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"createdAt"`
}

// DashboardSummaryDTO represents a dashboard summary
type DashboardSummaryDTO struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// KnowledgeDocumentDTO represents a knowledge document
type KnowledgeDocumentDTO struct {
	ID         string `json:"id,omitempty"`
	Filename   string `json:"filename"`
	ChunkCount int    `json:"chunkCount"`
}

// KnowledgeDocumentSummaryDTO represents a knowledge document summary
type KnowledgeDocumentSummaryDTO struct {
	ID        string    `json:"id"`
	Filename  string    `json:"filename"`
	CreatedAt time.Time `json:"createdAt"`
}

// LocalModelInfo represents a detected local model
type LocalModelInfo struct {
	Name      string `json:"name"`
	Provider  string `json:"provider"` // "ollama" | "generic"
	BaseURL   string `json:"baseUrl"`
	Size      string `json:"size,omitempty"`
	IsRunning bool   `json:"isRunning"`
}

// ModelConfigDTO represents a model configuration for frontend consumption
// Sensitive fields (API keys) are NEVER included
type ModelConfigDTO struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Provider        string `json:"provider"` // "remote" | "local"
	BaseURL         string `json:"baseUrl,omitempty"`
	ModelIdentifier string `json:"modelIdentifier"`
	Classification  string `json:"classification"` // "free" | "paid" | "local"
	ContextWindow   int    `json:"contextWindow"`
	IsPreconfigured bool   `json:"isPreconfigured"`
	IsEnabled       bool   `json:"isEnabled"`
	RequiresAuth    bool   `json:"requiresAuth"`
}

// SwitchModelResult represents the result of switching models mid-conversation
type SwitchModelResult struct {
	Success       bool   `json:"success"`
	Warning       string `json:"warning,omitempty"`
	NewModelID    string `json:"newModelId"`
	ContextTokens int    `json:"contextTokens"`
	MaxTokens     int    `json:"maxTokens"`
}
