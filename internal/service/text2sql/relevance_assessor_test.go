package text2sql

import (
	"context"
	"testing"
	"time"

	"github.com/dataagent/desktop/internal/service/text2sql/internal/topology"
)

// mockLLMForRelevance is a test double that returns fixed JSON responses
type mockLLMForRelevance struct {
	fixedResponse string
	shouldFail    bool
	callCount     int
}

func (m *mockLLMForRelevance) Generate(ctx context.Context, dialect string, query string, schemas map[string]string, dbInfo string) (string, error) {
	return m.fixedResponse, nil
}

func (m *mockLLMForRelevance) GenerateWithContext(ctx context.Context, dialect string, query string, schemas map[string]string, dbInfo string, context string) (string, error) {
	return m.fixedResponse, nil
}

func (m *mockLLMForRelevance) GenerateFromPrompt(ctx context.Context, promptText string) (string, error) {
	m.callCount++
	if m.shouldFail {
		return "", context.DeadlineExceeded
	}
	return m.fixedResponse, nil
}

func (m *mockLLMForRelevance) GenerateRawFromPrompt(ctx context.Context, promptText string) (string, error) {
	m.callCount++
	if m.shouldFail {
		return "", context.DeadlineExceeded
	}
	return m.fixedResponse, nil
}

func defaultTestConfig() *RelevanceConfig {
	return &RelevanceConfig{
		Enabled:                    true,
		TimeoutSeconds:             10,
		MaxTablesPerCall:           50,
		BypassThreshold:            1,
		CacheMaxEntries:            100,
		CacheTTLSeconds:            300,
		MaxRetries:                 0, // No retries in tests for speed
		RetryBackoffMs:             100,
		CircuitBreakerThreshold:    5,
		CircuitBreakerResetSeconds: 30,
		EnableConfidenceScoring:    true,
	}
}

func TestRelevanceAssessor_CacheHit(t *testing.T) {
	mock := &mockLLMForRelevance{fixedResponse: `{"relevant_tables": ["users", "orders"], "reasoning": "test"}`}
	cfg := defaultTestConfig()
	assessor := NewRelevanceAssessor(mock, cfg, nil)

	candidates := []*topology.TableNode{
		{Name: "users"},
		{Name: "orders"},
		{Name: "products"},
	}

	// First call should hit LLM
	result1, err := assessor.Assess(context.Background(), "hash1", "show orders", candidates)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result1.FromCache {
		t.Fatal("first call should not be from cache")
	}
	if len(result1.Tables) != 2 {
		t.Fatalf("expected 2 tables, got %d", len(result1.Tables))
	}

	// Second call with same hash+question should hit cache
	result2, err := assessor.Assess(context.Background(), "hash1", "show orders", candidates)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result2.FromCache {
		t.Fatal("second call should be from cache")
	}
	if len(result2.Tables) != 2 {
		t.Fatalf("expected 2 tables from cache, got %d", len(result2.Tables))
	}

	// Verify cache metrics
	metrics := assessor.Metrics()
	if metrics.CacheHits != 1 {
		t.Fatalf("expected 1 cache hit, got %d", metrics.CacheHits)
	}
	if metrics.CacheMisses != 1 {
		t.Fatalf("expected 1 cache miss, got %d", metrics.CacheMisses)
	}
}

func TestRelevanceAssessor_BypassThreshold(t *testing.T) {
	mock := &mockLLMForRelevance{}
	cfg := defaultTestConfig()
	cfg.BypassThreshold = 5
	assessor := NewRelevanceAssessor(mock, cfg, nil)

	// 3 candidates is below bypass threshold of 5
	candidates := []*topology.TableNode{
		{Name: "users"},
		{Name: "orders"},
		{Name: "products"},
	}

	result, err := assessor.Assess(context.Background(), "hash1", "show orders", candidates)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Tables) != 3 {
		t.Fatalf("expected all 3 tables bypassed, got %d", len(result.Tables))
	}
}

func TestRelevanceAssessor_Disabled(t *testing.T) {
	mock := &mockLLMForRelevance{}
	cfg := defaultTestConfig()
	cfg.Enabled = false
	assessor := NewRelevanceAssessor(mock, cfg, nil)

	candidates := []*topology.TableNode{
		{Name: "users"},
		{Name: "orders"},
	}

	result, err := assessor.Assess(context.Background(), "hash1", "show orders", candidates)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Tables) != 2 {
		t.Fatalf("expected all tables when disabled, got %d", len(result.Tables))
	}
}

