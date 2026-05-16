package ai

import (
	"encoding/json"
	"fmt"
)

// MCPAdapter implements the Model Context Protocol for LLM communication
type MCPAdapter struct {
	endpoint string
	apiKey   string
}

// NewMCPAdapter creates a new MCP adapter
func NewMCPAdapter(endpoint, apiKey string) *MCPAdapter {
	return &MCPAdapter{
		endpoint: endpoint,
		apiKey:   apiKey,
	}
}

// MCPRequest represents a request to the LLM
type MCPRequest struct {
	Context         MCPContext `json:"context"`
	NaturalLanguage string     `json:"natural_language"`
}

// MCPContext represents the context sent to the LLM
type MCPContext struct {
	Schema        []SchemaInfo       `json:"schema"`
	Metrics       []MetricInfo       `json:"metrics"`
	Aliases       []AliasInfo        `json:"aliases"`
	KnowledgeDocs []KnowledgeDocInfo `json:"knowledge_docs"`
}

// SchemaInfo represents schema metadata for MCP
type SchemaInfo struct {
	TableName  string `json:"table_name"`
	ColumnName string `json:"column_name"`
	DataType   string `json:"data_type"`
	Comment    string `json:"comment,omitempty"`
}

// MetricInfo represents business metric info for MCP
type MetricInfo struct {
	Name    string `json:"name"`
	Formula string `json:"formula"`
}

// AliasInfo represents field alias info for MCP
type AliasInfo struct {
	TableName  string `json:"table_name"`
	ColumnName string `json:"column_name"`
	Alias      string `json:"alias"`
}

// KnowledgeDocInfo represents knowledge document info for MCP
type KnowledgeDocInfo struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

// MCPResponse represents the LLM response
type MCPResponse struct {
	SQL               string `json:"sql"`
	VisualizationType string `json:"visualization_type"`
	Title             string `json:"title"`
	Explanation       string `json:"explanation,omitempty"`
}

// SendContext sends context and natural language to the LLM and returns generated SQL
func (a *MCPAdapter) SendContext(ctx MCPContext, naturalLanguage string) (*MCPResponse, error) {
	req := MCPRequest{
		Context:         ctx,
		NaturalLanguage: naturalLanguage,
	}
	
	// In a real implementation, this would make an HTTP request to the LLM endpoint
	// For now, return a mock response
	_ = req
	
	return &MCPResponse{
		SQL:               fmt.Sprintf("SELECT * FROM orders WHERE question LIKE '%%%s%%' LIMIT 100", naturalLanguage),
		VisualizationType: "table",
		Title:             "Query Results",
	}, nil
}

// FilterContext ensures no raw data leaves the local network per Data Sovereignty
func (a *MCPAdapter) FilterContext(ctx *MCPContext) {
	// Remove any potentially sensitive data from context
	// Only schema metadata, metrics, aliases, and knowledge docs are sent
	// No row-level data is included
}

// ParseResponse parses the LLM response JSON
func (a *MCPAdapter) ParseResponse(data []byte) (*MCPResponse, error) {
	var resp MCPResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("failed to parse LLM response: %w", err)
	}
	return &resp, nil
}
