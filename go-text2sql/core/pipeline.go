package core

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/dataagent/desktop/go-text2sql/config"
	"github.com/dataagent/desktop/go-text2sql/pkg/events"
)

// LLMGeneratorInterface defines the contract for SQL generation
type LLMGeneratorInterface interface {
	Generate(ctx context.Context, dialect string, query string, schemas map[string]string) (string, error)
	GenerateWithContext(ctx context.Context, dialect string, query string, schemas map[string]string, context string) (string, error)
}

// Pipeline handles the Text2SQL execution pipeline
type Pipeline struct {
	cfg           *config.Config
	discovery     *DiscoveryEngine
	llm           LLMGeneratorInterface
	security      *SecurityAudit
	selfCorrect   *SelfCorrection
	streamManager *StreamManager
	queryCache    *QueryCache
	auditLogger   *AuditLogger
}

// NewPipeline creates a new pipeline
func NewPipeline(cfg *config.Config, sm *StreamManager) *Pipeline {
	return &Pipeline{
		cfg:           cfg,
		discovery:     NewDiscoveryEngine(cfg),
		llm:           NewLLMGenerator(cfg),
		security:      NewSecurityAudit(cfg),
		selfCorrect:   NewSelfCorrection(cfg),
		streamManager: sm,
		queryCache:    NewQueryCache(100),
		auditLogger:   NewAuditLogger(cfg),
	}
}

// Execute runs the full Text2SQL pipeline
func (p *Pipeline) Execute(ctx context.Context, sessionID string, db *sql.DB, dialect string, query string) {
	startTime := time.Now()
	p.streamManager.CreateSession(sessionID)
	defer p.streamManager.CloseSession(sessionID)

	// Log pipeline start
	p.auditLogger.LogPipelineStart(sessionID, query, dialect)

	// Stage 1: Input validation
	p.emitStatus(sessionID, "input", "Processing query...")

	if len(query) == 0 || len(query) > 2048 {
		p.emitError(sessionID, 400, "Invalid query", "Query must be between 1 and 2048 characters")
		p.emitComplete(sessionID, "error", time.Since(startTime).Milliseconds())
		p.auditLogger.LogPipelineComplete(sessionID, "error", time.Since(startTime).Milliseconds(), "")
		return
	}

	// Check cache
	if db != nil {
		// We can't easily get connection string here, so skip cache for now
		// In production, we'd use a connection identifier
	}

	// Stage 2: Discovery
	p.emitStatus(sessionID, "discovery", "Analyzing database schema...")

	// Build topology if needed
	if err := p.discovery.BuildTopology(ctx, db, dialect); err != nil {
		p.emitError(sessionID, 500, "Schema analysis failed", err.Error())
		p.emitComplete(sessionID, "error", time.Since(startTime).Milliseconds())
		p.auditLogger.LogPipelineComplete(sessionID, "error", time.Since(startTime).Milliseconds(), "")
		return
	}

	discoverResult, err := p.discovery.Discover(query)
	if err != nil {
		p.emitError(sessionID, 404, "No relevant tables found", err.Error())
		p.emitComplete(sessionID, "error", time.Since(startTime).Milliseconds())
		p.auditLogger.LogPipelineComplete(sessionID, "error", time.Since(startTime).Milliseconds(), "")
		return
	}

	p.streamManager.EmitTables(sessionID, discoverResult.Tables, discoverResult.MatchScores)

	// Stage 3: Generation
	p.emitStatus(sessionID, "generation", "Generating SQL...")

	schemas := p.getSchemas(discoverResult.Tables)
	sql, err := p.llm.Generate(ctx, dialect, query, schemas)
	if err != nil {
		p.emitError(sessionID, 502, "SQL generation failed", err.Error())
		p.emitComplete(sessionID, "error", time.Since(startTime).Milliseconds())
		p.auditLogger.LogPipelineComplete(sessionID, "error", time.Since(startTime).Milliseconds(), "")
		return
	}

	p.streamManager.EmitSQL(sessionID, sql, false)

	// Stage 4: Security Audit
	p.emitStatus(sessionID, "audit", "Running security audit...")

	auditResult := p.security.Audit(sql)
	if !auditResult.Passed {
		p.emitError(sessionID, 403, "Security violation", auditResult.Violation)
		p.emitComplete(sessionID, "rejected", time.Since(startTime).Milliseconds())
		p.auditLogger.LogSecurityEvent(sessionID, "blocked", sql, auditResult.Violation)
		p.auditLogger.LogPipelineComplete(sessionID, "rejected", time.Since(startTime).Milliseconds(), sql)
		return
	}

	if auditResult.ModifiedSQL != "" {
		sql = auditResult.ModifiedSQL
		p.streamManager.EmitSQL(sessionID, sql, true)
		p.auditLogger.LogSecurityEvent(sessionID, "modified", sql, "LIMIT injected")
	}

	// Stage 5: Execution with self-correction
	var result *events.ResultPayload
	attempt := 0

	for {
		p.emitStatus(sessionID, "execution", "Executing query...")

		result, err = p.executeQuery(ctx, db, sql)
		if err == nil {
			break
		}

		attempt++
		if !p.selfCorrect.CanRetry(attempt) {
			p.emitError(sessionID, 509, "Max retries exceeded", p.selfCorrect.ExtractErrorMessage(err))
			p.emitComplete(sessionID, "error", time.Since(startTime).Milliseconds())
			p.auditLogger.LogPipelineComplete(sessionID, "error", time.Since(startTime).Milliseconds(), sql)
			return
		}

		p.emitStatus(sessionID, "self-correction", fmt.Sprintf("Attempting to fix SQL (attempt %d/%d)...", attempt, p.cfg.Execution.MaxRetries))

		context := p.selfCorrect.BuildCorrectionPrompt(sql, err.Error())
		correctedSQL, genErr := p.llm.GenerateWithContext(ctx, dialect, query, schemas, context)
		if genErr != nil {
			p.emitError(sessionID, 502, "Correction failed", genErr.Error())
			continue
		}

		auditResult = p.security.Audit(correctedSQL)
		if !auditResult.Passed {
			p.emitError(sessionID, 403, "Corrected SQL rejected", auditResult.Violation)
			continue
		}

		sql = auditResult.ModifiedSQL
		if sql == "" {
			sql = correctedSQL
		}
	}

	// Stage 6: Result
	p.streamManager.EmitResult(sessionID, *result)
	p.emitComplete(sessionID, "success", time.Since(startTime).Milliseconds())
	p.auditLogger.LogPipelineComplete(sessionID, "success", time.Since(startTime).Milliseconds(), sql)
}

