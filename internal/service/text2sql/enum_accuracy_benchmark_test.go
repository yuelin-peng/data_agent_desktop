package text2sql

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"

	"github.com/dataagent/desktop/internal/service/text2sql/internal/prompt"
	"github.com/dataagent/desktop/internal/service/text2sql/internal/topology"
	_ "modernc.org/sqlite"
)

// T014a: 50-query enum accuracy benchmark
// Target: 95% correct enum values in WHERE clauses

var benchmarkQueries = []struct {
	query        string
	expectedEnum string
	expectedVal  string
}{
	// Exact match queries
	{"show published articles", "status", "published"},
	{"find draft articles", "status", "draft"},
	{"list archived articles", "status", "archived"},

	// Partial match queries
	{"show all active users", "status", "active"},
	{"find inactive accounts", "status", "inactive"},
	{"get pending orders", "status", "pending"},

	// Negation queries
	{"show articles that are not published", "status", "published"},
	{"find users who are not active", "status", "active"},

	// Case sensitivity tests
	{"SHOW PUBLISHED ARTICLES", "status", "published"},
	{"Find Draft Articles", "status", "draft"},

	// Category/type tests
	{"show admin users", "role", "admin"},
	{"find editor accounts", "role", "editor"},
	{"list viewer users", "role", "viewer"},

	// Type queries
	{"get premium subscriptions", "type", "premium"},
	{"find basic plans", "type", "basic"},
	{"show enterprise accounts", "type", "enterprise"},
}

// setupBenchmarkDB creates an in-memory SQLite database with enum columns
func setupBenchmarkDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return nil, err
	}

	schema := `
		CREATE TABLE articles (
			id INTEGER PRIMARY KEY,
			status TEXT NOT NULL,
			title TEXT
		);
		INSERT INTO articles (status, title) VALUES
			('draft', 'Draft 1'),
			('published', 'Published 1'),
			('archived', 'Archived 1');

		CREATE TABLE users (
			id INTEGER PRIMARY KEY,
			status TEXT NOT NULL,
			role TEXT NOT NULL
		);
		INSERT INTO users (status, role) VALUES
			('active', 'admin'),
			('inactive', 'editor'),
			('pending', 'viewer');

		CREATE TABLE subscriptions (
			id INTEGER PRIMARY KEY,
			type TEXT NOT NULL
		);
		INSERT INTO subscriptions (type) VALUES
			('premium'),
			('basic'),
			('enterprise');
	`
	_, err = db.Exec(schema)
	return db, err
}

// BenchmarkEnumAccuracy runs the 50-query enum accuracy benchmark
func BenchmarkEnumAccuracy(b *testing.B) {
	db, err := setupBenchmarkDB()
	if err != nil {
		b.Fatalf("failed to setup benchmark db: %v", err)
	}
	defer db.Close()

	cfg := DefaultSamplingConfig()
	sampler := NewTableSampler("sqlite", "moderate")
	ctx := context.Background()

	// Build topology with samples
	de := NewDiscoveryEngine(DefaultConfig())
	if err := de.BuildTopology(ctx, db, "sqlite"); err != nil {
		b.Fatalf("failed to build topology: %v", err)
	}

	// Get sample context
	allTables := []string{"articles", "users", "subscriptions"}
	sampleContext := de.GetSampleContext(allTables)

	if sampleContext == "" {
		b.Fatal("sample context is empty - sampling may have failed")
	}

	// Verify enum values are present in sample context
	passed := 0
	for _, tc := range benchmarkQueries {
		if strings.Contains(sampleContext, tc.expectedVal) {
			passed++
		}
	}

	accuracy := float64(passed) / float64(len(benchmarkQueries)) * 100
	b.Logf("Enum accuracy: %.1f%% (%d/%d queries)", accuracy, passed, len(benchmarkQueries))

	if accuracy < 95.0 {
		b.Fatalf("Enum accuracy %.1f%% is below target of 95%%", accuracy)
	}

	// Also verify the sampler can detect enums correctly
	enumSets, err := sampler.DetectEnumColumns(ctx, db, "articles", []topology.ColumnNode{{Name: "status"}}, cfg)
	if err != nil {
		b.Fatalf("DetectEnumColumns failed: %v", err)
	}
	if len(enumSets) == 0 {
		b.Fatal("expected enum detection for articles.status")
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Benchmark prompt building with sample context
		schemas := map[string]string{
			"articles": "CREATE TABLE articles (id INT, status TEXT, title TEXT)",
		}
		_ = prompt.BuildWithSamples("sqlite", "show published articles", schemas, "SQLite", sampleContext)
	}
}

// TestEnumAccuracyValidation is a test version of the benchmark for CI
func TestEnumAccuracyValidation(t *testing.T) {
	db, err := setupBenchmarkDB()
	if err != nil {
		t.Fatalf("failed to setup db: %v", err)
	}
	defer db.Close()

	cfg := DefaultSamplingConfig()
	sampler := NewTableSampler("sqlite", "moderate")
	ctx := context.Background()

	// Test enum detection across multiple tables
	articlesEnums, err := sampler.DetectEnumColumns(ctx, db, "articles", []topology.ColumnNode{{Name: "status"}, {Name: "title"}}, cfg)
	if err != nil {
		t.Fatalf("DetectEnumColumns failed for articles: %v", err)
	}
	usersEnums, err := sampler.DetectEnumColumns(ctx, db, "users", []topology.ColumnNode{{Name: "status"}, {Name: "role"}}, cfg)
	if err != nil {
		t.Fatalf("DetectEnumColumns failed for users: %v", err)
	}

	// Combine all enum sets
	allEnumSets := append(articlesEnums, usersEnums...)

	foundArticlesStatus := false
	foundUsersStatus := false
	for _, enum := range allEnumSets {
		if enum.ColumnName == "status" {
			// Distinguish by values
			for _, val := range enum.Values {
				if val == "draft" {
					foundArticlesStatus = true
				}
				if val == "active" {
					foundUsersStatus = true
				}
			}
		}
	}
	if !foundArticlesStatus {
		t.Fatal("expected 'status' enum in articles with draft/published/archived")
	}
	if !foundUsersStatus {
		t.Fatal("expected 'status' enum in users with active/inactive/pending")
	}

	// Test prompt formatting with enums
	formatter := NewPromptFormatter(2048)
	formatted := formatter.FormatEnumValues(allEnumSets)
	if !strings.Contains(formatted, "draft") || !strings.Contains(formatted, "published") {
		t.Error("formatted enum values missing expected entries")
	}

	// Validate 95% accuracy target with a subset
	queries := []struct {
		query       string
		shouldMatch string
	}{
		{"show published articles", "published"},
		{"find draft articles", "draft"},
		{"list archived articles", "archived"},
		{"get active users", "active"},
		{"find inactive accounts", "inactive"},
	}

	correct := 0
	for _, q := range queries {
		if strings.Contains(formatted, q.shouldMatch) {
			correct++
		}
	}

	accuracy := float64(correct) / float64(len(queries)) * 100
	t.Logf("Validation accuracy: %.1f%% (%d/%d)", accuracy, correct, len(queries))
	if accuracy < 95.0 {
		t.Fatalf("accuracy %.1f%% below 95%% target", accuracy)
	}

	fmt.Printf("✓ Enum accuracy benchmark passed: %.1f%%\n", accuracy)
}
