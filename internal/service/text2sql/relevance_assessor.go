package text2sql

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/dataagent/desktop/internal/service/llm"
	"github.com/dataagent/desktop/internal/service/text2sql/internal/topology"
)

// RelevanceAssessor uses an LLM to determine which tables are relevant to a user question
type RelevanceAssessor struct {
	llm            LLMGeneratorInterface
	cache          *RelevanceCache
	config         *RelevanceConfig
	logger         *AuditLogger
	metrics        *RelevanceMetrics
	circuitBreaker *CircuitBreaker
}

// NewRelevanceAssessor creates a new relevance assessor
func NewRelevanceAssessor(llm LLMGeneratorInterface, config *RelevanceConfig, logger *AuditLogger) *RelevanceAssessor {
	if config.CacheMaxEntries <= 0 {
		config.CacheMaxEntries = 1000
	}
	if config.CacheTTLSeconds <= 0 {
		config.CacheTTLSeconds = 300
	}
	if config.CircuitBreakerThreshold <= 0 {
		config.CircuitBreakerThreshold = 5
	}
	if config.CircuitBreakerResetSeconds <= 0 {
		config.CircuitBreakerResetSeconds = 30
	}
	if config.MaxRetries < 0 {
		config.MaxRetries = 2
	}
	if config.RetryBackoffMs < 100 {
		config.RetryBackoffMs = 1000
	}

	return &RelevanceAssessor{
		llm:            llm,
		cache:          NewRelevanceCache(config.CacheMaxEntries, config.CacheTTLSeconds),
		config:         config,
		logger:         logger,
		metrics:        NewRelevanceMetrics(),
		circuitBreaker: NewCircuitBreaker(config.CircuitBreakerThreshold, config.CircuitBreakerResetSeconds),
	}
}

// RelevantColumn identifies a specific column within a table
type RelevantColumn struct {
	TableName  string  `json:"table"`
	ColumnName string  `json:"column"`
	Confidence float64 `json:"confidence,omitempty"`
}

// RelevanceResult holds the outcome of a relevance assessment
type RelevanceResult struct {
	Tables          []string
	RelevantColumns []RelevantColumn
	FilteredOut     []string
	FromCache       bool
	DurationMs      int64
	Error           string
	Confidence      float64
	Reasoning       string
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
		ra.metrics.RecordCacheHit()
		result.Tables = cached
		result.FromCache = true
		result.DurationMs = time.Since(start).Milliseconds()
		return result, nil
	}
	ra.metrics.RecordCacheMiss()

	// Check circuit breaker
	if !ra.circuitBreaker.Allow() {
		ra.metrics.RecordCircuitBlocked()
		result.Error = "circuit breaker open - LLM calls temporarily disabled"
		result.DurationMs = time.Since(start).Milliseconds()
		return result, fmt.Errorf("circuit breaker is open")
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

	// Choose prompt based on config
	promptText := prompt.Build()
	if ra.config.EnableColumnLevel {
		promptText = prompt.BuildWithColumns()
	}

	// Call LLM with retry and timeout
	response, err := ra.callLLMWithRetry(ctx, promptText)
	if err != nil {
		ra.circuitBreaker.RecordFailure()
		ra.metrics.RecordLLMError()
		if ctx.Err() == context.DeadlineExceeded {
			ra.metrics.RecordLLMTimeout()
		}
		result.Error = fmt.Sprintf("LLM call failed: %v", err)
		result.DurationMs = time.Since(start).Milliseconds()
		return result, err
	}

	ra.circuitBreaker.RecordSuccess()

	// Parse JSON response
	parsed := ra.parseResponse(response, candidates)
	result.Tables = parsed.Tables
	result.RelevantColumns = parsed.Columns
	result.Reasoning = parsed.Reasoning
	result.Confidence = parsed.Confidence
	result.DurationMs = time.Since(start).Milliseconds()

	// Record confidence if enabled
	if ra.config.EnableConfidenceScoring {
		ra.metrics.RecordConfidence(parsed.Confidence)
	}

	// Compute filtered-out tables for observability
	candidateSet := make(map[string]bool)
	for _, t := range candidates {
		candidateSet[t.Name] = true
	}
	for _, name := range parsed.Tables {
		delete(candidateSet, name)
	}
	for name := range candidateSet {
		result.FilteredOut = append(result.FilteredOut, name)
	}

	// Cache the result (only tables, not columns, for cache efficiency)
	if len(parsed.Tables) > 0 {
		ra.cache.Set(schemaHash, question, parsed.Tables)
	}

	// Log assessment for observability
	if ra.logger != nil {
		ra.logger.LogRelevanceAssessment("", question, result.Tables, result.FilteredOut, result.DurationMs, result.FromCache, result.Error)
	}

	return result, nil
}

