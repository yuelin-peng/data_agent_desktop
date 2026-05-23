package app

import (
	"log"
	"time"

	"github.com/dataagent/desktop/internal/model"
	"github.com/dataagent/desktop/internal/service/ai"
	"github.com/dataagent/desktop/internal/service/db"
	"github.com/google/uuid"
)

// QueryBindings implements Wails bindings for query execution
func (a *App) QueryBindings() {}

// QueryExecute executes a natural language query
func (a *App) QueryExecute(request model.QueryRequestDTO) (model.QueryResultDTO, error) {
	if request.ConnectionID == "" {
		return model.QueryResultDTO{}, model.NewError(model.ErrCodeBadRequest,
			"No connection selected", "Please select a database connection first")
	}
	if request.NaturalLanguage == "" {
		return model.QueryResultDTO{}, model.NewError(model.ErrCodeBadRequest,
			"Query is empty", "Please enter a question")
	}

	// Get connection profile
	profile, err := a.connectionRepo.Get(request.ConnectionID)
	if err != nil {
		return model.QueryResultDTO{}, model.NewError(model.ErrCodeNotFound,
			"Connection not found", err.Error())
	}

	// Get password from keyring
	password, _ := a.keyring.Get(profile.KeyringKey)

	// Connect to database
	connector, err := db.ConnectorFactory(profile.DbType)
	if err != nil {
		return model.QueryResultDTO{}, model.NewError(model.ErrCodeBadRequest,
			"Unsupported database type", err.Error())
	}

	sqlDB, err := connector.Connect(profile.Host, profile.Port, profile.DatabaseName, profile.Username, password)
	if err != nil {
		return model.QueryResultDTO{}, model.NewError(model.ErrCodeBadGateway,
			"Failed to connect to database", err.Error())
	}
	defer sqlDB.Close()

	// Harvest schema for context
	schema, err := a.harvester.Harvest(sqlDB, connector.Dialect())
	if err != nil {
		// Non-fatal: proceed without schema context
		schema = []db.SchemaInfo{}
	}

	// Build AI context
	ctx := ai.MCPContext{
		Schema: convertSchemaToAI(schema),
	}

	// Generate SQL
	genResult, err := a.generator.Generate(ctx, request.NaturalLanguage)
	if err != nil {
		return model.QueryResultDTO{}, model.NewError(model.ErrCodeServiceUnavailable,
			"Failed to generate SQL", err.Error())
	}

	// Audit generated SQL
	auditResult := a.auditor.Audit(genResult.SQL)
	if !auditResult.Passed {
		return model.QueryResultDTO{}, model.NewError(model.ErrCodeForbidden,
			"Query blocked by security audit", auditResult.BlockedReason)
	}

	// Execute query
	start := time.Now()
	rows, columns, rowCount, err := a.executor.ExecuteWithLimits(sqlDB, genResult.SQL)
	if err != nil {
		return model.QueryResultDTO{}, model.NewError(model.ErrCodeBadGateway,
			"Query execution failed", err.Error())
	}
	elapsed := time.Since(start)

	// Create session
	session := model.QuerySession{
		ID:                uuid.New().String(),
		ConnectionID:      request.ConnectionID,
		NaturalLanguage:   request.NaturalLanguage,
		GeneratedSQL:      genResult.SQL,
		Status:            "success",
		ExecutionTimeMs:   int(elapsed.Milliseconds()),
		RowCount:          rowCount,
		VisualizationType: request.VisualizationType,
		CreatedAt:         time.Now(),
	}

	if err := a.queryRepo.Create(&session); err != nil {
		// Non-fatal: log but don't fail the query
		log.Printf("failed to save query session: %v\n", err)
	}

	return model.QueryResultDTO{
		SessionID:         session.ID,
		SQL:               genResult.SQL,
		Status:            "success",
		Columns:           columns,
		Rows:              rows,
		VisualizationType: request.VisualizationType,
		ExecutionTimeMs:   int(elapsed.Milliseconds()),
	}, nil
}

// QueryReExecute re-executes a saved query
func (a *App) QueryReExecute(sessionID string) (model.QueryResultDTO, error) {
	session, err := a.queryRepo.Get(sessionID)
	if err != nil {
		return model.QueryResultDTO{}, model.NewError(model.ErrCodeNotFound,
			"Query session not found", err.Error())
	}

	profile, err := a.connectionRepo.Get(session.ConnectionID)
	if err != nil {
		return model.QueryResultDTO{}, model.NewError(model.ErrCodeNotFound,
			"Connection not found", err.Error())
	}

	password, _ := a.keyring.Get(profile.KeyringKey)

	connector, err := db.ConnectorFactory(profile.DbType)
	if err != nil {
		return model.QueryResultDTO{}, model.NewError(model.ErrCodeBadRequest,
			"Unsupported database type", err.Error())
	}

	sqlDB, err := connector.Connect(profile.Host, profile.Port, profile.DatabaseName, profile.Username, password)
	if err != nil {
		return model.QueryResultDTO{}, model.NewError(model.ErrCodeBadGateway,
			"Failed to connect to database", err.Error())
	}
	defer sqlDB.Close()

	// Audit
	auditResult := a.auditor.Audit(session.GeneratedSQL)
	if !auditResult.Passed {
		return model.QueryResultDTO{}, model.NewError(model.ErrCodeForbidden,
			"Query blocked by security audit", auditResult.BlockedReason)
	}

	start := time.Now()
	rows, columns, _, err := a.executor.ExecuteWithLimits(sqlDB, session.GeneratedSQL)
	if err != nil {
		return model.QueryResultDTO{}, model.NewError(model.ErrCodeBadGateway,
			"Query execution failed", err.Error())
	}
	elapsed := time.Since(start)

	return model.QueryResultDTO{
		SessionID:         session.ID,
		SQL:               session.GeneratedSQL,
		Status:            "success",
		Columns:           columns,
		Rows:              rows,
		VisualizationType: session.VisualizationType,
		ExecutionTimeMs:   int(elapsed.Milliseconds()),
	}, nil
}

// QueryHistoryList returns query history for a connection
func (a *App) QueryHistoryList(connectionID string, limit int) ([]model.QuerySessionSummaryDTO, error) {
	sessions, err := a.queryRepo.List(connectionID, limit)
	if err != nil {
		return nil, model.NewError(model.ErrCodeBadGateway,
			"Failed to load query history", err.Error())
	}

	dtos := make([]model.QuerySessionSummaryDTO, 0)
	for _, s := range sessions {
		dtos = append(dtos, model.QuerySessionSummaryDTO{
			ID:              s.ID,
			NaturalLanguage: s.NaturalLanguage,
			Status:          s.Status,
			CreatedAt:       s.CreatedAt,
		})
	}
	return dtos, nil
}

func convertSchemaToAI(schema []db.SchemaInfo) []ai.SchemaInfo {
	var result []ai.SchemaInfo
	for _, s := range schema {
		result = append(result, ai.SchemaInfo{
			TableName:  s.TableName,
			ColumnName: s.ColumnName,
			DataType:   s.DataType,
			Comment:    s.Comment,
		})
	}
	return result
}
