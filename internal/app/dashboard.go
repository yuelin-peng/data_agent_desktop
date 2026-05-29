package app

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/dataagent/desktop/internal/model"
	"github.com/dataagent/desktop/internal/repository"
	"github.com/google/uuid"
)

// DashboardBindings provides Wails bindings for dashboard management
type DashboardBindings struct {
	dashboardRepo *repository.DashboardSQLiteRepository
	queryExecutor QueryExecutor
}

// QueryExecutor executes SQL queries against connections
type QueryExecutor interface {
	ExecuteSQL(connectionID, sql string) (*model.QueryResult, error)
}

// NewDashboardBindings creates a new dashboard bindings instance
func NewDashboardBindings(dashboardRepo *repository.DashboardSQLiteRepository, queryExecutor QueryExecutor) *DashboardBindings {
	return &DashboardBindings{
		dashboardRepo: dashboardRepo,
		queryExecutor: queryExecutor,
	}
}

// CreateDashboard creates a new dashboard
func (d *DashboardBindings) CreateDashboard(name, description, connectionID string) (*model.Dashboard, error) {
	dashboard := &model.Dashboard{
		ID:                         uuid.New().String(),
		Name:                       name,
		Description:                description,
		ConnectionID:               connectionID,
		LayoutJSON:                 "[]",
		AutoRefreshEnabled:         false,
		AutoRefreshIntervalSeconds: 30,
	}

	if err := d.dashboardRepo.Create(dashboard); err != nil {
		return nil, model.NewError(model.ErrCodeDashboardCreateFailed,
			"Failed to create dashboard. Please try again.",
			err.Error())
	}

	return dashboard, nil
}

// ListDashboards returns all non-deleted dashboards for a connection
func (d *DashboardBindings) ListDashboards(connectionID string) ([]model.Dashboard, error) {
	return d.dashboardRepo.ListByConnection(connectionID)
}

// GetDashboard retrieves a dashboard by ID with its charts
func (d *DashboardBindings) GetDashboard(id string) (*model.DashboardDTO, error) {
	dashboard, err := d.dashboardRepo.Get(id)
	if err != nil {
		return nil, model.NewError(model.ErrCodeDashboardNotFound,
			"Dashboard not found. It may have been deleted.",
			"Dashboard ID: "+id)
	}

	return d.dashboardRepo.ToDTO(dashboard)
}

// UpdateDashboard updates a dashboard's metadata
func (d *DashboardBindings) UpdateDashboard(id, name, description string) error {
	dashboard, err := d.dashboardRepo.Get(id)
	if err != nil {
		return model.NewError(model.ErrCodeDashboardNotFound,
			"Dashboard not found.",
			err.Error())
	}

	dashboard.Name = name
	dashboard.Description = description

	if err := d.dashboardRepo.Update(dashboard); err != nil {
		return model.NewError(model.ErrCodeDashboardUpdateFailed,
			"Failed to update dashboard.",
			err.Error())
	}

	return nil
}

// DeleteDashboard soft-deletes a dashboard
func (d *DashboardBindings) DeleteDashboard(id string) error {
	if err := d.dashboardRepo.SoftDelete(id); err != nil {
		return model.NewError(model.ErrCodeDashboardNotFound,
			"Failed to delete dashboard.",
			err.Error())
	}
	return nil
}

// PinSQLToDashboard pins a SQL query as a chart on a dashboard
func (d *DashboardBindings) PinSQLToDashboard(dashboardID, messageID, title, chartType, sqlQuery string, config map[string]interface{}) (*model.PinnedChart, error) {
	configJSON, _ := json.Marshal(config)
	positionJSON, _ := json.Marshal(map[string]interface{}{"x": 0, "y": 0, "w": 6, "h": 4})

	chart := &model.PinnedChart{
		ID:           uuid.New().String(),
		DashboardID:  dashboardID,
		MessageID:    messageID,
		Title:        title,
		ChartType:    chartType,
		SQLQuery:     sqlQuery,
		ConfigJSON:   string(configJSON),
		PositionJSON: string(positionJSON),
	}

	if err := d.dashboardRepo.PinChart(chart); err != nil {
		return nil, model.NewError(model.ErrCodeChartPinFailed,
			"Failed to pin chart to dashboard.",
			err.Error())
	}

	return chart, nil
}

