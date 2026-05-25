package repository

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/dataagent/desktop/internal/model"
	"github.com/google/uuid"
)

// DashboardSQLiteRepository handles dashboard persistence in SQLite
type DashboardSQLiteRepository struct {
	db *sql.DB
}

// NewDashboardSQLiteRepository creates a new dashboard repository
func NewDashboardSQLiteRepository(db *sql.DB) *DashboardSQLiteRepository {
	return &DashboardSQLiteRepository{db: db}
}

// Create creates a new dashboard
func (r *DashboardSQLiteRepository) Create(dashboard *model.Dashboard) error {
	if dashboard.ID == "" {
		dashboard.ID = uuid.New().String()
	}
	now := time.Now()
	dashboard.CreatedAt = now
	dashboard.UpdatedAt = now

	_, err := r.db.Exec(
		"INSERT INTO dashboards (id, name, description, connection_id, layout_json, auto_refresh_enabled, auto_refresh_interval_seconds, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
		dashboard.ID, dashboard.Name, dashboard.Description, dashboard.ConnectionID, dashboard.LayoutJSON,
		dashboard.AutoRefreshEnabled, dashboard.AutoRefreshIntervalSeconds, dashboard.CreatedAt, dashboard.UpdatedAt,
	)
	return err
}

// Get retrieves a dashboard by ID
func (r *DashboardSQLiteRepository) Get(id string) (*model.Dashboard, error) {
	var d model.Dashboard
	var deletedAt sql.NullTime
	err := r.db.QueryRow(
		"SELECT id, name, description, connection_id, layout_json, auto_refresh_enabled, auto_refresh_interval_seconds, created_at, updated_at, deleted_at FROM dashboards WHERE id = ?",
		id,
	).Scan(&d.ID, &d.Name, &d.Description, &d.ConnectionID, &d.LayoutJSON, &d.AutoRefreshEnabled, &d.AutoRefreshIntervalSeconds, &d.CreatedAt, &d.UpdatedAt, &deletedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("dashboard not found")
		}
		return nil, err
	}
	if deletedAt.Valid {
		d.DeletedAt = &deletedAt.Time
	}
	return &d, nil
}

