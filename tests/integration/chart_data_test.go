package integration

import (
	"testing"

	"github.com/dataagent/desktop/internal/service/db"
)

func TestChartDataTransformation(t *testing.T) {
	transformer := db.NewChartTransformer()

	columns := []string{"month", "sales", "profit"}
	rows := [][]interface{}{
		{"Jan", 1000.0, 200.0},
		{"Feb", 1500.0, 300.0},
		{"Mar", 1200.0, 250.0},
	}

	// Test line chart
	lineData, err := transformer.TransformToLineChart(columns, rows, "month", "sales")
	if err != nil {
		t.Fatalf("TransformToLineChart failed: %v", err)
	}

	xAxis, ok := lineData["xAxis"].([]string)
	if !ok || len(xAxis) != 3 {
		t.Errorf("expected xAxis with 3 items, got %v", lineData["xAxis"])
	}

	// Test bar chart (shares implementation with line)
	barData, err := transformer.TransformToBarChart(columns, rows, "month", "profit")
	if err != nil {
		t.Fatalf("TransformToBarChart failed: %v", err)
	}

	if barData == nil {
		t.Error("expected bar data")
	}

	// Test pie chart
	pieData, err := transformer.TransformToPieChart(columns, rows, "month", "sales")
	if err != nil {
		t.Fatalf("TransformToPieChart failed: %v", err)
	}

	if len(pieData) != 3 {
		t.Errorf("expected 3 pie segments, got %d", len(pieData))
	}

	// Test KPI
	kpiValue, kpiLabel, err := transformer.TransformToKPI(columns, rows, "sales")
	if err != nil {
		t.Fatalf("TransformToKPI failed: %v", err)
	}

	if kpiValue != 1000.0 {
		t.Errorf("expected KPI value 1000.0, got %f", kpiValue)
	}
	if kpiLabel != "sales" {
		t.Errorf("expected KPI label 'sales', got %q", kpiLabel)
	}
}

func TestChartDataTransformation_EdgeCases(t *testing.T) {
	transformer := db.NewChartTransformer()

	// Empty data
	_, _, err := transformer.TransformToKPI([]string{"val"}, [][]interface{}{}, "val")
	if err == nil {
		t.Error("expected error for empty data")
	}

	// Missing columns
	_, err = transformer.TransformToLineChart(
		[]string{"a", "b"},
		[][]interface{}{{1, 2}},
		"nonexistent",
		"also-nonexistent",
	)
	if err == nil {
		t.Error("expected error for missing columns")
	}

	// Non-numeric values
	columns := []string{"name", "value"}
	rows := [][]interface{}{
		{"A", "not-a-number"},
	}

	pieData, err := transformer.TransformToPieChart(columns, rows, "name", "value")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	val, ok := pieData[0]["value"].(float64)
	if !ok || val != 0 {
		t.Errorf("expected 0 for non-numeric, got %v", pieData[0]["value"])
	}

	// Test KPI with empty data
	_, _, err = transformer.TransformToKPI([]string{"val"}, [][]interface{}{}, "val")
	if err == nil {
		t.Error("expected error for empty KPI data")
	}
}
