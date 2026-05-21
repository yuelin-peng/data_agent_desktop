package core

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/dataagent/desktop/go-text2sql/config"
	"github.com/dataagent/desktop/go-text2sql/internal/topology"
	_ "modernc.org/sqlite"
)

// BenchmarkPipelineEndToEnd measures the full pipeline execution time
// Target: < 10 seconds for simple queries
func BenchmarkPipelineEndToEnd(b *testing.B) {
	cfg := config.DefaultConfig()
	sm := NewStreamManager()
	p := NewPipeline(cfg, sm)
	p.llm = &mockLLM{fixedSQL: "SELECT id, name FROM users LIMIT 10"}

	// Create in-memory database
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		b.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec("CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT)")
	if err != nil {
		b.Fatal(err)
	}
	_, err = db.Exec("INSERT INTO users (id, name) VALUES (1, 'Alice'), (2, 'Bob')")
	if err != nil {
		b.Fatal(err)
	}

	// Pre-populate topology
	p.discovery.graph.Tables["users"] = &topology.TableNode{
		Name: "users",
		Columns: []topology.ColumnNode{
			{Name: "id", DataType: "INTEGER"},
			{Name: "name", DataType: "TEXT"},
		},
	}

	ctx := context.Background()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		start := time.Now()
		p.Execute(ctx, fmt.Sprintf("bench-%d", i), db, "sqlite", "show all users")
		duration := time.Since(start)

		// Check target: 10 seconds
		if duration > 10*time.Second {
			b.Errorf("Pipeline took %v, exceeding 10s target", duration)
		}
	}
}

// BenchmarkStreamEventLatency measures time between consecutive stage events
// Target: < 500ms between any two consecutive events
func BenchmarkStreamEventLatency(b *testing.B) {
	cfg := config.DefaultConfig()
	sm := NewStreamManager()
	p := NewPipeline(cfg, sm)
	p.llm = &mockLLM{fixedSQL: "SELECT id, name FROM users LIMIT 10"}

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		b.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec("CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT)")
	if err != nil {
		b.Fatal(err)
	}

	p.discovery.graph.Tables["users"] = &topology.TableNode{
		Name: "users",
		Columns: []topology.ColumnNode{
			{Name: "id", DataType: "INTEGER"},
			{Name: "name", DataType: "TEXT"},
		},
	}

	ctx := context.Background()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		sessionID := fmt.Sprintf("latency-%d", i)
		sm.CreateSession(sessionID)

		// Collect events with timestamps
		var timestamps []time.Time
		done := make(chan struct{})
		go func() {
			stream, _ := sm.GetSession(sessionID)
			for event := range stream.EventCh {
				timestamps = append(timestamps, time.Now())
				if event.Event == "complete" || event.Event == "error" {
					close(done)
					return
				}
			}
		}()

		p.Execute(ctx, sessionID, db, "sqlite", "show all users")
		<-done

		// Check latency between consecutive events
		for j := 1; j < len(timestamps); j++ {
			latency := timestamps[j].Sub(timestamps[j-1])
			if latency > 500*time.Millisecond {
				b.Errorf("Event latency %v exceeded 500ms target", latency)
			}
		}
	}
}

// BenchmarkDiscoveryLargeSchema measures table discovery performance
// Target: < 1 second for 100-table schema
func BenchmarkDiscoveryLargeSchema(b *testing.B) {
	cfg := config.DefaultConfig()
	de := NewDiscoveryEngine(cfg)

	// Build synthetic 100-table schema
	for i := 0; i < 100; i++ {
		de.graph.Tables[fmt.Sprintf("table_%d", i)] = &topology.TableNode{
			Name: fmt.Sprintf("table_%d", i),
			Columns: []topology.ColumnNode{
				{Name: "id", DataType: "INT"},
				{Name: "name", DataType: "VARCHAR"},
			},
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		start := time.Now()
		_, err := de.Discover("show table_50 records")
		if err != nil {
			b.Fatal(err)
		}
		duration := time.Since(start)
		if duration > time.Second {
			b.Errorf("Discovery took %v, exceeding 1s target", duration)
		}
	}
}
