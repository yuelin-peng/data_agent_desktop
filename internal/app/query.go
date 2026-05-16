package app

import (
	"github.com/dataagent/desktop/internal/model"
)

// QueryBindings implements Wails bindings for query execution
func (a *App) QueryBindings() {}

// QueryExecute executes a natural language query
func (a *App) QueryExecute(request model.QueryRequestDTO) (model.QueryResultDTO, error) {
	return model.QueryResultDTO{
		SessionID:         "test-session",
		SQL:               "SELECT * FROM orders LIMIT 100",
		Status:            "success",
		Columns:           []string{"id", "region", "sales", "order_date"},
		Rows:              [][]interface{}{{1, "North", 150000.0, "2024-01-15"}},
		VisualizationType: request.VisualizationType,
		ExecutionTimeMs:   2500,
	}, nil
}

// QueryReExecute re-executes a saved query
func (a *App) QueryReExecute(sessionID string) (model.QueryResultDTO, error) {
	return a.QueryExecute(model.QueryRequestDTO{ConnectionID: "", NaturalLanguage: ""})
}

// QueryHistoryList returns query history for a connection
func (a *App) QueryHistoryList(connectionID string, limit int) ([]model.QuerySessionSummaryDTO, error) {
	return []model.QuerySessionSummaryDTO{}, nil
}
