package export

import (
	"testing"
)

func TestNewImageExporter(t *testing.T) {
	e := NewImageExporter()
	if e == nil {
		t.Fatal("NewImageExporter() returned nil")
	}
}

func TestImageExporter_ExportAsPNG(t *testing.T) {
	e := NewImageExporter()

	// Normal case: valid chart data and dimensions
	_, err := e.ExportAsPNG(map[string]interface{}{"type": "bar"}, 800, 600)
	if err == nil {
		t.Error("ExportAsPNG should return error for unimplemented feature")
	}
	expectedMsg := "PNG export requires canvas rendering (not implemented)"
	if err.Error() != expectedMsg {
		t.Errorf("Expected error message %q, got %q", expectedMsg, err.Error())
	}

	// Edge case: zero dimensions
	_, err = e.ExportAsPNG(map[string]interface{}{}, 0, 0)
	if err == nil {
		t.Error("ExportAsPNG with zero dimensions should return error")
	}

	// Edge case: nil chart data
	_, err = e.ExportAsPNG(nil, 800, 600)
	if err == nil {
		t.Error("ExportAsPNG with nil chart data should return error")
	}

	// Edge case: negative dimensions
	_, err = e.ExportAsPNG(map[string]interface{}{"type": "line"}, -1, -1)
	if err == nil {
		t.Error("ExportAsPNG with negative dimensions should return error")
	}

	// Edge case: very large dimensions
	_, err = e.ExportAsPNG(map[string]interface{}{"type": "pie"}, 100000, 100000)
	if err == nil {
		t.Error("ExportAsPNG with large dimensions should return error")
	}
}

func TestImageExporter_ExportAsSVG(t *testing.T) {
	e := NewImageExporter()

	// Normal case: valid chart data
	_, err := e.ExportAsSVG(map[string]interface{}{"type": "bar"})
	if err == nil {
		t.Error("ExportAsSVG should return error for unimplemented feature")
	}
	expectedMsg := "SVG export requires SVG generation (not implemented)"
	if err.Error() != expectedMsg {
		t.Errorf("Expected error message %q, got %q", expectedMsg, err.Error())
	}

	// Edge case: nil chart data
	_, err = e.ExportAsSVG(nil)
	if err == nil {
		t.Error("ExportAsSVG with nil chart data should return error")
	}

	// Edge case: empty chart data
	_, err = e.ExportAsSVG(map[string]interface{}{})
	if err == nil {
		t.Error("ExportAsSVG with empty chart data should return error")
	}

	// Edge case: complex nested chart data
	_, err = e.ExportAsSVG(map[string]interface{}{
		"type":    "line",
		"data":    []int{1, 2, 3},
		"options": map[string]string{"title": "Test"},
	})
	if err == nil {
		t.Error("ExportAsSVG with complex chart data should return error")
	}
}

func TestNewPDFExporter(t *testing.T) {
	e := NewPDFExporter()
	if e == nil {
		t.Fatal("NewPDFExporter() returned nil")
	}
}

func TestPDFExporter_ExportDashboard(t *testing.T) {
	e := NewPDFExporter()

	// Normal case: valid dashboard data
	_, err := e.ExportDashboard(map[string]interface{}{"name": "Sales Dashboard"})
	if err == nil {
		t.Error("ExportDashboard should return error for unimplemented feature")
	}
	expectedMsg := "PDF export requires PDF generation library (not implemented)"
	if err.Error() != expectedMsg {
		t.Errorf("Expected error message %q, got %q", expectedMsg, err.Error())
	}

	// Edge case: nil dashboard data
	_, err = e.ExportDashboard(nil)
	if err == nil {
		t.Error("ExportDashboard with nil data should return error")
	}

	// Edge case: empty dashboard data
	_, err = e.ExportDashboard(map[string]interface{}{})
	if err == nil {
		t.Error("ExportDashboard with empty data should return error")
	}

	// Edge case: large dashboard data
	largeData := make(map[string]interface{})
	for i := 0; i < 1000; i++ {
		largeData[string(rune(i))] = i
	}
	_, err = e.ExportDashboard(largeData)
	if err == nil {
		t.Error("ExportDashboard with large data should return error")
	}
}

// Benchmark tests
func BenchmarkImageExporter_ExportAsPNG(b *testing.B) {
	e := NewImageExporter()
	chartData := map[string]interface{}{"type": "bar", "data": []int{1, 2, 3}}
	for i := 0; i < b.N; i++ {
		e.ExportAsPNG(chartData, 800, 600)
	}
}

func BenchmarkPDFExporter_ExportDashboard(b *testing.B) {
	e := NewPDFExporter()
	dashboardData := map[string]interface{}{"name": "Sales Dashboard"}
	for i := 0; i < b.N; i++ {
		e.ExportDashboard(dashboardData)
	}
}
