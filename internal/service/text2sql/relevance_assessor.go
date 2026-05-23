package text2sql

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/dataagent/desktop/internal/service/text2sql/internal/topology"
)

// RelevanceAssessor uses an LLM to determine which tables are relevant to a user question
type RelevanceAssessor struct {
	llm    LLMGeneratorInterface
	cache  *RelevanceCache
	config *RelevanceConfig
	logger *AuditLogger
}

// NewRelevanceAssessor creates a new relevance assessor
func NewRelevanceAssessor(llm LLMGeneratorInterface, config *RelevanceConfig, logger *AuditLogger) *RelevanceAssessor {
	return &RelevanceAssessor{
		llm:    llm,
		cache:  NewRelevanceCache(),
		config: config,
		logger: logger,
	}
}

// RelevanceResult holds the outcome of a relevance assessment
type RelevanceResult struct {
	Tables      []string
	FilteredOut []string
	FromCache   bool
	DurationMs  int64
	Error       string
}

// Assess determines which tables from the candidate list are relevant to the question.
// It checks cache first, then calls the LLM if needed.
func (ra *RelevanceAssessor) Assess(ctx context.Context, schemaHash string, question string, candidates []*topology.TableNode) (*RelevanceResult, error) {
	start := time.Now()
	result := &RelevanceResult{}

	// Bypass if disabled or too few candidates
	if !ra.config.Enabled || len(candidates) < ra.config.BypassThreshold {
		allTables := make([]string, len(candidates))
		for i, t := range candidates {
			allTables[i] = t.Name
		}
		result.Tables = allTables
		result.DurationMs = time.Since(start).Milliseconds()
		return result, nil
	}

	// Check cache
	if cached := ra.cache.Get(schemaHash, question); cached != nil {
		result.Tables = cached
		result.FromCache = true
		result.DurationMs = time.Since(start).Milliseconds()
		return result, nil
	}

	// Build prompt from candidates
	prompt := &RelevancePrompt{Question: question}
	for _, table := range candidates {
		summary := TableSchemaSummary{Name: table.Name}
		for _, col := range table.Columns {
			summary.Columns = append(summary.Columns, ColumnSummary{
				Name:     col.Name,
				DataType: col.DataType,
			})
		}
		prompt.Tables = append(prompt.Tables, summary)
	}

	// Call LLM with timeout
	timeout := time.Duration(ra.config.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	llmCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	response, err := ra.llm.GenerateFromPrompt(llmCtx, prompt.Build())
	if err != nil {
		result.Error = fmt.Sprintf("LLM call failed: %v", err)
		result.DurationMs = time.Since(start).Milliseconds()
		return result, err
	}

	// Parse JSON response
	relevantTables := ra.parseResponse(response, candidates)
	result.Tables = relevantTables
	result.DurationMs = time.Since(start).Milliseconds()

	// Compute filtered-out tables for observability
	candidateSet := make(map[string]bool)
	for _, t := range candidates {
		candidateSet[t.Name] = true
	}
	for _, name := range relevantTables {
		delete(candidateSet, name)
	}
	for name := range candidateSet {
		result.FilteredOut = append(result.FilteredOut, name)
	}

	// Cache the result
	if len(relevantTables) > 0 {
		ra.cache.Set(schemaHash, question, relevantTables)
	}

	// Log assessment for observability (T023, T024)
	if ra.logger != nil {
		ra.logger.LogRelevanceAssessment("", question, result.Tables, result.FilteredOut, result.DurationMs, result.FromCache, result.Error)
	}

	return result, nil
}

// parseResponse extracts relevant table names from the LLM JSON response
// and validates them against the candidate list.
func (ra *RelevanceAssessor) parseResponse(response string, candidates []*topology.TableNode) []string {
	// Extract JSON from response (handle markdown code blocks)
	jsonStr := extractJSON(response)
	if jsonStr == "" {
		return nil
	}

	var parsed struct {
		RelevantTables []string `json:"relevant_tables"`
	}
	if err := json.Unmarshal([]byte(jsonStr), &parsed); err != nil {
		return nil
	}

	// Build candidate name set for validation
	candidateSet := make(map[string]bool)
	for _, t := range candidates {
		candidateSet[t.Name] = true
	}

	// Validate and filter
	var valid []string
	for _, name := range parsed.RelevantTables {
		name = strings.TrimSpace(name)
		if candidateSet[name] {
			valid = append(valid, name)
		}
	}

	return valid
}

// extractJSON attempts to extract a JSON object from text that may contain markdown
func extractJSON(text string) string {
	text = strings.TrimSpace(text)

	// Try to find JSON in markdown code block
	if idx := strings.Index(text, "```json"); idx != -1 {
		start := idx + len("```json")
		if end := strings.Index(text[start:], "```"); end != -1 {
			return strings.TrimSpace(text[start : start+end])
		}
	}

	if idx := strings.Index(text, "```"); idx != -1 {
		start := idx + len("```")
		if end := strings.Index(text[start:], "```"); end != -1 {
			return strings.TrimSpace(text[start : start+end])
		}
	}

	// Look for first '{' and last '}'
	start := strings.Index(text, "{")
	end := strings.LastIndex(text, "}")
	if start != -1 && end != -1 && end > start {
		return text[start : end+1]
	}

	return ""
}

// ClearCache invalidates the relevance cache. Called when topology changes.
func (ra *RelevanceAssessor) ClearCache() {
	ra.cache.Clear()
}