// UnpinChart removes a chart from a dashboard
func (d *DashboardBindings) UnpinChart(chartID string) error {
	if err := d.dashboardRepo.UnpinChart(chartID); err != nil {
		return model.NewError(model.ErrCodeChartUnpinFailed,
			"Failed to unpin chart.",
			err.Error())
	}
	return nil
}

// UpdateDashboardLayout updates the react-grid-layout configuration
func (d *DashboardBindings) UpdateDashboardLayout(dashboardID string, layout []model.LayoutItem) error {
	layoutJSON, err := json.Marshal(layout)
	if err != nil {
		return model.NewError(model.ErrCodeInvalidLayout,
			"Invalid layout configuration.",
			err.Error())
	}

	if err := d.dashboardRepo.UpdateLayout(dashboardID, string(layoutJSON)); err != nil {
		return model.NewError(model.ErrCodeDashboardUpdateFailed,
			"Failed to update dashboard layout.",
			err.Error())
	}

	return nil
}

// GetDashboardCharts returns all charts for a dashboard
func (d *DashboardBindings) GetDashboardCharts(dashboardID string) ([]model.PinnedChart, error) {
	return d.dashboardRepo.GetCharts(dashboardID)
}

// ExecuteChartQuery executes a chart's SQL query and returns results
func (d *DashboardBindings) ExecuteChartQuery(chartID string) (*model.QueryResult, error) {
	chart, err := d.dashboardRepo.GetChartByID(chartID)
	if err != nil {
		return nil, model.NewError(model.ErrCodeChartNotFound,
			"Chart not found.",
			"Chart ID: "+chartID)
	}

	// Get dashboard for connection ID
	dashboard, err := d.dashboardRepo.Get(chart.DashboardID)
	if err != nil {
		return nil, err
	}

	if d.queryExecutor == nil {
		return nil, model.NewError(model.ErrCodeQueryExecutionFailed,
			"Query executor not available.",
			"")
	}

	return d.queryExecutor.ExecuteSQL(dashboard.ConnectionID, chart.SQLQuery)
}

// ChartQueryResult pairs a chart ID with its executed query result
type ChartQueryResult struct {
	ChartID string          `json:"chartId"`
	Columns []string        `json:"columns"`
	Rows    [][]interface{} `json:"rows"`
	Error   string          `json:"error,omitempty"`
}

// ExecuteDashboardCharts executes all chart queries for a dashboard in a single batch call
func (d *DashboardBindings) ExecuteDashboardCharts(dashboardID string) ([]ChartQueryResult, error) {
	charts, err := d.dashboardRepo.GetCharts(dashboardID)
	if err != nil {
		return nil, model.NewError(model.ErrCodeDashboardNotFound,
			"Failed to load charts.",
			err.Error())
	}

	if len(charts) == 0 {
		return []ChartQueryResult{}, nil
	}

	dashboard, err := d.dashboardRepo.Get(dashboardID)
	if err != nil {
		return nil, err
	}

	if d.queryExecutor == nil {
		return nil, model.NewError(model.ErrCodeQueryExecutionFailed,
			"Query executor not available.",
			"")
	}

	results := make([]ChartQueryResult, len(charts))
	for i, chart := range charts {
		result, err := d.queryExecutor.ExecuteSQL(dashboard.ConnectionID, chart.SQLQuery)
		if err != nil {
			results[i] = ChartQueryResult{
				ChartID: chart.ID,
				Error:   err.Error(),
			}
		} else {
			results[i] = ChartQueryResult{
				ChartID: chart.ID,
				Columns: result.Columns,
				Rows:    result.Rows,
			}
		}
	}

	return results, nil
}

