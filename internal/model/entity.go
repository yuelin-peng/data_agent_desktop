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

// Dashboard represents a saved dashboard (global, not tied to a connection)
type Dashboard struct {
	ID                         string
	Name                       string
	Description                string
	LayoutJSON                 string
	AutoRefreshEnabled         bool
	AutoRefreshIntervalSeconds int
	CreatedAt                  time.Time
	UpdatedAt                  time.Time
	DeletedAt                  *time.Time
}

// PinnedChart represents a SQL query pinned as a chart on a dashboard
type PinnedChart struct {
	ID           string
	DashboardID  string
	MessageID    string
	ConnectionID string
	Title        string
	ChartType    string
	SQLQuery     string
	ConfigJSON   string
	PositionJSON string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// DashboardInput represents a global filter control on a dashboard
type DashboardInput struct {
	ID           string
	DashboardID  string
	FieldName    string
	InputType    string
	Label        string
	DefaultValue string
	ConfigJSON   string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// AuditLog represents a security audit log entry
type AuditLog struct {
	ID          string
	EventType   string // sql_generated, safety_passed, safety_blocked, executed, error
	DetailsJSON string
	CreatedAt   time.Time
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
	APIKeyURL       string // Link to provider's API key registration page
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
	APIKeyURL       string            `json:"api_key_url,omitempty"`
	Notes           string            `json:"notes"`
	Headers         map[string]string `json:"headers,omitempty"` // default HTTP headers for this endpoint
	LastVerified    time.Time         `json:"last_verified"`
}