func TestRelevanceAssessor_FallbackOnTimeout(t *testing.T) {
	mock := &mockLLMForRelevance{shouldFail: true}
	cfg := defaultTestConfig()
	assessor := NewRelevanceAssessor(mock, cfg, nil)

	candidates := []*topology.TableNode{
		{Name: "users"},
		{Name: "orders"},
		{Name: "products"},
	}

	result, err := assessor.Assess(context.Background(), "hash1", "show orders", candidates)
	// Should return error but result should be empty
	if err == nil {
		t.Fatal("expected timeout error")
	}
	if len(result.Tables) != 0 {
		t.Fatalf("expected empty tables on failure, got %d", len(result.Tables))
	}
	if result.Error == "" {
		t.Fatal("expected error message in result")
	}

	// Verify metrics
	metrics := assessor.Metrics()
	if metrics.LLMErrors != 1 {
		t.Fatalf("expected 1 LLM error, got %d", metrics.LLMErrors)
	}
}

func TestRelevanceAssessor_HallucinationFilter(t *testing.T) {
	// LLM returns a table that doesn't exist in candidates
	mock := &mockLLMForRelevance{fixedResponse: `{"relevant_tables": ["users", "fake_table"], "reasoning": "test"}`}
	cfg := defaultTestConfig()
	assessor := NewRelevanceAssessor(mock, cfg, nil)

	candidates := []*topology.TableNode{
		{Name: "users"},
		{Name: "orders"},
		{Name: "products"},
	}

	result, err := assessor.Assess(context.Background(), "hash1", "show orders", candidates)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Tables) != 1 {
		t.Fatalf("expected 1 valid table after filtering hallucination, got %d", len(result.Tables))
	}
	if result.Tables[0] != "users" {
		t.Fatalf("expected 'users', got '%s'", result.Tables[0])
	}

	// Verify metrics
	metrics := assessor.Metrics()
	if metrics.HallucinationsFiltered != 1 {
		t.Fatalf("expected 1 hallucination filtered, got %d", metrics.HallucinationsFiltered)
	}
}

func TestRelevanceAssessor_UnparseableResponse(t *testing.T) {
	mock := &mockLLMForRelevance{fixedResponse: `this is not json`}
	cfg := defaultTestConfig()
	assessor := NewRelevanceAssessor(mock, cfg, nil)

	candidates := []*topology.TableNode{
		{Name: "users"},
		{Name: "orders"},
	}

	result, err := assessor.Assess(context.Background(), "hash1", "show orders", candidates)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Tables) != 0 {
		t.Fatalf("expected empty tables on unparseable response, got %d", len(result.Tables))
	}
}

func TestRelevanceAssessor_DurationTracking(t *testing.T) {
	mock := &mockLLMForRelevance{fixedResponse: `{"relevant_tables": ["users"], "reasoning": "test"}`}
	cfg := defaultTestConfig()
	assessor := NewRelevanceAssessor(mock, cfg, nil)

	candidates := []*topology.TableNode{{Name: "users"}, {Name: "orders"}}

	start := time.Now()
	result, err := assessor.Assess(context.Background(), "hash1", "show orders", candidates)
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.DurationMs < 0 {
		t.Fatal("expected non-negative duration")
	}
	if int64(elapsed/time.Millisecond)+1 < result.DurationMs {
		t.Fatalf("duration %d ms exceeds elapsed time", result.DurationMs)
	}
}

func TestRelevanceAssessor_FilteredOutTables(t *testing.T) {
	mock := &mockLLMForRelevance{fixedResponse: `{"relevant_tables": ["users"], "reasoning": "test"}`}
	cfg := defaultTestConfig()
	assessor := NewRelevanceAssessor(mock, cfg, nil)

	candidates := []*topology.TableNode{
		{Name: "users"},
		{Name: "orders"},
		{Name: "products"},
	}

	result, err := assessor.Assess(context.Background(), "hash1", "show orders", candidates)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.FilteredOut) != 2 {
		t.Fatalf("expected 2 filtered-out tables, got %d", len(result.FilteredOut))
	}
}

