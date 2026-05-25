package integration

import (
	"testing"
	"time"

	"github.com/dataagent/desktop/internal/model"
	"github.com/dataagent/desktop/internal/repository"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestDashboardPinning_CRUD(t *testing.T) {
	db, err := repository.NewSQLiteDB(":memory:")
	require.NoError(t, err)
	defer db.Close()

	// Run migrations
	migrations := []repository.Migration{
		{Version: "001", SQL: `CREATE TABLE dashboards (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			description TEXT,
			connection_id TEXT NOT NULL,
			layout_json TEXT NOT NULL DEFAULT '[]',
			auto_refresh_enabled BOOLEAN NOT NULL DEFAULT 0,
			auto_refresh_interval_seconds INTEGER NOT NULL DEFAULT 30,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			deleted_at TIMESTAMP
		);
		CREATE TABLE pinned_charts (
			id TEXT PRIMARY KEY,
			dashboard_id TEXT NOT NULL,
			message_id TEXT NOT NULL,
			title TEXT NOT NULL,
			chart_type TEXT NOT NULL,
			sql_query TEXT NOT NULL,
			config_json TEXT NOT NULL DEFAULT '{}',
			position_json TEXT NOT NULL DEFAULT '{}',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);`},
	}
	require.NoError(t, db.Migrate(migrations))

	repo := repository.NewDashboardSQLiteRepository(db.DB())

	// Create dashboard
	dashboard := &model.Dashboard{
		ID:           uuid.New().String(),
		Name:         "Sales Dashboard",
		ConnectionID: "conn-1",
		LayoutJSON:   "[]",
	}
	require.NoError(t, repo.Create(dashboard))

	// Pin a chart
	chart := &model.PinnedChart{
		ID:           uuid.New().String(),
		DashboardID:  dashboard.ID,
		MessageID:    "msg-1",
		Title:        "Monthly Revenue",
		ChartType:    "bar",
		SQLQuery:     "SELECT month, revenue FROM sales",
		ConfigJSON:   "{}",
		PositionJSON: `{"x":0,"y":0,"w":6,"h":4}`,
	}
	require.NoError(t, repo.PinChart(chart))

	// Get charts
	charts, err := repo.GetCharts(dashboard.ID)
	require.NoError(t, err)
	require.Len(t, charts, 1)
	require.Equal(t, "Monthly Revenue", charts[0].Title)

	// Unpin chart
	require.NoError(t, repo.UnpinChart(chart.ID))

	// Verify unpin
	charts, err = repo.GetCharts(dashboard.ID)
	require.NoError(t, err)
	require.Len(t, charts, 0)

	// Soft delete dashboard
	require.NoError(t, repo.SoftDelete(dashboard.ID))

	// Verify dashboard is soft deleted
	_, err = repo.Get(dashboard.ID)
	require.NoError(t, err)
	list, err := repo.ListByConnection("conn-1")
	require.NoError(t, err)
	require.Len(t, list, 0)
}
