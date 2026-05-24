package export

import (
	"fmt"
)

// PDFExporter handles dashboard PDF export
type PDFExporter struct{}

// NewPDFExporter creates a new PDF exporter
func NewPDFExporter() *PDFExporter {
	return &PDFExporter{}
}

// ExportDashboard exports a dashboard as PDF.
// Requires a PDF generation library (e.g., gofpdf, unidoc) to be integrated.
func (e *PDFExporter) ExportDashboard(dashboardData interface{}) (string, error) {
	return "", fmt.Errorf("PDF export not available: install a PDF generation library")
}
