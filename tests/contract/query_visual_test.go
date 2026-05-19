package contract

import (
	"testing"

	"github.com/dataagent/desktop/internal/app"
	"github.com/dataagent/desktop/internal/model"
)

func TestQueryVisualBindingsContract(t *testing.T) {
	a := app.NewApp()

	// Create a real SQLite connection for testing
	profile := model.ConnectionProfileDTO{
		Name:         "Test SQLite",
		DbType:       "sqlite",
		DatabaseName: t.TempDir() + "/test.db",
	}
	created, err := a.ConnectionCreate(profile)
	if err != nil {
		t.Fatalf("ConnectionCreate failed: %v", err)
	}
	defer func() {
		_ = a.ConnectionDelete(created.ID)
	}()

	// Test QueryExecute
	req := model.QueryRequestDTO{
		ConnectionID:      created.ID,
		NaturalLanguage:   "Show total sales by region",
		VisualizationType: "bar",
	}
	result, err := a.QueryExecute(req)
	if err != nil {
		// Expected if the generated SQL targets tables that don't exist
		t.Logf("QueryExecute failed (expected without seed data): %v", err)
	} else {
		if result.SessionID == "" {
			t.Error("SessionID should not be empty")
		}
		if result.Status == "" {
			t.Error("Status should not be empty")
		}
		if result.VisualizationType != "bar" {
			t.Errorf("Expected visualization type 'bar', got %q", result.VisualizationType)
		}
		if result.ExecutionTimeMs < 0 {
			t.Error("ExecutionTimeMs should not be negative")
		}
	}

	// Test QueryReExecute with non-existent session
	_, err = a.QueryReExecute("session-1")
	if err == nil {
		t.Error("Expected error for non-existent session")
	}

	// Test QueryHistoryList
	history, err := a.QueryHistoryList(created.ID, 10)
	if err != nil {
		t.Fatalf("QueryHistoryList failed: %v", err)
	}
	if history == nil {
		t.Fatal("History should not be nil")
	}
}

func TestQueryVisualBindings_EdgeCases(t *testing.T) {
	a := app.NewApp()

	// Test with empty request
	emptyReq := model.QueryRequestDTO{}
	_, err := a.QueryExecute(emptyReq)
	if err == nil {
		t.Error("QueryExecute with empty request should return error")
	}

	// Test with empty natural language
	emptyNLReq := model.QueryRequestDTO{
		ConnectionID: "conn-1",
	}
	_, err = a.QueryExecute(emptyNLReq)
	if err == nil {
		t.Error("QueryExecute with empty NL should return error")
	}

	// Test with negative limit
	history, err := a.QueryHistoryList("conn-1", -1)
	if err != nil {
		t.Fatalf("QueryHistoryList with negative limit failed: %v", err)
	}
	if history == nil {
		t.Fatal("History should not be nil even with negative limit")
	}
}