// AssessWithTwoStage performs two-stage LLM relevance assessment for large schemas.
// Stage 1: Send only table names to LLM for initial filtering.
// Stage 2: Send full schemas of selected tables for confirmation.
func (ra *RelevanceAssessor) AssessWithTwoStage(ctx context.Context, schemaHash string, question string, allTables []*topology.TableNode) (*RelevanceResult, error) {
	start := time.Now()
	result := &RelevanceResult{}

	// Bypass if disabled or too few candidates
	if !ra.config.Enabled || len(allTables) < ra.config.BypassThreshold {
		tables := make([]string, len(allTables))
		for i, t := range allTables {
			tables[i] = t.Name
		}
		result.Tables = tables
		result.DurationMs = time.Since(start).Milliseconds()
		return result, nil
	}

	// Check cache
	if cached := ra.cache.Get(schemaHash, question); cached != nil {
		ra.metrics.RecordCacheHit()
		result.Tables = cached
		result.FromCache = true
		result.DurationMs = time.Since(start).Milliseconds()
		return result, nil
	}
	ra.metrics.RecordCacheMiss()

	// Check circuit breaker
	if !ra.circuitBreaker.Allow() {
		ra.metrics.RecordCircuitBlocked()
		result.Error = "circuit breaker open - LLM calls temporarily disabled"
		result.DurationMs = time.Since(start).Milliseconds()
		return result, fmt.Errorf("circuit breaker is open")
	}

	// === STAGE 1: Compact prompt with table names only ===
	compactPrompt := &RelevancePrompt{Question: question}
	for _, table := range allTables {
		compactPrompt.Tables = append(compactPrompt.Tables, TableSchemaSummary{Name: table.Name})
	}

	stage1Response, err := ra.callLLMWithRetry(ctx, compactPrompt.BuildCompact())
	if err != nil {
		ra.circuitBreaker.RecordFailure()
		ra.metrics.RecordLLMError()
		result.Error = fmt.Sprintf("Stage 1 LLM call failed: %v", err)
		result.DurationMs = time.Since(start).Milliseconds()
		return result, err
	}

	stage1Parsed := ra.parseResponse(stage1Response, allTables)
	stage1Tables := stage1Parsed.Tables
	if len(stage1Tables) == 0 {
		ra.circuitBreaker.RecordSuccess()
		ra.metrics.RecordEmptyResponse()
		result.DurationMs = time.Since(start).Milliseconds()
		return result, nil
	}

	// === STAGE 2: Full schema for selected tables ===
	selectedSet := make(map[string]bool)
	for _, name := range stage1Tables {
		selectedSet[name] = true
	}

	var stage2Candidates []*topology.TableNode
	for _, table := range allTables {
		if selectedSet[table.Name] {
			stage2Candidates = append(stage2Candidates, table)
		}
	}

	// Limit stage 2 candidates
	if len(stage2Candidates) > ra.config.MaxTablesPerCall {
		stage2Candidates = stage2Candidates[:ra.config.MaxTablesPerCall]
	}

	fullPrompt := &RelevancePrompt{Question: question}
	for _, table := range stage2Candidates {
		summary := TableSchemaSummary{Name: table.Name}
		for _, col := range table.Columns {
			summary.Columns = append(summary.Columns, ColumnSummary{
				Name:     col.Name,
				DataType: col.DataType,
			})
		}
		fullPrompt.Tables = append(fullPrompt.Tables, summary)
	}

	stage2Response, err := ra.callLLMWithRetry(ctx, fullPrompt.Build())
	if err != nil {
		ra.circuitBreaker.RecordFailure()
		ra.metrics.RecordLLMError()
		// Fallback to stage 1 results
		result.Tables = stage1Tables
		result.Error = fmt.Sprintf("Stage 2 failed, using stage 1 results: %v", err)
		result.DurationMs = time.Since(start).Milliseconds()
		return result, nil
	}

	ra.circuitBreaker.RecordSuccess()

	stage2Parsed := ra.parseResponse(stage2Response, stage2Candidates)
	result.Tables = stage2Parsed.Tables
	result.RelevantColumns = stage2Parsed.Columns
	result.Reasoning = stage2Parsed.Reasoning
	result.Confidence = stage2Parsed.Confidence
	result.DurationMs = time.Since(start).Milliseconds()

	if ra.config.EnableConfidenceScoring {
		ra.metrics.RecordConfidence(stage2Parsed.Confidence)
	}

	// Compute filtered-out
	allSet := make(map[string]bool)
	for _, t := range allTables {
		allSet[t.Name] = true
	}
	for _, name := range result.Tables {
		delete(allSet, name)
	}
	for name := range allSet {
		result.FilteredOut = append(result.FilteredOut, name)
	}

	if len(result.Tables) > 0 {
		ra.cache.Set(schemaHash, question, result.Tables)
	}

	if ra.logger != nil {
		ra.logger.LogRelevanceAssessment("", question, result.Tables, result.FilteredOut, result.DurationMs, result.FromCache, result.Error)
	}

	return result, nil
}

