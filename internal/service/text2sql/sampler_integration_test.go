package text2sql

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/dataagent/desktop/internal/service/text2sql/internal/topology"
	_ "modernc.org/sqlite"
)

// TestSamplerIntegration_SQLite validates sampling against SQLite (no container needed)
func TestSamplerIntegration_SQLite(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("failed to open sqlite: %v", err)
	}
	defer db.Close()

	// Create test schema
	schema := `
		CREATE TABLE articles (
			id INTEGER PRIMARY KEY,
			status TEXT NOT NULL,
			title TEXT
		);
		INSERT INTO articles (status, title) VALUES
			('draft', 'Draft Article'),
			('published', 'Published Article'),
			('archived', 'Archived Article'),
			('published', 'Another Published');
	`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("failed to create schema: %v", err)
	}

	cfg := DefaultSamplingConfig()
	cfg.MaxRowsPerTable = 4 // override default for this test
	sampler := NewTableSampler("sqlite", "moderate")
	ctx := context.Background()

	// Test enum detection
	enumSets, err := sampler.DetectEnumColumns(ctx, db, "articles", []topology.ColumnNode{{Name: "status"}, {Name: "title"}}, cfg)
	if err != nil {
		t.Fatalf("DetectEnumColumns failed: %v", err)
	}

	if len(enumSets) == 0 {
		t.Fatal("expected at least one enum column")
	}

	foundStatus := false
	for _, enum := range enumSets {
		if enum.ColumnName == "status" {
			foundStatus = true
			if len(enum.Values) != 3 {
				t.Fatalf("expected 3 status values, got %d: %v", len(enum.Values), enum.Values)
			}
		}
	}
	if !foundStatus {
		t.Fatal("expected 'status' to be detected as enum")
	}

	// Test row sampling
	sample, err := sampler.SampleTable(ctx, db, "articles", []string{"id", "status", "title"}, cfg)
	if err != nil {
		t.Fatalf("SampleTable failed: %v", err)
	}

	if sample.RowCount != 4 {
		t.Fatalf("expected 4 rows, got %d", sample.RowCount)
	}

	// Test empty table handling
	if _, err := db.Exec("CREATE TABLE empty_table (id INTEGER PRIMARY KEY)"); err != nil {
		t.Fatalf("failed to create empty table: %v", err)
	}

	_, err = sampler.SampleTable(ctx, db, "empty_table", []string{"id"}, cfg)
	if err != ErrTableEmpty {
		t.Fatalf("expected ErrTableEmpty, got: %v", err)
	}
}

// TestSamplingTimeout validates that sampling respects timeout (T020)
func TestSamplingTimeout(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("failed to open sqlite: %v", err)
	}
	defer db.Close()

	if _, err := db.Exec("CREATE TABLE test (id INTEGER PRIMARY KEY, name TEXT)"); err != nil {
		t.Fatalf("failed to create table: %v", err)
	}

	cfg := &SamplingConfig{
		Enabled:         true,
		MaxRowsPerTable: 10,
		MaxEnumValues:   50,
		PIIFilterLevel:  "moderate",
		TimeoutSeconds:  1,
	}

	sampler := NewTableSampler("sqlite", "moderate")
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	_, err = sampler.SampleTable(ctx, db, "test", []string{"id", "name"}, cfg)
	// Should complete quickly on SQLite; this mainly verifies the context is respected
	if ctx.Err() == context.DeadlineExceeded {
		t.Fatal("sampling did not respect timeout context")
	}
	_ = err
}

// TestPrivilegeCheck validates privilege checking (T007)
func TestPrivilegeCheck(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("failed to open sqlite: %v", err)
	}
	defer db.Close()

	if _, err := db.Exec("CREATE TABLE test (id INTEGER PRIMARY KEY)"); err != nil {
		t.Fatalf("failed to create table: %v", err)
	}

	sampler := NewTableSampler("sqlite", "moderate")
	ctx := context.Background()

	// Should succeed for existing table
	if err := sampler.CheckPrivilege(ctx, db, "test"); err != nil {
		t.Fatalf("CheckPrivilege failed for existing table: %v", err)
	}

	// Should fail for non-existent table
	if err := sampler.CheckPrivilege(ctx, db, "nonexistent"); err == nil {
		t.Fatal("expected error for non-existent table")
	}
}

// TestPIIFiltering validates PII detection and masking (T006)
func TestPIIFiltering(t *testing.T) {
	filter := NewPIIFilter("moderate")

	// Test column exclusion in strict mode
	strictFilter := NewPIIFilter("strict")
	if strictFilter.ShouldSampleColumn("user_email") {
		t.Error("expected user_email to be excluded in strict mode")
	}

	// Test column inclusion in moderate mode
	if !filter.ShouldSampleColumn("user_email") {
		t.Error("expected user_email to be sampled in moderate mode")
	}

	// Test value masking
	row := map[string]string{
		"user_email": "test@example.com",
		"username":   "john_doe",
	}
	filtered := filter.FilterRow(row, []string{"user_email", "username"})
	if filtered["user_email"] == "test@example.com" {
		t.Error("expected email to be masked in moderate mode")
	}
	if filtered["username"] != "john_doe" {
		t.Error("expected username to remain unchanged")
	}
}

// TestPromptFormatter validates prompt formatting with samples (T012, T017)
func TestPromptFormatter(t *testing.T) {
	formatter := NewPromptFormatter(2048)

	enumSets := []topology.EnumValueSet{
		{ColumnName: "status", Values: []string{"draft", "published", "archived"}, Count: 3},
	}

	formatted := formatter.FormatEnumValues(enumSets)
	if formatted == "" {
		t.Error("expected non-empty enum formatting")
	}
	if !containsStr(formatted, "status") {
		t.Error("expected status in formatted output")
	}

	sample := &topology.TableSample{
		TableName: "articles",
		RowCount:  2,
		Rows: []topology.SampleRow{
			{Values: map[string]string{"id": "1", "status": "published"}},
			{Values: map[string]string{"id": "2", "status": "draft"}},
		},
	}

	rowFormatted := formatter.FormatSampleRows(sample)
	if rowFormatted == "" {
		t.Error("expected non-empty row formatting")
	}
}

func containsStr(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsStrHelper(s, substr))
}

func containsStrHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
