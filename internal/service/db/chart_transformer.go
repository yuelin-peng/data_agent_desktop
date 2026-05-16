package db

import (
	"fmt"
	"strconv"
)

// ChartTransformer converts query results to chart-compatible formats
type ChartTransformer struct{}

// NewChartTransformer creates a new chart transformer
func NewChartTransformer() *ChartTransformer {
	return &ChartTransformer{}
}

// TransformToLineChart converts results to line chart series
func (t *ChartTransformer) TransformToLineChart(columns []string, rows [][]interface{}, xAxisCol, seriesCol string) (map[string]interface{}, error) {
	var xAxis []string
	var series []float64
	
	xIdx := -1
	yIdx := -1
	for i, col := range columns {
		if col == xAxisCol {
			xIdx = i
		}
		if col == seriesCol {
			yIdx = i
		}
	}
	
	if xIdx == -1 || yIdx == -1 {
		return nil, fmt.Errorf("columns not found")
	}
	
	for _, row := range rows {
		xAxis = append(xAxis, fmt.Sprintf("%v", row[xIdx]))
		val, _ := strconv.ParseFloat(fmt.Sprintf("%v", row[yIdx]), 64)
		series = append(series, val)
	}
	
	return map[string]interface{}{
		"xAxis": xAxis,
		"series": []map[string]interface{}{
			{"name": seriesCol, "data": series},
		},
	}, nil
}

// TransformToBarChart converts results to bar chart format
func (t *ChartTransformer) TransformToBarChart(columns []string, rows [][]interface{}, labelCol, valueCol string) (map[string]interface{}, error) {
	return t.TransformToLineChart(columns, rows, labelCol, valueCol)
}

// TransformToPieChart converts results to pie chart format
func (t *ChartTransformer) TransformToPieChart(columns []string, rows [][]interface{}, nameCol, valueCol string) ([]map[string]interface{}, error) {
	var data []map[string]interface{}
	
	nameIdx := -1
	valueIdx := -1
	for i, col := range columns {
		if col == nameCol {
			nameIdx = i
		}
		if col == valueCol {
			valueIdx = i
		}
	}
	
	if nameIdx == -1 || valueIdx == -1 {
		return nil, fmt.Errorf("columns not found")
	}
	
	for _, row := range rows {
		val, _ := strconv.ParseFloat(fmt.Sprintf("%v", row[valueIdx]), 64)
		data = append(data, map[string]interface{}{
			"name": fmt.Sprintf("%v", row[nameIdx]),
			"value": val,
		})
	}
	
	return data, nil
}

// TransformToKPI extracts a single value for KPI display
func (t *ChartTransformer) TransformToKPI(columns []string, rows [][]interface{}, valueCol string) (float64, string, error) {
	valIdx := -1
	for i, col := range columns {
		if col == valueCol {
			valIdx = i
			break
		}
	}
	
	if valIdx == -1 && len(columns) > 0 {
		valIdx = len(columns) - 1
	}
	
	if valIdx == -1 || len(rows) == 0 {
		return 0, "", fmt.Errorf("no data available")
	}
	
	val, _ := strconv.ParseFloat(fmt.Sprintf("%v", rows[0][valIdx]), 64)
	return val, columns[valIdx], nil
}
