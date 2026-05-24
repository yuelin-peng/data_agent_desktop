package model

import "time"

// ConnectionProfile represents a saved database connection
type ConnectionProfile struct {
	ID             string
	Name           string
	DbType         string
	Host           string
	Port           int
	DatabaseName   string
	Username       string
	KeyringKey     string
	SamplingConfig string // JSON-encoded sampling configuration
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// QuerySession represents a single query execution session
type QuerySession struct {
	ID                string
	ConnectionID      string
	ModelConfigID     string // ID of the LLM model used for generation
	NaturalLanguage   string
	GeneratedSQL      string
	Dialect           string
	Status            string // pending, success, error, blocked
	ExecutionTimeMs   int
	RowCount          int
	VisualizationType string
	ResultSnapshot    []byte
	CreatedAt         time.Time
}

// Dashboard represents a saved dashboard
type Dashboard struct {
	ID          string
	Name        string
	Description string
	LayoutJSON  string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// DashboardWidget represents a widget in a dashboard
type DashboardWidget struct {
	ID             string
	DashboardID    string
	QuerySessionID string
	WidgetType     string
	Title          string
	ConfigJSON     string
	PositionJSON   string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// BusinessMetric represents a user-defined metric
type BusinessMetric struct {
	ID           string
	Name         string
	Description  string
	Formula      string
	ConnectionID string
	CreatedAt    time.Time
}

// FieldAlias represents a field name to alias mapping
type FieldAlias struct {
	ID           string
	ConnectionID string
	TableName    string
	ColumnName   string
	Alias        string
	Description  string
	CreatedAt    time.Time
}

// AuditLog represents a security audit log entry
type AuditLog struct {
	ID             string
	QuerySessionID string
	EventType      string // sql_generated, safety_passed, safety_blocked, executed, error
	DetailsJSON    string
	CreatedAt      time.Time
}

// KnowledgeDocument represents an uploaded business rule document
type KnowledgeDocument struct {
	ID         string
	Filename   string
	Content    string
	ChunkCount int
	CreatedAt  time.Time
}

// DocumentChunk represents a segmented chunk of a knowledge document
type DocumentChunk struct {
	ID            string
	DocumentID    string
	ChunkText     string
	EmbeddingBlob []byte
	Keywords      string
}

// SchemaCache represents cached database metadata
type SchemaCache struct {
	ID           string
	ConnectionID string
	TableName    string
	ColumnName   string
	DataType     string
	Comment      string
	SampleValues string
	Keywords     string
	UpdatedAt    time.Time
}

// AppConfig represents application configuration
type AppConfig struct {
	Key       string
	Value     string
	UpdatedAt time.Time
}

// QueryContext represents the context for query processing
type QueryContext struct {
	ConnectionID    string
	NaturalLanguage string
	SchemaContext   []SchemaCache
	BusinessMetrics []BusinessMetric
	FieldAliases    []FieldAlias
	KnowledgeChunks []DocumentChunk
	Dialect         string
}

// SQLAuditResult represents the result of SQL safety auditing
type SQLAuditResult struct {
	Passed         bool
	BlockedReason  string
	RiskLevel      string // low, medium, high
	DetectedIssues []string
}

// QueryResult represents the result of a database query
type QueryResult struct {
	Columns    []string
	Rows       [][]interface{}
	RowCount   int
	DurationMs int
}

// ErrorRecord represents a structured error occurrence for logging
type ErrorRecord struct {
	Code      int
	Message   string
	Detail    string
	Timestamp time.Time
	Severity  string // info, warning, error, fatal
}

// ModelConfiguration represents a user-defined or pre-configured LLM endpoint
type ModelConfiguration struct {
	ID              string
	Name            string
	Provider        string // "remote" | "local"
	BaseURL         string
	ModelIdentifier string
	Classification  string // "free" | "paid" | "local"
	ContextWindow   int
	IsPreconfigured bool
	IsEnabled       bool
	RequiresAuth    bool
	APIKeyKeyringID string
	CustomHeaders   string // JSON-encoded map of custom HTTP headers
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// RegistryEntry represents a known free endpoint in the built-in registry
type RegistryEntry struct {
	BaseURL         string            `json:"base_url"`
	ModelIdentifier string            `json:"model_name"`
	Classification  string            `json:"classification"`
	ProviderName    string            `json:"provider_name"`
	Notes           string            `json:"notes"`
	Headers         map[string]string `json:"headers,omitempty"` // default HTTP headers for this endpoint
	LastVerified    time.Time         `json:"last_verified"`
}
