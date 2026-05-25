package dashboard

import (
	"fmt"
	"strings"

	"github.com/dataagent/desktop/internal/model"
	"github.com/dataagent/desktop/internal/repository"
)

// InputService handles dashboard input logic
type InputService struct {
	repo     *repository.DashboardSQLiteRepository
	executor QueryExecutor
}

// QueryExecutor executes SQL queries
type QueryExecutor interface {
	ExecuteSQL(connectionID, sql string) (*model.QueryResult, error)
}

// NewInputService creates a new input service
func NewInputService(repo *repository.DashboardSQLiteRepository, executor QueryExecutor) *InputService {
	return &InputService{repo: repo, executor: executor}
}

// PopulateDropdown populates dropdown values for a field by executing DISTINCT query
func (s *InputService) PopulateDropdown(dashboardID, fieldName string) ([]string, error) {
	dashboard, err := s.repo.Get(dashboardID)
	if err != nil {
		return nil, err
	}

	// Build DISTINCT query for the field
	sqlQuery := fmt.Sprintf("SELECT DISTINCT %s FROM (SELECT * FROM data_source) AS sub ORDER BY %s LIMIT 100", fieldName, fieldName)

	if s.executor == nil {
		return nil, fmt.Errorf("query executor not available")
	}

	result, err := s.executor.ExecuteSQL(dashboard.ConnectionID, sqlQuery)
	if err != nil {
		return nil, err
	}

	var values []string
	for _, row := range result.Rows {
		if len(row) > 0 && row[0] != nil {
			values = append(values, fmt.Sprintf("%v", row[0]))
		}
	}

	return values, nil
}

// ApplyDateFilter modifies a SQL query to add date range filtering
func (s *InputService) ApplyDateFilter(sqlQuery, fieldName, startDate, endDate string) (string, error) {
	if startDate == "" && endDate == "" {
		return sqlQuery, nil
	}

	// Simple approach: add WHERE clause
	var conditions []string

	if startDate != "" {
		conditions = append(conditions, fmt.Sprintf("%s >= '%s'", fieldName, startDate))
	}
	if endDate != "" {
		conditions = append(conditions, fmt.Sprintf("%s <= '%s'", fieldName, endDate))
	}

	if len(conditions) == 0 {
		return sqlQuery, nil
	}

	// Check if query already has WHERE
	upperQuery := strings.ToUpper(sqlQuery)
	if strings.Contains(upperQuery, "WHERE") {
		// Add AND conditions
		return sqlQuery + " AND " + strings.Join(conditions, " AND "), nil
	}

	// Add WHERE clause before ORDER BY or GROUP BY if present
	orderIdx := strings.Index(upperQuery, "ORDER BY")
	groupIdx := strings.Index(upperQuery, "GROUP BY")

	insertIdx := len(sqlQuery)
	if orderIdx != -1 && (groupIdx == -1 || orderIdx < groupIdx) {
		insertIdx = orderIdx
	} else if groupIdx != -1 {
		insertIdx = groupIdx
	}

	before := sqlQuery[:insertIdx]
	after := sqlQuery[insertIdx:]

	return before + " WHERE " + strings.Join(conditions, " AND ") + " " + after, nil
}

// ValidateInputField checks if a field exists in the query context
func (s *InputService) ValidateInputField(sqlQuery, fieldName string) bool {
	// Simple check: field name appears in query
	return strings.Contains(strings.ToLower(sqlQuery), strings.ToLower(fieldName))
}