// callLLMWithRetry calls the LLM with configurable retry and exponential backoff.
// Retries on: timeouts, network errors, empty responses, and unparseable JSON.
// Does NOT retry on: model not found, authentication errors, or context cancellation.
// After all retries are exhausted, returns the last response (even if unparseable)
// so the caller can decide how to handle it (e.g., fallback to keyword discovery).
func (ra *RelevanceAssessor) callLLMWithRetry(ctx context.Context, promptText string) (string, error) {
	timeout := time.Duration(ra.config.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 60 * time.Second
	}

	var lastResponse string
	var gotResponse bool
	for attempt := 0; attempt <= ra.config.MaxRetries; attempt++ {
		if attempt > 0 {
			backoff := time.Duration(attempt*ra.config.RetryBackoffMs) * time.Millisecond
			log.Printf("[Relevance] Retry attempt %d/%d after %v backoff\n", attempt, ra.config.MaxRetries, backoff)
			time.Sleep(backoff)
		}

		llmCtx, cancel := context.WithTimeout(ctx, timeout)
		response, err := ra.llm.GenerateRawFromPrompt(llmCtx, promptText)
		cancel()

		if err != nil {
			// Pass through structured auth errors without wrapping or retrying
			var authErr *llm.LLMAuthError
			if errors.As(err, &authErr) {
				return "", err
			}
			if !isRetryableError(err) {
				return "", fmt.Errorf("non-retryable LLM error: %w", err)
			}
			continue // retry
		}

		gotResponse = true
		lastResponse = response

		// Response returned but might be empty or invalid
		trimmed := strings.TrimSpace(response)
		if trimmed == "" {
			ra.metrics.RecordEmptyResponse()
			continue // retry
		}

		// Validate that response contains at least some JSON-like structure
		if extractJSON(trimmed) == "" {
			ra.metrics.RecordEmptyResponse()
			continue // retry
		}

		// Success
		if attempt > 0 {
			log.Printf("[Relevance] LLM call succeeded after %d retry(s)\n", attempt)
		}
		return response, nil
	}

	// All retries exhausted.
	// If we never got a response at all (all calls errored), return an error.
	// If we got responses but they were all empty/invalid, return the last response
	// so the caller can gracefully fall back instead of failing hard.
	if !gotResponse {
		return "", fmt.Errorf("LLM relevance assessment failed after %d retries", ra.config.MaxRetries)
	}
	return lastResponse, nil
}

// isRetryableError determines whether an LLM error should be retried.
// Retries on: timeouts, network errors, 5xx server errors, 429 rate limits.
// Does NOT retry on: 4xx client errors, context cancellation.
func isRetryableError(err error) bool {
	if err == nil {
		return false
	}
	// Context cancellation is not retryable
	if errors.Is(err, context.Canceled) {
		return false
	}
	// Deadline exceeded IS retryable
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}

	errStr := strings.ToLower(err.Error())

	// Non-retryable: client errors (4xx except 429)
	nonRetryable := []string{
		"status 400", "status 401", "status 403", "status 404",
		"bad request", "unauthorized", "forbidden", "not found",
		"invalid", "unsupported", "not available",
	}
	for _, phrase := range nonRetryable {
		if strings.Contains(errStr, phrase) {
			return false
		}
	}

	// Retryable: timeouts, network issues, 5xx, rate limits
	retryable := []string{
		"timeout", "deadline exceeded", "connection refused",
		"connection reset", "eof", "no such host", "temporary",
		"status 429", "status 5", "rate limit", "too many requests",
	}
	for _, phrase := range retryable {
		if strings.Contains(errStr, phrase) {
			return true
		}
	}

	// Default: don't retry unknown errors to avoid infinite loops on unhandled cases
	return false
}

