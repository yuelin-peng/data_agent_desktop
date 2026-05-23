package text2sql

import (
	"sync"
	"sync/atomic"
)

// RelevanceMetrics collects performance and quality metrics for relevance assessment.
// All fields are thread-safe via atomic operations or mutex.
type RelevanceMetrics struct {
	// Cache metrics
	cacheHits   int64
	cacheMisses int64

	// LLM call metrics
	llmCalls       int64
	llmErrors      int64
	llmTimeouts    int64
	totalLatencyMs int64

	// Quality metrics
	hallucinationsFiltered int64
	fallbacksToKeywords    int64
	fallbacksToAllTables   int64
	emptyResponses         int64

	// Circuit breaker metrics
	circuitBreakerOpens int64
	circuitBlocked      int64

	// Confidence metrics (only when scoring enabled)
	highConfidence int64
	lowConfidence  int64

	mu sync.RWMutex
	// Per-table accuracy tracking (table name -> correct/incorrect)
	tableAccuracy map[string]*TableAccuracyStats
}

// TableAccuracyStats tracks accuracy per table
type TableAccuracyStats struct {
	Selected    int64
	Correct     int64
	FilteredOut int64
}

// NewRelevanceMetrics creates a new metrics collector
func NewRelevanceMetrics() *RelevanceMetrics {
	return &RelevanceMetrics{
		tableAccuracy: make(map[string]*TableAccuracyStats),
	}
}

// RecordCacheHit increments cache hit counter
func (m *RelevanceMetrics) RecordCacheHit() {
	atomic.AddInt64(&m.cacheHits, 1)
}

// RecordCacheMiss increments cache miss counter
func (m *RelevanceMetrics) RecordCacheMiss() {
	atomic.AddInt64(&m.cacheMisses, 1)
}

// RecordLLMCall records a successful LLM call with latency
func (m *RelevanceMetrics) RecordLLMCall(latencyMs int64) {
	atomic.AddInt64(&m.llmCalls, 1)
	atomic.AddInt64(&m.totalLatencyMs, latencyMs)
}

// RecordLLMError records an LLM call error
func (m *RelevanceMetrics) RecordLLMError() {
	atomic.AddInt64(&m.llmErrors, 1)
}

// RecordLLMTimeout records an LLM timeout
func (m *RelevanceMetrics) RecordLLMTimeout() {
	atomic.AddInt64(&m.llmTimeouts, 1)
}

// RecordHallucinationFiltered records a filtered hallucination
func (m *RelevanceMetrics) RecordHallucinationFiltered() {
	atomic.AddInt64(&m.hallucinationsFiltered, 1)
}

// RecordFallbackToKeywords records a fallback to keyword results
func (m *RelevanceMetrics) RecordFallbackToKeywords() {
	atomic.AddInt64(&m.fallbacksToKeywords, 1)
}

// RecordFallbackToAllTables records a fallback to all tables
func (m *RelevanceMetrics) RecordFallbackToAllTables() {
	atomic.AddInt64(&m.fallbacksToAllTables, 1)
}

// RecordEmptyResponse records an empty LLM response
func (m *RelevanceMetrics) RecordEmptyResponse() {
	atomic.AddInt64(&m.emptyResponses, 1)
}

// RecordCircuitBreakerOpen records when circuit breaker opens
func (m *RelevanceMetrics) RecordCircuitBreakerOpen() {
	atomic.AddInt64(&m.circuitBreakerOpens, 1)
}

// RecordCircuitBlocked records a request blocked by circuit breaker
func (m *RelevanceMetrics) RecordCircuitBlocked() {
	atomic.AddInt64(&m.circuitBlocked, 1)
}

// RecordConfidence records confidence level
func (m *RelevanceMetrics) RecordConfidence(confidence float64) {
	if confidence >= 0.7 {
		atomic.AddInt64(&m.highConfidence, 1)
	} else {
		atomic.AddInt64(&m.lowConfidence, 1)
	}
}

