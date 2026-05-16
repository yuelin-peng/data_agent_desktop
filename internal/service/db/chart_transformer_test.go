package db

import (
	"testing"
)

func TestChartTransformer_LineChart(t *testing.T) {
	transformer := NewChartTransformer()
	
	columns := []string{"month", "sales", "region"}
	rows := [][]interface{}{
		{"Jan", 100.5, "North"},
		{"Feb", 200.0, "North"},
		{"Mar", 150.75, "South"},
	}
	
	result, err := transformer.TransformToLineChart(columns, rows, "month", "sales")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	xAxis, ok := result["xAxis"].([]string)
	if !ok || len(xAxis) != 3 {
		t.Errorf("expected xAxis with 3 items, got %v", result["xAxis"])
	}
	
	series, ok := result["series"].([]map[string]interface{})
	if !ok || len(series) != 1 {
		t.Fatalf("expected series with 1 item, got %v", result["series"])
	}
	
	data, ok := series[0]["data"].([]float64)
	if !ok || len(data) != 3 {
		t.Errorf("expected data with 3 items, got %v", series[0]["data"])
	}
	
	if data[0] != 100.5 {
		t.Errorf("expected first value 100.5, got %f", data[0])
	}
}

func TestChartTransformer_LineChart_MissingColumns(t *testing.T) {
	transformer := NewChartTransformer()
	
	columns := []string{"month", "sales"}
	rows := [][]interface{}{{"Jan", 100}}
	
	_, err := transformer.TransformToLineChart(columns, rows, "nonexistent", "sales")
	if err == nil {
		t.Error("expected error for missing xAxis column")
	}
	
	_, err = transformer.TransformToLineChart(columns, rows, "month", "nonexistent")
	if err == nil {
		t.Error("expected error for missing series column")
	}
}

func TestChartTransformer_LineChart_EmptyData(t *testing.T) {
	transformer := NewChartTransformer()
	
	columns := []string{"month", "sales"}
	rows := [][]interface{}{}
	
	result, err := transformer.TransformToLineChart(columns, rows, "month", "sales")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	xAxis, ok := result["xAxis"].([]string)
	if !ok || len(xAxis) != 0 {
		t.Errorf("expected empty xAxis, got %v", result["xAxis"])
	}
}

func TestChartTransformer_BarChart(t *testing.T) {
	transformer := NewChartTransformer()
	
	columns := []string{"category", "count"}
	rows := [][]interface{}{
		{"A", 50},
		{"B", 75},
		{"C", 25},
	}
	
	result, err := transformer.TransformToBarChart(columns, rows, "category", "count")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	xAxis, ok := result["xAxis"].([]string)
	if !ok || len(xAxis) != 3 {
		t.Errorf("expected xAxis with 3 items, got %v", result["xAxis"])
	}
}

func TestChartTransformer_PieChart(t *testing.T) {
	transformer := NewChartTransformer()
	
	columns := []string{"category", "percentage"}
	rows := [][]interface{}{
		{"A", 30.5},
		{"B", 45.0},
		{"C", 24.5},
	}
	
	result, err := transformer.TransformToPieChart(columns, rows, "category", "percentage")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	if len(result) != 3 {
		t.Errorf("expected 3 pie segments, got %d", len(result))
	}
	
	if result[0]["name"] != "A" {
		t.Errorf("expected first segment name 'A', got %v", result[0]["name"])
	}
	
	val, ok := result[0]["value"].(float64)
	if !ok || val != 30.5 {
		t.Errorf("expected first segment value 30.5, got %v", result[0]["value"])
	}
}

func TestChartTransformer_PieChart_MissingColumns(t *testing.T) {
	transformer := NewChartTransformer()
	
	columns := []string{"category", "percentage"}
	rows := [][]interface{}{{"A", 30}}
	
	_, err := transformer.TransformToPieChart(columns, rows, "nonexistent", "percentage")
	if err == nil {
		t.Error("expected error for missing name column")
	}
	
	_, err = transformer.TransformToPieChart(columns, rows, "category", "nonexistent")
	if err == nil {
		t.Error("expected error for missing value column")
	}
}

func TestChartTransformer_PieChart_NonNumericValues(t *testing.T) {
	transformer := NewChartTransformer()
	
	columns := []string{"name", "value"}
	rows := [][]interface{}{
		{"A", "not-a-number"},
	}
	
	result, err := transformer.TransformToPieChart(columns, rows, "name", "value")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	// Should parse as 0 for non-numeric
	val, ok := result[0]["value"].(float64)
	if !ok || val != 0 {
		t.Errorf("expected 0 for non-numeric value, got %v", result[0]["value"])
	}
}

func TestChartTransformer_KPI(t *testing.T) {
	transformer := NewChartTransformer()
	
	columns := []string{"total_sales", "count"}
	rows := [][]interface{}{
		{9999.99, 500},
	}
	
	val, label, err := transformer.TransformToKPI(columns, rows, "total_sales")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	if val != 9999.99 {
		t.Errorf("expected value 9999.99, got %f", val)
	}
	if label != "total_sales" {
		t.Errorf("expected label 'total_sales', got %q", label)
	}
}

func TestChartTransformer_KPI_FallbackColumn(t *testing.T) {
	transformer := NewChartTransformer()
	
	columns := []string{"a", "b", "c"}
	rows := [][]interface{}{
		{1, 2, 42.0},
	}
	
	// When column not found, should fall back to last column
	val, label, err := transformer.TransformToKPI(columns, rows, "nonexistent")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	if val != 42.0 {
		t.Errorf("expected fallback value 42.0, got %f", val)
	}
	if label != "c" {
		t.Errorf("expected fallback label 'c', got %q", label)
	}
}

func TestChartTransformer_KPI_NoData(t *testing.T) {
	transformer := NewChartTransformer()
	
	// No rows
	_, _, err := transformer.TransformToKPI([]string{"val"}, [][]interface{}{}, "val")
	if err == nil {
		t.Error("expected error for empty data")
	}
	
	// No columns
	_, _, err = transformer.TransformToKPI([]string{}, [][]interface{}{{1}}, "val")
	if err == nil {
		t.Error("expected error for no columns")
	}
}

func TestChartTransformer_KPI_NonNumericFallback(t *testing.T) {
	transformer := NewChartTransformer()
	
	columns := []string{"a", "b"}
	rows := [][]interface{}{
		{"text", "more-text"},
	}
	
	// Should fallback to last column and parse as 0
	val, label, err := transformer.TransformToKPI(columns, rows, "nonexistent")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	if val != 0 {
		t.Errorf("expected 0 for non-numeric, got %f", val)
	}
	if label != "b" {
		t.Errorf("expected label 'b', got %q", label)
	}
}

func TestChartTransformer_NilColumns(t *testing.T) {
	transformer := NewChartTransformer()
	
	_, err := transformer.TransformToLineChart(nil, nil, "x", "y")
	if err == nil {
		t.Error("expected error for nil columns")
	}
}

func TestChartTransformer_LargeDataset(t *testing.T) {
	transformer := NewChartTransformer()
	
	columns := []string{"id", "value"}
	var rows [][]interface{}
	for i := 0; i < 1000; i++ {
		rows = append(rows, []interface{}{i, float64(i) * 1.5})
	}
	
	result, err := transformer.TransformToLineChart(columns, rows, "id", "value")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	
	series := result["series"].([]map[string]interface{})
	data := series[0]["data"].([]float64)
	if len(data) != 1000 {
		t.Errorf("expected 1000 data points, got %d", len(data))
	}
}
