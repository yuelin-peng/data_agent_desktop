package export

import (
	"fmt"
)

// ImageExporter handles chart image export
type ImageExporter struct{}

// NewImageExporter creates a new image exporter
func NewImageExporter() *ImageExporter {
	return &ImageExporter{}
}

// ExportAsPNG exports a chart as PNG.
// Requires a canvas rendering library (e.g., chromedp, go-cairo) to be integrated.
func (e *ImageExporter) ExportAsPNG(chartData interface{}, width, height int) (string, error) {
	return "", fmt.Errorf("PNG export not available: install a canvas rendering library")
}

// ExportAsSVG exports a chart as SVG.
// Requires an SVG generation library to be integrated.
func (e *ImageExporter) ExportAsSVG(chartData interface{}) (string, error) {
	return "", fmt.Errorf("SVG export not available: install an SVG generation library")
}