// RecordTableSelection records table selection for accuracy tracking
func (m *RelevanceMetrics) RecordTableSelection(tableName string, wasSelected bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	stats, ok := m.tableAccuracy[tableName]
	if !ok {
		stats = &TableAccuracyStats{}
		m.tableAccuracy[tableName] = stats
	}
	if wasSelected {
		stats.Selected++
	} else {
		stats.FilteredOut++
	}
}

// Snapshot returns a point-in-time snapshot of all metrics
func (m *RelevanceMetrics) Snapshot() MetricsSnapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()

	llmCalls := atomic.LoadInt64(&m.llmCalls)
	var avgLatencyMs int64
	if llmCalls > 0 {
		avgLatencyMs = atomic.LoadInt64(&m.totalLatencyMs) / llmCalls
	}

	totalCache := atomic.LoadInt64(&m.cacheHits) + atomic.LoadInt64(&m.cacheMisses)
	var cacheHitRate float64
	if totalCache > 0 {
		cacheHitRate = float64(atomic.LoadInt64(&m.cacheHits)) / float64(totalCache)
	}

	return MetricsSnapshot{
		CacheHits:              atomic.LoadInt64(&m.cacheHits),
		CacheMisses:            atomic.LoadInt64(&m.cacheMisses),
		CacheHitRate:           cacheHitRate,
		LLMCalls:               llmCalls,
		LLMErrors:              atomic.LoadInt64(&m.llmErrors),
		LLMTimeouts:            atomic.LoadInt64(&m.llmTimeouts),
		AvgLatencyMs:           avgLatencyMs,
		HallucinationsFiltered: atomic.LoadInt64(&m.hallucinationsFiltered),
		FallbacksToKeywords:    atomic.LoadInt64(&m.fallbacksToKeywords),
		FallbacksToAllTables:   atomic.LoadInt64(&m.fallbacksToAllTables),
		EmptyResponses:         atomic.LoadInt64(&m.emptyResponses),
		CircuitBreakerOpens:    atomic.LoadInt64(&m.circuitBreakerOpens),
		CircuitBlocked:         atomic.LoadInt64(&m.circuitBlocked),
		HighConfidence:         atomic.LoadInt64(&m.highConfidence),
		LowConfidence:          atomic.LoadInt64(&m.lowConfidence),
		TableAccuracy:          m.copyTableAccuracy(),
	}
}

func (m *RelevanceMetrics) copyTableAccuracy() map[string]TableAccuracyStats {
	copied := make(map[string]TableAccuracyStats, len(m.tableAccuracy))
	for k, v := range m.tableAccuracy {
		copied[k] = TableAccuracyStats{
			Selected:    atomic.LoadInt64(&v.Selected),
			Correct:     atomic.LoadInt64(&v.Correct),
			FilteredOut: atomic.LoadInt64(&v.FilteredOut),
		}
	}
	return copied
}

// MetricsSnapshot is a read-only snapshot of metrics at a point in time
type MetricsSnapshot struct {
	CacheHits              int64                         `json:"cache_hits"`
	CacheMisses            int64                         `json:"cache_misses"`
	CacheHitRate           float64                       `json:"cache_hit_rate"`
	LLMCalls               int64                         `json:"llm_calls"`
	LLMErrors              int64                         `json:"llm_errors"`
	LLMTimeouts            int64                         `json:"llm_timeouts"`
	AvgLatencyMs           int64                         `json:"avg_latency_ms"`
	HallucinationsFiltered int64                         `json:"hallucinations_filtered"`
	FallbacksToKeywords    int64                         `json:"fallbacks_to_keywords"`
	FallbacksToAllTables   int64                         `json:"fallbacks_to_all_tables"`
	EmptyResponses         int64                         `json:"empty_responses"`
	CircuitBreakerOpens    int64                         `json:"circuit_breaker_opens"`
	CircuitBlocked         int64                         `json:"circuit_blocked"`
	HighConfidence         int64                         `json:"high_confidence"`
	LowConfidence          int64                         `json:"low_confidence"`
	TableAccuracy          map[string]TableAccuracyStats `json:"table_accuracy,omitempty"`
}