func (p *Pipeline) executeQuery(ctx context.Context, db *sql.DB, sql string) (*events.ResultPayload, error) {
	if db == nil {
		return nil, fmt.Errorf("database connection is nil")
	}

	start := time.Now()

	rows, err := db.QueryContext(ctx, sql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	var headers []events.ColumnHeader
	for _, col := range columns {
		headers = append(headers, events.ColumnHeader{
			Key:         col,
			DisplayName: col,
			DataType:    "string",
		})
	}

	var resultRows []map[string]interface{}
	for rows.Next() {
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			continue
		}

		row := make(map[string]interface{})
		for i, col := range columns {
			row[col] = values[i]
		}
		resultRows = append(resultRows, row)
	}

	return &events.ResultPayload{
		Headers:         headers,
		Rows:            resultRows,
		ExecutionTimeMs: time.Since(start).Milliseconds(),
		HasMore:         len(resultRows) >= p.cfg.Security.MaxRows,
	}, nil
}

func (p *Pipeline) getSchemas(tables []string) map[string]string {
	schemas := make(map[string]string)
	for _, name := range tables {
		if schema := p.discovery.GetTableSchema(name); schema != "" {
			schemas[name] = schema
		}
	}
	return schemas
}

func (p *Pipeline) emitStatus(sessionID string, stage string, message string) {
	p.streamManager.EmitStatus(sessionID, stage, message)
}

func (p *Pipeline) emitError(sessionID string, code int, message string, detail string) {
	p.streamManager.EmitError(sessionID, code, message, detail)
}

func (p *Pipeline) emitComplete(sessionID string, status string, durationMs int64) {
	p.streamManager.EmitComplete(sessionID, status, durationMs)
}
