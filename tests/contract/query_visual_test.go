package contract

import (
	"testing"

	"github.com/dataagent/desktop/internal/app"
	"github.com/dataagent/desktop/internal/model"
)

func TestQueryVisualBindingsContract(t *testing.T) {
	a := app.NewApp()

	// Test QueryExecute
	req := model.QueryRequestDTO{
		ConnectionID:      "conn-1",
		NaturalLanguage:   "Show total sales by region",
		VisualizationType: "bar",
	}
	result, err := a.QueryExecute(req)
	if err != nil {
		t.Fatalf("QueryExecute failed: %v", err)
	}
	if result.SessionID == "" {
		t.Error("SessionID should not be empty")
	}
	if result.SQL == "" {
		t.Error("SQL should not be empty")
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

	// Test QueryReExecute
	reResult, err := a.QueryReExecute("session-1")
	if err != nil {
		t.Fatalf("QueryReExecute failed: %v", err)
	}
	if reResult.SessionID == "" {
		t.Error("Re-executed session should have SessionID")
	}

	// Test QueryHistoryList
	history, err := a.QueryHistoryList("conn-1", 10)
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
	result, err := a.QueryExecute(emptyReq)
	if err != nil {
		t.Fatalf("QueryExecute with empty request failed: %v", err)
	}
	if result.SessionID == "" {
		t.Error("Should still return a result with SessionID")
	}

	// Test with empty natural language
	emptyNLReq := model.QueryRequestDTO{
		ConnectionID: "conn-1",
	}
	result, err = a.QueryExecute(emptyNLReq)
	if err != nil {
		t.Fatalf("QueryExecute with empty NL failed: %v", err)
	}
	if result.SQL == "" {
		t.Error("Should still return SQL even for empty NL")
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
