package e2e

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/dataagent/desktop/internal/service/text2sql"
	_ "modernc.org/sqlite"
)

// T030a: E2E window test — "Connect DB → Build Topology → Ask Question → Verify Enum Accuracy"
func TestE2E_TopologySampling(t *testing.T) {
	// Setup in-memory SQLite database
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	schema := `
		CREATE TABLE articles (
			id INTEGER PRIMARY KEY,
			status TEXT NOT NULL,
			title TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);
		INSERT INTO articles (status, title) VALUES
			('draft', 'First Draft'),
			('published', 'Published Post'),
			('archived', 'Old Archive');

		CREATE TABLE users (
			id INTEGER PRIMARY KEY,
			name TEXT NOT NULL,
			email TEXT,
			role TEXT NOT NULL
		);
		INSERT INTO users (name, email, role) VALUES
			('Alice', 'alice@example.com', 'admin'),
			('Bob', 'bob@example.com', 'editor'),
			('Charlie', 'charlie@example.com', 'viewer');
	`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("failed to create schema: %v", err)
	}

	// Stage 1: Connect DB (simulated)
	t.Log("Stage 1: Database connected")

	// Stage 2: Build Topology with Sampling
	cfg := text2sql.DefaultConfig()
	cfg.Sampling.Enabled = true
	cfg.Sampling.MaxRowsPerTable = 10
	cfg.Sampling.MaxEnumValues = 50
	cfg.Sampling.PIIFilterLevel = "moderate"
	cfg.Sampling.TimeoutSeconds = 5

	de := text2sql.NewDiscoveryEngine(cfg)
	ctx := context.Background()

	start := time.Now()
	if err := de.BuildTopology(ctx, db, "sqlite"); err != nil {
		t.Fatalf("BuildTopology failed: %v", err)
	}
	duration := time.Since(start)
	t.Logf("Stage 2: Topology built in %v", duration)

	// Verify topology has sample data
	articles, err := de.Discover("show articles")
	if err != nil || articles == nil {
		t.Fatalf("Discovery failed: %v", err)
	}

	// Stage 3: Verify enum accuracy
	sampleContext := de.GetSampleContext(articles.Tables)
	if sampleContext == "" {
		t.Fatal("Stage 3 FAILED: No sample context available")
	}

	// Verify enum values are present
	if !contains(sampleContext, "published") || !contains(sampleContext, "draft") || !contains(sampleContext, "archived") {
		t.Fatal("Stage 3 FAILED: Enum values not found in sample context")
	}

	// Verify PII masking in moderate mode
	if contains(sampleContext, "alice@example.com") {
		t.Fatal("Stage 3 FAILED: PII not masked in sample context")
	}

	t.Log("Stage 3: Enum accuracy verified — sample data includes correct enum values and PII is masked")

	// Stage 4: Verify performance (< 2 seconds for small schema)
	if duration > 2*time.Second {
		t.Logf("WARNING: Topology build took %v, exceeding 2s target", duration)
	} else {
		t.Logf("Stage 4: Performance OK — built in %v", duration)
	}

	// Stage 5: Verify sampling observability
	tables := []string{"articles", "users"}
	for _, tableName := range tables {
		table := de.GetTableSchema(tableName)
		if table == "" {
			t.Fatalf("Stage 5 FAILED: Table %s schema not found", tableName)
		}
	}

	t.Log("Stage 5: All tables discovered with schema")
	t.Log("✓ E2E test passed: Connect → Build Topology → Verify Enum Accuracy")
}

// TestE2E_SamplingDisabled validates behavior when sampling is disabled
func TestE2E_SamplingDisabled(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	if _, err := db.Exec("CREATE TABLE test (id INTEGER PRIMARY KEY, status TEXT)"); err != nil {
		t.Fatalf("failed to create table: %v", err)
	}

	cfg := text2sql.DefaultConfig()
	cfg.Sampling.Enabled = false

	de := text2sql.NewDiscoveryEngine(cfg)
	ctx := context.Background()

	if err := de.BuildTopology(ctx, db, "sqlite"); err != nil {
		t.Fatalf("BuildTopology failed: %v", err)
	}

	sampleContext := de.GetSampleContext([]string{"test"})
	if sampleContext != "" {
		t.Error("Expected empty sample context when sampling is disabled")
	}
}

// TestE2E_GracefulDegradation validates fallback when sampling fails
func TestE2E_GracefulDegradation(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	// Create table but don't insert any data
	if _, err := db.Exec("CREATE TABLE empty (id INTEGER PRIMARY KEY, status TEXT)"); err != nil {
		t.Fatalf("failed to create table: %v", err)
	}

	cfg := text2sql.DefaultConfig()
	cfg.Sampling.Enabled = true

	de := text2sql.NewDiscoveryEngine(cfg)
	ctx := context.Background()

	// Should not fail even though table is empty
	if err := de.BuildTopology(ctx, db, "sqlite"); err != nil {
		t.Fatalf("BuildTopology failed on empty table: %v", err)
	}

	t.Log("✓ Graceful degradation test passed — empty table handled without error")
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