// parsedResponse holds the fully parsed LLM response
type parsedResponse struct {
	Tables     []string
	Columns    []RelevantColumn
	Reasoning  string
	Confidence float64
}

// parseResponse extracts relevant table names, columns, reasoning, and confidence from the LLM JSON response
func (ra *RelevanceAssessor) parseResponse(response string, candidates []*topology.TableNode) *parsedResponse {
	jsonStr := extractJSON(response)
	if jsonStr == "" {
		ra.metrics.RecordEmptyResponse()
		return &parsedResponse{Confidence: 0.0}
	}

	var parsed struct {
		RelevantTables  []string         `json:"relevant_tables"`
		RelevantColumns []RelevantColumn `json:"relevant_columns,omitempty"`
		Reasoning       string           `json:"reasoning"`
		Confidence      float64          `json:"confidence,omitempty"`
	}
	if err := json.Unmarshal([]byte(jsonStr), &parsed); err != nil {
		ra.metrics.RecordEmptyResponse()
		return &parsedResponse{Confidence: 0.0}
	}

	// Build candidate sets for validation
	candidateSet := make(map[string]bool)
	candidateColumns := make(map[string]bool)
	for _, t := range candidates {
		candidateSet[t.Name] = true
		for _, col := range t.Columns {
			candidateColumns[t.Name+":"+col.Name] = true
		}
	}

	// Validate tables
	var validTables []string
	for _, name := range parsed.RelevantTables {
		name = strings.TrimSpace(name)
		if candidateSet[name] {
			validTables = append(validTables, name)
		} else {
			ra.metrics.RecordHallucinationFiltered()
		}
	}

	// Validate columns if present
	var validColumns []RelevantColumn
	for _, col := range parsed.RelevantColumns {
		col.TableName = strings.TrimSpace(col.TableName)
		col.ColumnName = strings.TrimSpace(col.ColumnName)
		if candidateSet[col.TableName] && candidateColumns[col.TableName+":"+col.ColumnName] {
			validColumns = append(validColumns, col)
		}
	}

	confidence := parsed.Confidence
	if confidence <= 0 || confidence > 1.0 {
		confidence = ra.estimateConfidence(len(validTables), len(parsed.RelevantTables), parsed.Reasoning)
	}

	return &parsedResponse{
		Tables:     validTables,
		Columns:    validColumns,
		Reasoning:  parsed.Reasoning,
		Confidence: confidence,
	}
}

// estimateConfidence estimates confidence when LLM doesn't provide it
func (ra *RelevanceAssessor) estimateConfidence(validCount, totalCount int, reasoning string) float64 {
	if validCount == 0 {
		return 0.0
	}

	// Base confidence from hallucination rate
	hallucinationRate := float64(totalCount-validCount) / float64(totalCount)
	confidence := 1.0 - hallucinationRate*0.5

	// Boost for reasoning provided
	if len(reasoning) > 20 {
		confidence += 0.1
	}

	// Cap at 1.0
	if confidence > 1.0 {
		confidence = 1.0
	}
	return confidence
}

// Metrics returns a snapshot of current metrics
func (ra *RelevanceAssessor) Metrics() MetricsSnapshot {
	return ra.metrics.Snapshot()
}

// CircuitBreakerState returns the current circuit breaker state
func (ra *RelevanceAssessor) CircuitBreakerState() string {
	_, state := ra.circuitBreaker.Stats()
	return state
}

// ClearCache invalidates the relevance cache
func (ra *RelevanceAssessor) ClearCache() {
	ra.cache.Clear()
}

// extractJSON attempts to extract a JSON object from text
func extractJSON(text string) string {
	text = strings.TrimSpace(text)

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

	start := strings.Index(text, "{")
	end := strings.LastIndex(text, "}")
	if start != -1 && end != -1 && end > start {
		return text[start : end+1]
	}

	return ""
}