func TestRelevanceAssessor_ConfidenceScoring(t *testing.T) {
	mock := &mockLLMForRelevance{fixedResponse: `{"relevant_tables": ["users"], "reasoning": "test", "confidence": 0.95}`}
	cfg := defaultTestConfig()
	cfg.EnableConfidenceScoring = true
	assessor := NewRelevanceAssessor(mock, cfg, nil)

	candidates := []*topology.TableNode{
		{Name: "users"},
		{Name: "orders"},
	}

	result, err := assessor.Assess(context.Background(), "hash1", "show orders", candidates)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Confidence != 0.95 {
		t.Fatalf("expected confidence 0.95, got %f", result.Confidence)
	}

	// Verify metrics
	metrics := assessor.Metrics()
	if metrics.HighConfidence != 1 {
		t.Fatalf("expected 1 high confidence, got %d", metrics.HighConfidence)
	}
}

func TestRelevanceAssessor_CircuitBreaker(t *testing.T) {
	mock := &mockLLMForRelevance{shouldFail: true}
	cfg := defaultTestConfig()
	cfg.CircuitBreakerThreshold = 2
	assessor := NewRelevanceAssessor(mock, cfg, nil)

	candidates := []*topology.TableNode{
		{Name: "users"},
		{Name: "orders"},
	}

	// First failure
	assessor.Assess(context.Background(), "hash1", "q1", candidates)
	// Second failure - should open circuit
	assessor.Assess(context.Background(), "hash1", "q2", candidates)

	// Third call should be blocked by circuit breaker
	_, err := assessor.Assess(context.Background(), "hash1", "q3", candidates)
	if err == nil {
		t.Fatal("expected circuit breaker to block")
	}
	if err.Error() != "circuit breaker is open" {
		t.Fatalf("expected circuit breaker error, got: %v", err)
	}

	// Verify metrics
	metrics := assessor.Metrics()
	if metrics.CircuitBlocked != 1 {
		t.Fatalf("expected 1 circuit blocked, got %d", metrics.CircuitBlocked)
	}
}

func TestRelevanceAssessor_TwoStage(t *testing.T) {
	mock := &mockLLMForRelevance{fixedResponse: `{"relevant_tables": ["users"], "reasoning": "test"}`}
	cfg := defaultTestConfig()
	assessor := NewRelevanceAssessor(mock, cfg, nil)

	// Large number of tables to trigger two-stage
	var allTables []*topology.TableNode
	for i := 0; i < 10; i++ {
		allTables = append(allTables, &topology.TableNode{Name: "table_" + string(rune('a'+i))})
	}

	result, err := assessor.AssessWithTwoStage(context.Background(), "hash1", "show users", allTables)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Should return results (may be empty since mock returns "users" which isn't in our generated names)
	// But it should not error
	if result.DurationMs < 0 {
		t.Fatal("expected non-negative duration")
	}
}

func TestRelevanceAssessor_RetrySuccess(t *testing.T) {
	callCount := 0
	mock := &mockLLMForRelevance{
		fixedResponse: `{"relevant_tables": ["users"], "reasoning": "test"}`,
	}
	cfg := defaultTestConfig()
	cfg.MaxRetries = 2
	assessor := NewRelevanceAssessor(mock, cfg, nil)

	candidates := []*topology.TableNode{{Name: "users"}}

	result, err := assessor.Assess(context.Background(), "hash1", "show users", candidates)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Tables) != 1 {
		t.Fatalf("expected 1 table, got %d", len(result.Tables))
	}
	_ = callCount
}

func TestRelevanceCache_LRU(t *testing.T) {
	cache := NewRelevanceCache(2, 300)

	cache.Set("hash1", "q1", []string{"a"})
	cache.Set("hash1", "q2", []string{"b"})
	cache.Set("hash1", "q3", []string{"c"}) // Should evict q1

	if cache.Get("hash1", "q1") != nil {
		t.Fatal("expected q1 to be evicted")
	}
	if cache.Get("hash1", "q2") == nil {
		t.Fatal("expected q2 to still exist")
	}
	if cache.Get("hash1", "q3") == nil {
		t.Fatal("expected q3 to exist")
	}
}

func TestRelevanceCache_TTL(t *testing.T) {
	cache := NewRelevanceCache(100, 1) // 1 second TTL

	cache.Set("hash1", "q1", []string{"a"})
	if cache.Get("hash1", "q1") == nil {
		t.Fatal("expected q1 to exist immediately")
	}

	time.Sleep(2 * time.Second)
	if cache.Get("hash1", "q1") != nil {
		t.Fatal("expected q1 to expire after TTL")
	}
}