// SaveDashboardInputs saves global filter inputs for a dashboard
func (d *DashboardBindings) SaveDashboardInputs(dashboardID string, inputs []model.DashboardInput) error {
	if err := d.dashboardRepo.SaveInputs(dashboardID, inputs); err != nil {
		return model.NewError(model.ErrCodeInputSaveFailed,
			"Failed to save dashboard inputs.",
			err.Error())
	}
	return nil
}

// GetDashboardInputs returns all global filter inputs for a dashboard
func (d *DashboardBindings) GetDashboardInputs(dashboardID string) ([]model.DashboardInput, error) {
	return d.dashboardRepo.GetInputs(dashboardID)
}

// SetAutoRefresh enables/disables auto-refresh for a dashboard
func (d *DashboardBindings) SetAutoRefresh(dashboardID string, enabled bool, intervalSeconds int) error {
	dashboard, err := d.dashboardRepo.Get(dashboardID)
	if err != nil {
		return model.NewError(model.ErrCodeDashboardNotFound,
			"Dashboard not found.",
			err.Error())
	}

	dashboard.AutoRefreshEnabled = enabled
	dashboard.AutoRefreshIntervalSeconds = intervalSeconds

	if err := d.dashboardRepo.Update(dashboard); err != nil {
		return model.NewError(model.ErrCodeDashboardUpdateFailed,
			"Failed to update auto-refresh settings.",
			err.Error())
	}

	return nil
}

// ExtractInputFields uses LLM to extract potential input fields from a SQL query
func (d *DashboardBindings) ExtractInputFields(sqlQuery string) ([]model.ExtractedFieldDTO, error) {
	// For now, return a mock extraction based on simple heuristics
	// In production, this would call the LLM extractor
	var fields []model.ExtractedFieldDTO

	lowerQuery := strings.ToLower(sqlQuery)

	// Simple heuristic extraction
	if strings.Contains(lowerQuery, "where") || strings.Contains(lowerQuery, "group by") {
		// Look for common filterable columns
		if strings.Contains(lowerQuery, "region") || strings.Contains(lowerQuery, "category") || strings.Contains(lowerQuery, "status") {
			fields = append(fields, model.ExtractedFieldDTO{
				Field:      "region",
				Type:       "dropdown",
				Reason:     "Categorical field suitable for filtering",
				Confidence: "medium",
			})
		}
		if strings.Contains(lowerQuery, "date") || strings.Contains(lowerQuery, "created_at") || strings.Contains(lowerQuery, "timestamp") {
			fields = append(fields, model.ExtractedFieldDTO{
				Field:      "created_at",
				Type:       "date",
				Reason:     "Date field for time range filtering",
				Confidence: "high",
			})
		}
	}

	return fields, nil
}

// UpdateChartType changes the chart type of a pinned chart
func (d *DashboardBindings) UpdateChartType(chartID, chartType string) error {
	chart, err := d.dashboardRepo.GetChartByID(chartID)
	if err != nil {
		return model.NewError(model.ErrCodeChartNotFound,
			"Chart not found.",
			"Chart ID: "+chartID)
	}

	chart.ChartType = chartType
	chart.UpdatedAt = time.Now()

	// Update config JSON with new type
	var config map[string]interface{}
	json.Unmarshal([]byte(chart.ConfigJSON), &config)
	if config == nil {
		config = make(map[string]interface{})
	}
	config["chartType"] = chartType
	configJSON, _ := json.Marshal(config)
	chart.ConfigJSON = string(configJSON)

	// We need to update the chart in the database
	// Since there's no direct UpdateChart method, we'll use a raw SQL approach
	// or recreate the chart. For simplicity, we'll delete and re-create.
	if err := d.dashboardRepo.UnpinChart(chartID); err != nil {
		return err
	}
	return d.dashboardRepo.PinChart(chart)
}
