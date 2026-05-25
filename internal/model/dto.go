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
	ID         string                 `json:"id,omitempty"`
	WidgetType string                 `json:"widgetType"`
	Title      string                 `json:"title"`
	Config     map[string]interface{} `json:"config"`
	Position   Position               `json:"position"`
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

// DashboardSummaryDTO represents a dashboard summary
type DashboardSummaryDTO struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	UpdatedAt   time.Time `json:"updatedAt"`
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
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	Provider        string            `json:"provider"` // "remote" | "local"
	BaseURL         string            `json:"baseUrl,omitempty"`
	ModelIdentifier string            `json:"modelIdentifier"`
	Classification  string            `json:"classification"` // "free" | "paid" | "local"
	ContextWindow   int               `json:"contextWindow"`
	IsPreconfigured bool              `json:"isPreconfigured"`
	IsEnabled       bool              `json:"isEnabled"`
	RequiresAuth    bool              `json:"requiresAuth"`
	CustomHeaders   map[string]string `json:"customHeaders,omitempty"`
}

// ExtractedFieldDTO represents an LLM-extracted field for dashboard inputs
type ExtractedFieldDTO struct {
	Field      string `json:"field"`
	Type       string `json:"type"`
	Reason     string `json:"reason"`
	Confidence string `json:"confidence"`
}

// SwitchModelResult represents the result of switching models mid-conversation
type SwitchModelResult struct {
	Success       bool   `json:"success"`
	Warning       string `json:"warning,omitempty"`
	NewModelID    string `json:"newModelId"`
	ContextTokens int    `json:"contextTokens"`
	MaxTokens     int    `json:"maxTokens"`
}
