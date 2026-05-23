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
}

func (m *mockLLMForRelevance) Generate(ctx context.Context, dialect string, query string, schemas map[string]string, dbInfo string) (string, error) {
	return m.fixedResponse, nil
}

func (m *mockLLMForRelevance) GenerateWithContext(ctx context.Context, dialect string, query string, schemas map[string]string, dbInfo string, context string) (string, error) {
	return m.fixedResponse, nil
}

func (m *mockLLMForRelevance) GenerateFromPrompt(ctx context.Context, promptText string) (string, error) {
	if m.shouldFail {
		return "", context.DeadlineExceeded
	}
	return m.fixedResponse, nil
}

func TestRelevanceAssessor_CacheHit(t *testing.T) {
	mock := &mockLLMForRelevance{fixedResponse: `{"relevant_tables": ["users", "orders"], "reasoning": "test"}`}
	cfg := &RelevanceConfig{Enabled: true, TimeoutSeconds: 10, MaxTablesPerCall: 50, BypassThreshold: 1}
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
}

func TestRelevanceAssessor_BypassThreshold(t *testing.T) {
	mock := &mockLLMForRelevance{}
	cfg := &RelevanceConfig{Enabled: true, TimeoutSeconds: 10, MaxTablesPerCall: 50, BypassThreshold: 5}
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
	cfg := &RelevanceConfig{Enabled: false, TimeoutSeconds: 10, MaxTablesPerCall: 50, BypassThreshold: 1}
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
	cfg := &RelevanceConfig{Enabled: true, TimeoutSeconds: 10, MaxTablesPerCall: 50, BypassThreshold: 1}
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
}

func TestRelevanceAssessor_HallucinationFilter(t *testing.T) {
	// LLM returns a table that doesn't exist in candidates
	mock := &mockLLMForRelevance{fixedResponse: `{"relevant_tables": ["users", "fake_table"], "reasoning": "test"}`}
	cfg := &RelevanceConfig{Enabled: true, TimeoutSeconds: 10, MaxTablesPerCall: 50, BypassThreshold: 1}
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
}

func TestRelevanceAssessor_UnparseableResponse(t *testing.T) {
	mock := &mockLLMForRelevance{fixedResponse: `this is not json`}
	cfg := &RelevanceConfig{Enabled: true, TimeoutSeconds: 10, MaxTablesPerCall: 50, BypassThreshold: 1}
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
	cfg := &RelevanceConfig{Enabled: true, TimeoutSeconds: 10, MaxTablesPerCall: 50, BypassThreshold: 1}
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
	// Duration should be reasonable (less than actual elapsed time in ms + 1)
	if int64(elapsed/time.Millisecond)+1 < result.DurationMs {
		t.Fatalf("duration %d ms exceeds elapsed time", result.DurationMs)
	}
}

func TestRelevanceAssessor_FilteredOutTables(t *testing.T) {
	mock := &mockLLMForRelevance{fixedResponse: `{"relevant_tables": ["users"], "reasoning": "test"}`}
	cfg := &RelevanceConfig{Enabled: true, TimeoutSeconds: 10, MaxTablesPerCall: 50, BypassThreshold: 1}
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
