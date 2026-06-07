package text2sql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/dataagent/desktop/internal/service/llm"
	"github.com/dataagent/desktop/internal/service/text2sql/internal/prompt"
	"github.com/dataagent/desktop/internal/service/text2sql/pkg/events"
)

// LLMGeneratorInterface defines the contract for SQL generation
type LLMGeneratorInterface interface {
	Generate(ctx context.Context, dialect string, query string, schemas map[string]string, dbInfo string) (string, error)
	GenerateWithContext(ctx context.Context, dialect string, query string, schemas map[string]string, dbInfo string, context string) (string, error)
	GenerateFromPrompt(ctx context.Context, promptText string) (string, error)
	GenerateRawFromPrompt(ctx context.Context, promptText string) (string, error)
}

// Pipeline handles the Text2SQL execution pipeline
type Pipeline struct {
	cfg           *Config
	discovery     *DiscoveryEngine
	llm           LLMGeneratorInterface
	security      *SecurityAudit
	selfCorrect   *SelfCorrection
	streamManager *StreamManager
	queryCache    *QueryCache
	auditLogger   *AuditLogger
}

// NewPipeline creates a new pipeline
func NewPipeline(cfg *Config, sm *StreamManager) *Pipeline {
	auditLogger := NewAuditLogger(cfg)
	llm := NewLLMGenerator(cfg)
	discovery := NewDiscoveryEngine(cfg)

	// Inject LLM relevance assessor if enabled
	if cfg.Discovery.Relevance.Enabled {
		assessor := NewRelevanceAssessor(llm, &cfg.Discovery.Relevance, auditLogger)
		discovery.SetRelevanceAssessor(assessor)
	}

	return &Pipeline{
		cfg:           cfg,
		discovery:     discovery,
		llm:           llm,
		security:      NewSecurityAudit(cfg),
		selfCorrect:   NewSelfCorrection(cfg),
		streamManager: sm,
		queryCache:    NewQueryCache(100),
		auditLogger:   auditLogger,
	}
}

