package text2sql

import (
	"context"
	"database/sql"
	"fmt"
	"runtime"
	"testing"

	_ "modernc.org/sqlite"
)

// T030: Validate memory usage stays under 10 MB for 50 tables via profiling
func BenchmarkMemoryUsage_50Tables(b *testing.B) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		b.Fatalf("failed to open sqlite: %v", err)
	}
	defer db.Close()

	// Create 50 tables with sample data
	for i := 0; i < 50; i++ {
		tableName := fmt.Sprintf("table_%02d", i)
		schema := fmt.Sprintf(`
			CREATE TABLE %s (
				id INTEGER PRIMARY KEY,
				status TEXT NOT NULL,
				name TEXT,
				email TEXT,
				created_at TEXT
			);
			INSERT INTO %s (status, name, email) VALUES
				('active', 'User A', 'userA@example.com'),
				('inactive', 'User B', 'userB@example.com'),
				('pending', 'User C', 'userC@example.com'),
				('active', 'User D', 'userD@example.com'),
				('archived', 'User E', 'userE@example.com');
		`, tableName, tableName)
		if _, err := db.Exec(schema); err != nil {
			b.Fatalf("failed to create table %s: %v", tableName, err)
		}
	}

	cfg := DefaultConfig()
	cfg.Sampling.Enabled = true
	cfg.Sampling.MaxRowsPerTable = 100
	cfg.Sampling.MaxEnumValues = 50
	cfg.Sampling.PIIFilterLevel = "moderate"

	// Force GC before measurement
	runtime.GC()
	var m1 runtime.MemStats
	runtime.ReadMemStats(&m1)

	// Build topology with sampling
	de := NewDiscoveryEngine(cfg)
	ctx := context.Background()
	if err := de.BuildTopology(ctx, db, "sqlite"); err != nil {
		b.Fatalf("BuildTopology failed: %v", err)
	}

	// Force GC after build to measure retained memory
	runtime.GC()
	var m2 runtime.MemStats
	runtime.ReadMemStats(&m2)

	// Measure retained heap memory (live objects)
	heapMB := float64(m2.HeapAlloc) / (1024 * 1024)
	heapDeltaMB := float64(int64(m2.HeapAlloc)-int64(m1.HeapAlloc)) / (1024 * 1024)

	b.Logf("Heap before: %.2f MB", float64(m1.HeapAlloc)/(1024*1024))
	b.Logf("Heap after:  %.2f MB", heapMB)
	b.Logf("Heap delta:  %.2f MB", heapDeltaMB)

	// Count sampled tables
	sampledCount := 0
	var totalRows, totalEnums int
	for _, table := range de.graph.Tables {
		if table.SampleData != nil {
			sampledCount++
			totalRows += table.SampleData.RowCount
			totalEnums += len(table.SampleData.EnumColumns)
		}
	}
	b.Logf("Sampled tables: %d/50, rows: %d, enums: %d", sampledCount, totalRows, totalEnums)

	// Validate against 10 MB target for retained heap delta
	if heapDeltaMB > 10.0 {
		b.Fatalf("Retained memory %.2f MB exceeds 10 MB target for 50 tables", heapDeltaMB)
	}

	b.Logf("✓ Memory usage OK: %.2f MB retained (target: < 10 MB)", heapDeltaMB)
}

// TestMemoryUsageValidation is a lightweight test version of the benchmark
func TestMemoryUsageValidation(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("failed to open sqlite: %v", err)
	}
	defer db.Close()

	// Create 50 tables
	for i := 0; i < 50; i++ {
		tableName := fmt.Sprintf("table_%02d", i)
		schema := fmt.Sprintf(`
			CREATE TABLE %s (id INTEGER PRIMARY KEY, status TEXT);
			INSERT INTO %s (status) VALUES ('a'), ('b'), ('c');
		`, tableName, tableName)
		if _, err := db.Exec(schema); err != nil {
			t.Fatalf("failed to create table %s: %v", tableName, err)
		}
	}

	cfg := DefaultConfig()
	cfg.Sampling.Enabled = true

	// Force GC before measurement
	runtime.GC()
	var m1 runtime.MemStats
	runtime.ReadMemStats(&m1)

	de := NewDiscoveryEngine(cfg)
	ctx := context.Background()
	if err := de.BuildTopology(ctx, db, "sqlite"); err != nil {
		t.Fatalf("BuildTopology failed: %v", err)
	}

	// Force GC to measure retained memory
	runtime.GC()
	var m2 runtime.MemStats
	runtime.ReadMemStats(&m2)

	heapDeltaMB := float64(int64(m2.HeapAlloc)-int64(m1.HeapAlloc)) / (1024 * 1024)
	t.Logf("Retained heap delta: %.2f MB for 50 tables", heapDeltaMB)

	if heapDeltaMB > 10.0 {
		t.Fatalf("Memory usage %.2f MB exceeds 10 MB target", heapDeltaMB)
	}

	t.Logf("✓ Memory validation passed: %.2f MB < 10 MB", heapDeltaMB)
}