// ListByConnection returns all non-deleted dashboards for a connection
func (r *DashboardSQLiteRepository) ListByConnection(connectionID string) ([]model.Dashboard, error) {
	rows, err := r.db.Query(
		"SELECT id, name, description, connection_id, layout_json, auto_refresh_enabled, auto_refresh_interval_seconds, created_at, updated_at FROM dashboards WHERE connection_id = ? AND deleted_at IS NULL ORDER BY updated_at DESC",
		connectionID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var dashboards []model.Dashboard
	for rows.Next() {
		var d model.Dashboard
		if err := rows.Scan(&d.ID, &d.Name, &d.Description, &d.ConnectionID, &d.LayoutJSON, &d.AutoRefreshEnabled, &d.AutoRefreshIntervalSeconds, &d.CreatedAt, &d.UpdatedAt); err != nil {
			return nil, err
		}
		dashboards = append(dashboards, d)
	}
	return dashboards, rows.Err()
}

// Update updates a dashboard
func (r *DashboardSQLiteRepository) Update(dashboard *model.Dashboard) error {
	dashboard.UpdatedAt = time.Now()
	_, err := r.db.Exec(
		"UPDATE dashboards SET name = ?, description = ?, connection_id = ?, layout_json = ?, auto_refresh_enabled = ?, auto_refresh_interval_seconds = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL",
		dashboard.Name, dashboard.Description, dashboard.ConnectionID, dashboard.LayoutJSON,
		dashboard.AutoRefreshEnabled, dashboard.AutoRefreshIntervalSeconds, dashboard.UpdatedAt, dashboard.ID,
	)
	return err
}

// SoftDelete marks a dashboard as deleted
func (r *DashboardSQLiteRepository) SoftDelete(id string) error {
	now := time.Now()
	_, err := r.db.Exec(
		"UPDATE dashboards SET deleted_at = ? WHERE id = ? AND deleted_at IS NULL",
		now, id,
	)
	return err
}

// PinChart adds a chart to a dashboard
func (r *DashboardSQLiteRepository) PinChart(chart *model.PinnedChart) error {
	if chart.ID == "" {
		chart.ID = uuid.New().String()
	}
	now := time.Now()
	chart.CreatedAt = now
	chart.UpdatedAt = now

	_, err := r.db.Exec(
		"INSERT INTO pinned_charts (id, dashboard_id, message_id, title, chart_type, sql_query, config_json, position_json, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		chart.ID, chart.DashboardID, chart.MessageID, chart.Title, chart.ChartType, chart.SQLQuery,
		chart.ConfigJSON, chart.PositionJSON, chart.CreatedAt, chart.UpdatedAt,
	)
	return err
}

// GetCharts returns all charts for a dashboard
func (r *DashboardSQLiteRepository) GetCharts(dashboardID string) ([]model.PinnedChart, error) {
	rows, err := r.db.Query(
		"SELECT id, dashboard_id, message_id, title, chart_type, sql_query, config_json, position_json, created_at, updated_at FROM pinned_charts WHERE dashboard_id = ? ORDER BY created_at DESC",
		dashboardID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var charts []model.PinnedChart
	for rows.Next() {
		var c model.PinnedChart
		if err := rows.Scan(&c.ID, &c.DashboardID, &c.MessageID, &c.Title, &c.ChartType, &c.SQLQuery, &c.ConfigJSON, &c.PositionJSON, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		charts = append(charts, c)
	}
	return charts, rows.Err()
}

// GetChartByID retrieves a single chart by ID
func (r *DashboardSQLiteRepository) GetChartByID(chartID string) (*model.PinnedChart, error) {
	var c model.PinnedChart
	err := r.db.QueryRow(
		"SELECT id, dashboard_id, message_id, title, chart_type, sql_query, config_json, position_json, created_at, updated_at FROM pinned_charts WHERE id = ?",
		chartID,
	).Scan(&c.ID, &c.DashboardID, &c.MessageID, &c.Title, &c.ChartType, &c.SQLQuery, &c.ConfigJSON, &c.PositionJSON, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("chart not found")
		}
		return nil, err
	}
	return &c, nil
}

// UnpinChart removes a chart from a dashboard
func (r *DashboardSQLiteRepository) UnpinChart(chartID string) error {
	_, err := r.db.Exec("DELETE FROM pinned_charts WHERE id = ?", chartID)
	return err
}

// UpdateChartPosition updates a chart's position
func (r *DashboardSQLiteRepository) UpdateChartPosition(chartID, positionJSON string) error {
	_, err := r.db.Exec(
		"UPDATE pinned_charts SET position_json = ?, updated_at = ? WHERE id = ?",
		positionJSON, time.Now(), chartID,
	)
	return err
}

// SaveInputs saves dashboard inputs (replaces existing)
func (r *DashboardSQLiteRepository) SaveInputs(dashboardID string, inputs []model.DashboardInput) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec("DELETE FROM dashboard_inputs WHERE dashboard_id = ?", dashboardID); err != nil {
		return err
	}

	for _, input := range inputs {
		if input.ID == "" {
			input.ID = uuid.New().String()
		}
		now := time.Now()
		input.CreatedAt = now
		input.UpdatedAt = now
		if _, err := tx.Exec(
			"INSERT INTO dashboard_inputs (id, dashboard_id, field_name, input_type, label, default_value, config_json, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
			input.ID, input.DashboardID, input.FieldName, input.InputType, input.Label, input.DefaultValue, input.ConfigJSON, input.CreatedAt, input.UpdatedAt,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// GetInputs returns all inputs for a dashboard
func (r *DashboardSQLiteRepository) GetInputs(dashboardID string) ([]model.DashboardInput, error) {
	rows, err := r.db.Query(
		"SELECT id, dashboard_id, field_name, input_type, label, default_value, config_json, created_at, updated_at FROM dashboard_inputs WHERE dashboard_id = ? ORDER BY created_at ASC",
		dashboardID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var inputs []model.DashboardInput
	for rows.Next() {
		var i model.DashboardInput
		if err := rows.Scan(&i.ID, &i.DashboardID, &i.FieldName, &i.InputType, &i.Label, &i.DefaultValue, &i.ConfigJSON, &i.CreatedAt, &i.UpdatedAt); err != nil {
			return nil, err
		}
		inputs = append(inputs, i)
	}
	return inputs, rows.Err()
}

// UpdateLayout updates the dashboard layout JSON
func (r *DashboardSQLiteRepository) UpdateLayout(dashboardID, layoutJSON string) error {
	_, err := r.db.Exec(
		"UPDATE dashboards SET layout_json = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL",
		layoutJSON, time.Now(), dashboardID,
	)
	return err
}

// ToDTO converts a Dashboard entity to DashboardDTO
func (r *DashboardSQLiteRepository) ToDTO(d *model.Dashboard) (*model.DashboardDTO, error) {
	var layout []model.LayoutItem
	if err := json.Unmarshal([]byte(d.LayoutJSON), &layout); err != nil {
		layout = []model.LayoutItem{}
	}

	charts, err := r.GetCharts(d.ID)
	if err != nil {
		return nil, err
	}

	widgets := make([]model.WidgetDTO, len(charts))
	for i, c := range charts {
		var pos model.Position
		json.Unmarshal([]byte(c.PositionJSON), &pos)
		var config map[string]interface{}
		json.Unmarshal([]byte(c.ConfigJSON), &config)

		widgets[i] = model.WidgetDTO{
			ID:         c.ID,
			WidgetType: c.ChartType,
			Title:      c.Title,
			Config:     config,
			Position:   pos,
		}
	}

	return &model.DashboardDTO{
		ID:          d.ID,
		Name:        d.Name,
		Description: d.Description,
		Layout:      layout,
		Widgets:     widgets,
	}, nil
}