// Execute runs the full Text2SQL pipeline
// Note: The caller must create the session stream BEFORE calling Execute
func (p *Pipeline) Execute(ctx context.Context, sessionID string, db *sql.DB, dialect string, query string) {
	log.Printf("[Pipeline] Execute started: session=%s dialect=%s query=%s\n", sessionID, dialect, query)
	startTime := time.Now()
	// Session is created by the caller (e.g., Text2SqlExecute) so the event forwarder
	// can subscribe before pipeline starts emitting events
	defer func() {
		log.Printf("[Pipeline] Execute finished: session=%s\n", sessionID)
		p.streamManager.CloseSession(sessionID)
	}()

	// Log pipeline start
	p.auditLogger.LogPipelineStart(sessionID, query, dialect)

	// Stage 1: Input validation
	log.Printf("[Pipeline] Stage 1: Input validation\n")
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
	log.Printf("[Pipeline] Stage 2: Discovery\n")
	p.emitStatus(sessionID, "discovery", "Analyzing database schema...")

	// Build topology if needed
	log.Printf("[Pipeline] Building topology...\n")
	if err := p.discovery.BuildTopology(ctx, db, dialect); err != nil {
		log.Printf("[Pipeline] BuildTopology failed: %v\n", err)
		p.emitError(sessionID, 500, "Schema analysis failed", err.Error())
		p.emitComplete(sessionID, "error", time.Since(startTime).Milliseconds())
		p.auditLogger.LogPipelineComplete(sessionID, "error", time.Since(startTime).Milliseconds(), "")
		return
	}
	log.Printf("[Pipeline] Topology built successfully\n")

	log.Printf("[Pipeline] Running discovery...\n")
	p.emitStatus(sessionID, "discovery", "Using LLM to identify relevant tables...")
	discoverResult, err := p.discovery.DiscoverWithContext(ctx, query)
	if err != nil {
		log.Printf("[Pipeline] Discover failed: %v\n", err)
		p.emitError(sessionID, 404, "No relevant tables found", err.Error())
		p.emitComplete(sessionID, "error", time.Since(startTime).Milliseconds())
		p.auditLogger.LogPipelineComplete(sessionID, "error", time.Since(startTime).Milliseconds(), "")
		return
	}
	log.Printf("[Pipeline] Discovery found tables: %v\n", discoverResult.Tables)

	p.streamManager.EmitTablesWithDetails(sessionID, discoverResult.Tables, discoverResult.MatchScores, 0, "", false, true)

	// Stage 3: Generation
	log.Printf("[Pipeline] Stage 3: LLM Generation\n")
	p.emitStatus(sessionID, "generation", "Generating SQL...")

	schemas := p.getSchemas(discoverResult.Tables)
	dbInfo := p.getDatabaseInfo(ctx, db, dialect)
	log.Printf("[Pipeline] Calling LLM.Generate with %d schemas...\n", len(schemas))

	// Build prompt with sample data if available (T013, T018)
	sampleContext := p.discovery.GetSampleContext(discoverResult.Tables)

	// Register retry callback to emit retry events to frontend
	if lg, ok := p.llm.(*LLMGenerator); ok {
		lg.SetRetryCallback(func(attempt int, maxRetries int, backoff time.Duration) {
			p.streamManager.EmitRetry(sessionID, attempt, maxRetries, backoff.Milliseconds(), "timeout")
		})
		defer lg.SetRetryCallback(nil) // clean up after generation
	}

	var generatedSql string
	if sampleContext != "" {
		promptText := prompt.BuildWithSamples(dialect, query, schemas, dbInfo, sampleContext)
		generatedSql, err = p.llm.GenerateFromPrompt(ctx, promptText)
	} else {
		generatedSql, err = p.llm.Generate(ctx, dialect, query, schemas, dbInfo)
	}

	if err != nil {
		log.Printf("[Pipeline] LLM.Generate failed: %v\n", err)
		var authErr *llm.LLMAuthError
		if errors.As(err, &authErr) {
			p.emitError(sessionID, authErr.Code, authErr.Message, authErr.Detail)
		} else {
			p.emitError(sessionID, 502, "SQL generation failed", err.Error())
		}
		p.emitComplete(sessionID, "error", time.Since(startTime).Milliseconds())
		p.auditLogger.LogPipelineComplete(sessionID, "error", time.Since(startTime).Milliseconds(), "")
		return
	}
	log.Printf("[Pipeline] Generated SQL: %s\n", generatedSql)

	if strings.TrimSpace(generatedSql) == "" {
		p.emitError(sessionID, 502, "SQL generation failed", "The AI model returned an empty response. Please check that Ollama is running and the model is properly loaded.")
		p.emitComplete(sessionID, "error", time.Since(startTime).Milliseconds())
		p.auditLogger.LogPipelineComplete(sessionID, "error", time.Since(startTime).Milliseconds(), "")
		return
	}

	p.streamManager.EmitSQL(sessionID, generatedSql, false)

	// Stage 4: Security Audit
	log.Printf("[Pipeline] Stage 4: Security Audit\n")
	p.emitStatus(sessionID, "audit", "Running security audit...")

	auditResult := p.security.Audit(generatedSql)
	if !auditResult.Passed {
		p.emitError(sessionID, 403, "Security violation", auditResult.Violation)
		p.emitComplete(sessionID, "rejected", time.Since(startTime).Milliseconds())
		p.auditLogger.LogSecurityEvent(sessionID, "blocked", generatedSql, auditResult.Violation)
		p.auditLogger.LogPipelineComplete(sessionID, "rejected", time.Since(startTime).Milliseconds(), generatedSql)
		return
	}

	if auditResult.ModifiedSQL != "" {
		generatedSql = auditResult.ModifiedSQL
		p.streamManager.EmitSQL(sessionID, generatedSql, true)
		p.auditLogger.LogSecurityEvent(sessionID, "modified", generatedSql, "LIMIT injected")
	}

	// Stage 5: Execution with self-correction
	log.Printf("[Pipeline] Stage 5: Execution\n")
	var result *events.ResultPayload
	attempt := 0

	for {
		p.emitStatus(sessionID, "execution", "Executing query...")

		result, err = p.executeQuery(ctx, db, generatedSql)
		if err == nil {
			break
		}

		attempt++
		if !p.selfCorrect.CanRetry(attempt) {
			p.emitError(sessionID, 509, "Max retries exceeded", p.selfCorrect.ExtractErrorMessage(err))
			p.emitComplete(sessionID, "error", time.Since(startTime).Milliseconds())
			p.auditLogger.LogPipelineComplete(sessionID, "error", time.Since(startTime).Milliseconds(), generatedSql)
			return
		}

		p.emitStatus(sessionID, "self-correction", fmt.Sprintf("Attempting to fix SQL (attempt %d/%d)...", attempt, p.cfg.Execution.MaxRetries))

		context := p.selfCorrect.BuildCorrectionPrompt(generatedSql, err.Error())
		correctedSQL, genErr := p.llm.GenerateWithContext(ctx, dialect, query, schemas, dbInfo, context)
		if genErr != nil {
			p.emitError(sessionID, 502, "Correction failed", genErr.Error())
			continue
		}

		auditResult = p.security.Audit(correctedSQL)
		if !auditResult.Passed {
			p.emitError(sessionID, 403, "Corrected SQL rejected", auditResult.Violation)
			continue
		}

		generatedSql = auditResult.ModifiedSQL
		if generatedSql == "" {
			generatedSql = correctedSQL
		}
		p.streamManager.EmitSQL(sessionID, generatedSql, true)
	}

	// Stage 6: Result
	log.Printf("[Pipeline] Stage 6: Emitting result\n")
	p.streamManager.EmitResult(sessionID, *result)
	p.emitComplete(sessionID, "success", time.Since(startTime).Milliseconds())
	p.auditLogger.LogPipelineComplete(sessionID, "success", time.Since(startTime).Milliseconds(), generatedSql)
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

func (p *Pipeline) getDatabaseInfo(ctx context.Context, db *sql.DB, dialect string) string {
	if db == nil {
		return fmt.Sprintf("Database: %s", dialect)
	}

	var dbName, version string
	switch dialect {
	case "postgres":
		_ = db.QueryRowContext(ctx, "SELECT current_database(), version()").Scan(&dbName, &version)
	case "mysql":
		_ = db.QueryRowContext(ctx, "SELECT database(), version()").Scan(&dbName, &version)
	case "sqlserver":
		_ = db.QueryRowContext(ctx, "SELECT DB_NAME(), @@VERSION").Scan(&dbName, &version)
	case "sqlite":
		dbName = "sqlite"
		_ = db.QueryRowContext(ctx, "SELECT sqlite_version()").Scan(&version)
	}

	if dbName == "" {
		dbName = "unknown"
	}
	if version != "" {
		// Truncate version to first line to keep it concise
		if idx := strings.Index(version, "\n"); idx > 0 {
			version = version[:idx]
		}
		return fmt.Sprintf("Database: %s (%s) - %s", dialect, dbName, version)
	}
	return fmt.Sprintf("Database: %s (%s)", dialect, dbName)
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
