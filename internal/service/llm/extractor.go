package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/dataagent/desktop/internal/model"
)

// Extractor handles LLM-powered input field extraction from SQL queries
type Extractor struct {
	client LLMClient
}

// LLMClient represents a client that can communicate with an LLM
type LLMClient interface {
	Complete(ctx context.Context, prompt string) (string, error)
}

// NewExtractor creates a new LLM extractor
func NewExtractor(client LLMClient) *Extractor {
	return &Extractor{client: client}
}

// ExtractFields extracts potential dashboard input fields from a SQL query
func (e *Extractor) ExtractFields(ctx context.Context, sqlQuery string) ([]model.ExtractedFieldDTO, error) {
	if e.client == nil {
		return nil, fmt.Errorf("LLM client not available")
	}

	prompt := buildExtractionPrompt(sqlQuery)

	// 5-second timeout per spec
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	response, err := e.client.Complete(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("LLM extraction failed: %w", err)
	}

	return parseExtractionResponse(response)
}

func buildExtractionPrompt(sqlQuery string) string {
	return fmt.Sprintf(`Analyze the following SQL query and identify columns that would make good dashboard filter inputs (dropdown or date filters).

SQL Query:
%s

For each suitable column, provide:
- field: column name
- type: "dropdown" for categorical data with distinct values, "date" for date/time columns
- reason: brief explanation
- confidence: "high", "medium", or "low"

Return ONLY a JSON array in this format:
[
  {"field": "column_name", "type": "dropdown", "reason": "distinct categories", "confidence": "high"}
]

If no suitable fields are found, return an empty array [].`, sqlQuery)
}

func parseExtractionResponse(response string) ([]model.ExtractedFieldDTO, error) {
	// Clean up response - extract JSON if wrapped in markdown
	response = strings.TrimSpace(response)
	if idx := strings.Index(response, "["); idx != -1 {
		response = response[idx:]
	}
	if idx := strings.LastIndex(response, "]"); idx != -1 {
		response = response[:idx+1]
	}

	var fields []model.ExtractedFieldDTO
	if err := json.Unmarshal([]byte(response), &fields); err != nil {
		return nil, fmt.Errorf("failed to parse extraction response: %w", err)
	}

	return fields, nil
}
