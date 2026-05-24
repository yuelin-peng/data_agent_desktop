package text2sql

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/dataagent/desktop/internal/service/text2sql/internal/prompt"
	"github.com/dataagent/desktop/internal/service/text2sql/internal/topology"
)

// DiscoveryEngine handles table discovery without vector databases
type DiscoveryEngine struct {
	cfg               *Config
	graph             *topology.Graph
	terminology       map[string][]string // informal term -> []canonical terms
	schemaHash        string              // cached schema hash for change detection
	sampler           Sampler             // data sampler for LLM prompt enrichment
	formatter         *PromptFormatter    // prompt formatter for sample data
	relevanceAssessor *RelevanceAssessor  // LLM-powered relevance assessment (optional)
}

// informalTerminology maps common business terms to database terminology
var informalTerminology = map[string][]string{
	"customer": {"user", "client", "account"},
	"client":   {"user", "customer", "account"},
	"sale":     {"order", "transaction", "purchase"},
	"purchase": {"order", "transaction", "sale"},
	"product":  {"item", "sku", "goods"},
	"item":     {"product", "sku", "goods"},
	"employee": {"user", "staff", "person"},
	"staff":    {"employee", "user", "person"},
	"revenue":  {"total", "amount", "sum"},
	"income":   {"total", "amount", "revenue"},
	"price":    {"cost", "amount", "rate"},
	"cost":     {"price", "amount", "rate"},
	"date":     {"time", "created_at", "updated_at"},
	"when":     {"time", "date", "created_at"},
	"location": {"address", "city", "region"},
	"address":  {"location", "street", "city"},
	"category": {"type", "group", "class"},
	"type":     {"category", "group", "class"},
	"status":   {"state", "condition", "phase"},
	"quantity": {"count", "amount", "number"},
	"count":    {"quantity", "amount", "number"},
}

// NewDiscoveryEngine creates a new discovery engine
func NewDiscoveryEngine(cfg *Config) *DiscoveryEngine {
	de := &DiscoveryEngine{
		cfg:         cfg,
		graph:       topology.NewGraph(),
		terminology: informalTerminology,
		formatter:   NewPromptFormatter(cfg.LLM.MaxTokens),
	}

	// Initialize sampler if sampling is enabled
	if cfg.Sampling.Enabled {
		de.sampler = NewTableSampler("", cfg.Sampling.PIIFilterLevel)
	}

	return de
}

// SetRelevanceAssessor injects the LLM relevance assessor for two-pass discovery.
// Called by the Pipeline after creating the LLM generator.
func (de *DiscoveryEngine) SetRelevanceAssessor(assessor *RelevanceAssessor) {
	de.relevanceAssessor = assessor
}

// GetRelevanceAssessor returns the current relevance assessor for observability
func (de *DiscoveryEngine) GetRelevanceAssessor() *RelevanceAssessor {
	return de.relevanceAssessor
}

// BuildTopology scans database metadata and builds the topology graph
func (de *DiscoveryEngine) BuildTopology(ctx context.Context, db *sql.DB, dialect string) error {
	// Skip if topology already populated (for testing)
	if len(de.graph.Tables) > 0 && de.graph.IsComplete {
		return nil
	}

	if db == nil {
		return fmt.Errorf("database connection is nil")
	}

	queries := topology.QueriesForDialect(dialect)

	// Clear existing graph
	de.graph = topology.NewGraph()

	// Fetch tables
	tables, err := de.fetchTables(ctx, db, queries.ListTables)
	if err != nil {
		return fmt.Errorf("failed to fetch tables: %w", err)
	}

	// Handle empty schema
	if len(tables) == 0 {
		return fmt.Errorf("no tables found in database - the schema may be empty or the user may lack privileges")
	}

	// Check for large schemas and enable lazy loading if needed
	const lazyLoadThreshold = 1000
	if len(tables) > lazyLoadThreshold {
		// For very large schemas, load only first batch
		return de.buildTopologyLazy(ctx, db, queries, tables)
	}

	// Fetch columns for each table
	columns, err := de.fetchColumns(ctx, db, queries.ListColumns)
	if err != nil {
		return fmt.Errorf("failed to fetch columns: %w", err)
	}

	// Fetch foreign keys (optional - may fail if no FK support)
	foreignKeys, fkErr := de.fetchForeignKeys(ctx, db, queries.ListForeignKeys)
	if fkErr != nil {
		// Log but don't fail - some databases may not have FK metadata
		foreignKeys = make(map[string][]topology.ForeignKey)
	}

	// Build graph
	for tableName, comment := range tables {
		node := &topology.TableNode{
			Name:    tableName,
			Comment: comment,
		}

		if cols, ok := columns[tableName]; ok {
			node.Columns = cols
		}

		if fks, ok := foreignKeys[tableName]; ok {
			node.ForeignKeys = fks
		}

		de.graph.AddTable(node)
	}

	// Build incoming keys
	for _, table := range de.graph.Tables {
		for _, fk := range table.ForeignKeys {
			if refTable, ok := de.graph.GetTable(fk.RefTableName); ok {
				refTable.IncomingKeys = append(refTable.IncomingKeys, topology.ForeignKey{
					ColumnName:    fk.RefColumnName,
					RefTableName:  table.Name,
					RefColumnName: fk.ColumnName,
				})
			}
		}
	}

	// Compute and store schema hash for change detection
	de.schemaHash = de.graph.ComputeHash()

	// NEW: Sample data from tables if sampling is enabled (T011)
	if de.cfg.Sampling.Enabled && de.sampler != nil {
		// T029: Clear cache at start of each build session
		if ts, ok := de.sampler.(*TableSampler); ok {
			ts.ClearCache()
		}
		de.sampleTables(ctx, db, dialect)
	}

	return nil
}

// sampleTables performs data sampling for all tables in the graph.
// Prioritizes enum coverage: fetches enough rows so every enum value is represented.
func (de *DiscoveryEngine) sampleTables(ctx context.Context, db *sql.DB, dialect string) {
	// Create dialect-aware sampler
	sampler := NewTableSampler(dialect, de.cfg.Sampling.PIIFilterLevel)
	de.sampler = sampler

	for tableName, table := range de.graph.Tables {
		// Skip views and system tables (T022 foundation)
		if de.isViewOrSystemTable(tableName, dialect) {
			table.HasSampling = true
			continue
		}

		// Create timeout context for per-table sampling (T020 foundation)
		sampleCtx, cancel := context.WithTimeout(ctx, de.cfg.Sampling.SampleDataTimeout())

		var sample *topology.TableSample

		// Step 1: Detect enum columns first (lightweight, high-value)
		enumSets, _ := sampler.DetectEnumColumns(sampleCtx, db, tableName, table.Columns, &de.cfg.Sampling)

		// Step 2: Sample rows with coverage-aware strategy
		if de.cfg.Sampling.MaxRowsPerTable > 0 {
			var colNames []string
			for _, col := range table.Columns {
				colNames = append(colNames, col.Name)
			}

			// Fetch an initial batch.
			// Tables WITH enums: fetch up to 20 rows to maximize coverage chances.
			// Tables WITHOUT enums: a single row is enough to show data shape.
			batchCfg := de.cfg.Sampling
			if len(enumSets) > 0 {
				batchCfg.MaxRowsPerTable = max(batchCfg.MaxRowsPerTable, 20)
			} else {
				batchCfg.MaxRowsPerTable = 1
			}

			var err error
			sample, err = sampler.SampleTable(sampleCtx, db, tableName, colNames, &batchCfg)
			if err != nil {
				log.Printf("[Sampling] Row sampling failed for %s: %v, falling back to enum-only\n", tableName, err)
				// Don't skip the table — still attach enum values below.
			}

			// Step 3: Backfill missing enum values
			if err == nil && len(enumSets) > 0 && sample != nil {
				missing := findMissingEnumValues(sample, enumSets)
				for _, m := range missing {
					row, err := sampler.SampleRowByValue(sampleCtx, db, tableName, colNames, m.ColumnName, m.Value)
					if err == nil && row != nil {
						sample.Rows = append(sample.Rows, *row)
						sample.RowCount++
					} else if err != nil {
						log.Printf("[Sampling] Backfill failed for %s.%s=%s: %v\n", tableName, m.ColumnName, m.Value, err)
					}
				}
			}

			// Step 4: Reduce to the minimal row set that still covers every enum value.
			// No enums → keep the single row; with enums → greedy set-cover reduction.
			if sample != nil {
				sample.Rows = reduceSampleToEnumCoverage(sample.Rows, enumSets)
				sample.RowCount = len(sample.Rows)
			}
		}

		if len(enumSets) > 0 {
			if sample == nil {
				sample = &topology.TableSample{TableName: tableName}
			}
			sample.EnumColumns = enumSets
		}

		cancel()

		if sample != nil {
			sample.SampledAt = time.Now()
			table.SampleData = sample
			table.HasSampling = true
		}
	}
}

// missingEnum tracks an enum value not yet seen in sample rows
type missingEnum struct {
	ColumnName string
	Value      string
}

// findMissingEnumValues returns enum values that don't appear in any sample row.
func findMissingEnumValues(sample *topology.TableSample, enumSets []topology.EnumValueSet) []missingEnum {
	if sample == nil || len(sample.Rows) == 0 {
		// Nothing sampled yet — all enum values are missing
		var all []missingEnum
		for _, enum := range enumSets {
			for _, v := range enum.Values {
				all = append(all, missingEnum{ColumnName: enum.ColumnName, Value: v})
			}
		}
		return all
	}

	var missing []missingEnum
	for _, enum := range enumSets {
		seen := make(map[string]bool)
		for _, row := range sample.Rows {
			if v, ok := row.Values[enum.ColumnName]; ok {
				seen[v] = true
			}
		}
		for _, v := range enum.Values {
			if !seen[v] {
				missing = append(missing, missingEnum{ColumnName: enum.ColumnName, Value: v})
			}
		}
	}
	return missing
}

// reduceSampleToEnumCoverage greedily selects the smallest subset of rows that
// still covers every enum value at least once.  This trims redundant rows from
// the initial batch while preserving the information the LLM actually needs.
func reduceSampleToEnumCoverage(rows []topology.SampleRow, enumSets []topology.EnumValueSet) []topology.SampleRow {
	if len(rows) == 0 || len(enumSets) == 0 {
		return rows
	}

	// Build the universe of (column, value) pairs we need to cover.
	type pair struct{ col, val string }
	uncovered := make(map[pair]bool)
	for _, enum := range enumSets {
		for _, v := range enum.Values {
			uncovered[pair{enum.ColumnName, v}] = true
		}
	}

	// Pre-compute which pairs each row covers.
	rowPairs := make([]map[pair]bool, len(rows))
	for i, row := range rows {
		rowPairs[i] = make(map[pair]bool)
		for _, enum := range enumSets {
			if v, ok := row.Values[enum.ColumnName]; ok {
				rowPairs[i][pair{enum.ColumnName, v}] = true
			}
		}
	}

	// Greedy set-cover: repeatedly pick the row that covers the most uncovered pairs.
	selected := make([]topology.SampleRow, 0, len(rows))
	used := make(map[int]bool)
	for len(uncovered) > 0 {
		bestIdx := -1
		bestCover := 0

		for i := range rows {
			if used[i] {
				continue
			}
			cover := 0
			for p := range rowPairs[i] {
				if uncovered[p] {
					cover++
				}
			}
			if cover > bestCover {
				bestCover = cover
				bestIdx = i
			}
		}

		if bestIdx == -1 || bestCover == 0 {
			// No remaining row can help — we're done (or backfill failed)
			break
		}

		selected = append(selected, rows[bestIdx])
		used[bestIdx] = true
		for p := range rowPairs[bestIdx] {
			delete(uncovered, p)
		}
	}

	return selected
}

// isViewOrSystemTable checks if a table should be excluded from sampling
func (de *DiscoveryEngine) isViewOrSystemTable(tableName, dialect string) bool {
	lower := strings.ToLower(tableName)

	// System tables across dialects
	systemPrefixes := []string{
		"sqlite_", "pg_", "information_schema", "mysql", "sys",
	}
	for _, prefix := range systemPrefixes {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}

	return false
}

// buildTopologyLazy handles large schemas by loading metadata in batches
func (de *DiscoveryEngine) buildTopologyLazy(ctx context.Context, db *sql.DB, queries topology.MetadataQueries, tables map[string]string) error {
	const batchSize = 500

	tableNames := make([]string, 0, len(tables))
	for name := range tables {
		tableNames = append(tableNames, name)
	}

	// Load first batch only
	end := batchSize
	if end > len(tableNames) {
		end = len(tableNames)
	}

	for _, tableName := range tableNames[:end] {
		node := &topology.TableNode{
			Name:    tableName,
			Comment: tables[tableName],
		}
		de.graph.AddTable(node)
	}

	de.graph.SetLazyLoaded(end, len(tableNames))
	return nil
}

// HasSchemaChanged checks if the database schema has changed since last build
func (de *DiscoveryEngine) HasSchemaChanged(ctx context.Context, db *sql.DB, dialect string) (bool, error) {
	if db == nil || de.schemaHash == "" {
		return true, nil
	}

	queries := topology.QueriesForDialect(dialect)
	tables, err := de.fetchTables(ctx, db, queries.ListTables)
	if err != nil {
		return false, err
	}

	// Build a temporary graph to compute hash
	tempGraph := topology.NewGraph()
	for name := range tables {
		tempGraph.AddTable(&topology.TableNode{Name: name})
	}
	currentHash := tempGraph.ComputeHash()

	return currentHash != de.schemaHash, nil
}

// DiscoverResult holds the discovery result with scores
type DiscoverResult struct {
	Tables      []string
	MatchScores map[string]float64
}

// Discover finds relevant tables for a natural language query (legacy, no context).
// Use DiscoverWithContext for LLM-powered relevance assessment.
func (de *DiscoveryEngine) Discover(query string) (*DiscoverResult, error) {
	return de.DiscoverWithContext(nil, query)
}

// DiscoverWithContext finds relevant tables using LLM as the primary mechanism.
// For small schemas, sends all tables directly to the LLM.
// For large schemas, uses a two-stage LLM approach (names first, then full schemas).
// Falls back to keyword-based discovery only when LLM fails.
func (de *DiscoveryEngine) DiscoverWithContext(ctx context.Context, query string) (*DiscoverResult, error) {
	if de.graph == nil || len(de.graph.Tables) == 0 {
		return nil, fmt.Errorf("topology not built")
	}

	if ctx == nil {
		ctx = context.Background()
	}

	totalTables := len(de.graph.Tables)
	relevanceCfg := de.cfg.Discovery.Relevance

	// === BYPASS: Small schemas or disabled ===
	if !relevanceCfg.Enabled || totalTables < relevanceCfg.BypassThreshold || de.relevanceAssessor == nil {
		allTables := make([]string, 0, totalTables)
		allScores := make(map[string]float64)
		for name := range de.graph.Tables {
			allTables = append(allTables, name)
			allScores[name] = 0.1
		}
		if de.cfg.Discovery.ExpandForeignKeys {
			allTables = de.expandFKs(allTables)
		}
		return &DiscoverResult{
			Tables:      allTables,
			MatchScores: allScores,
		}, nil
	}

	// Collect all table nodes
	var allNodes []*topology.TableNode
	for _, node := range de.graph.Tables {
		allNodes = append(allNodes, node)
	}

	// === PRIMARY: LLM-driven discovery ===
	var relevanceResult *RelevanceResult
	var err error

	if totalTables <= relevanceCfg.MaxTablesPerCall {
		// Small schema: send all tables to LLM directly
		relevanceResult, err = de.relevanceAssessor.Assess(ctx, de.schemaHash, query, allNodes)
	} else {
		// Large schema: two-stage LLM (names first, then full schemas)
		relevanceResult, err = de.relevanceAssessor.AssessWithTwoStage(ctx, de.schemaHash, query, allNodes)
	}

	if err == nil && len(relevanceResult.Tables) > 0 {
		// Build scores from LLM results
		finalScores := make(map[string]float64)
		for _, name := range relevanceResult.Tables {
			finalScores[name] = 1.0
			if relevanceResult.Confidence > 0 {
				finalScores[name] = relevanceResult.Confidence
			}
		}

		// NOTE: We do NOT expand foreign keys for LLM results.
		// The LLM already understands relationships and will explicitly
		// include related tables when they are needed for the query.
		// FK expansion is only applied to keyword fallback results.
		return &DiscoverResult{
			Tables:      relevanceResult.Tables,
			MatchScores: finalScores,
		}, nil
	}

	// === FALLBACK: Keyword-based discovery ===
	log.Printf("[Discovery] LLM discovery failed (%v), falling back to keyword-based discovery\n", err)
	return de.discoverWithKeywords(query)
}

// discoverWithKeywords performs traditional keyword-based discovery.
// Used as fallback when LLM-driven discovery fails.
func (de *DiscoveryEngine) discoverWithKeywords(query string) (*DiscoverResult, error) {
	originalTerms := tokenize(query)
	if len(originalTerms) == 0 {
		return nil, fmt.Errorf("query contains no searchable terms")
	}
	expandedTerms := de.expandTerms(originalTerms)

	candidates := make(map[string]float64)
	for tableName, table := range de.graph.Tables {
		score := de.scoreTable(tableName, table, originalTerms, expandedTerms)
		if score >= de.cfg.Discovery.FuzzyMatchThreshold {
			candidates[tableName] = score
		}
	}

	if len(candidates) == 0 {
		var tableNames []string
		for name := range de.graph.Tables {
			tableNames = append(tableNames, name)
		}
		var suggestion string
		if len(tableNames) <= 10 {
			suggestion = fmt.Sprintf("Available tables: %v", tableNames)
		} else {
			suggestion = fmt.Sprintf("Database has %d tables. Try using specific table names from your schema.", len(tableNames))
		}
		return nil, fmt.Errorf("no tables matched the query terms '%s': %s. %s",
			strings.Join(originalTerms, ", "),
			"the query may be unrelated to the database schema or too vague",
			suggestion)
	}

	// Sort candidates by score
	var keywordResults []string
	for len(keywordResults) < de.cfg.Discovery.MaxCandidateTables && len(candidates) > 0 {
		bestTable := ""
		bestScore := -1.0
		for name, score := range candidates {
			if score > bestScore {
				bestScore = score
				bestTable = name
			}
		}
		if bestTable != "" {
			keywordResults = append(keywordResults, bestTable)
			delete(candidates, bestTable)
		}
	}

	matchScores := make(map[string]float64)
	for _, name := range keywordResults {
		if table, ok := de.graph.GetTable(name); ok {
			matchScores[name] = de.scoreTable(name, table, originalTerms, expandedTerms)
		}
	}

	if de.cfg.Discovery.ExpandForeignKeys {
		keywordResults = de.expandFKs(keywordResults)
	}

	return &DiscoverResult{
		Tables:      keywordResults,
		MatchScores: matchScores,
	}, nil
}

// expandTerms adds informal terminology synonyms to the search terms
func (de *DiscoveryEngine) expandTerms(terms []string) []string {
	expanded := make([]string, len(terms))
	copy(expanded, terms)

	seen := make(map[string]bool)
	for _, term := range terms {
		seen[term] = true
	}

	for _, term := range terms {
		if synonyms, ok := de.terminology[term]; ok {
			for _, syn := range synonyms {
				if !seen[syn] {
					expanded = append(expanded, syn)
					seen[syn] = true
				}
			}
		}
	}

	return expanded
}

// GetSampleContext returns formatted sample data context for the given tables
func (de *DiscoveryEngine) GetSampleContext(tableNames []string) string {
	if de.graph == nil || de.formatter == nil {
		return ""
	}

	samples := make(map[string]*topology.TableSample)
	for _, name := range tableNames {
		if table, ok := de.graph.GetTable(name); ok && table.SampleData != nil {
			samples[name] = table.SampleData
		}
	}

	if len(samples) == 0 {
		return ""
	}

	// Apply priority fallback if needed
	samples = de.formatter.ApplyPriorityFallback(samples, 0)

	var parts []string
	for tableName, sample := range samples {
		ctx := de.formatter.FormatTableContext(sample)
		if ctx != "" {
			parts = append(parts, fmt.Sprintf("## Table: %s\n%s", tableName, ctx))
		}
	}

	if len(parts) == 0 {
		return ""
	}

	return strings.Join(parts, "\n\n")
}

// GetTableSchema returns a DDL string for a table
func (de *DiscoveryEngine) GetTableSchema(tableName string) string {
	table, ok := de.graph.GetTable(tableName)
	if !ok {
		return ""
	}

	var cols []prompt.ColumnInfo
	for _, col := range table.Columns {
		cols = append(cols, prompt.ColumnInfo{
			Name:         col.Name,
			DataType:     col.DataType,
			IsNullable:   col.IsNullable,
			IsPrimaryKey: col.IsPrimaryKey,
		})
	}

	return prompt.BuildSchemaDDL(tableName, cols)
}

func (de *DiscoveryEngine) fetchTables(ctx context.Context, db *sql.DB, query string) (map[string]string, error) {
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tables := make(map[string]string)
	for rows.Next() {
		var name, comment sql.NullString
		if err := rows.Scan(&name, &comment); err != nil {
			continue
		}
		commentText := ""
		if comment.Valid {
			commentText = comment.String
		}
		tables[name.String] = commentText
	}

	return tables, rows.Err()
}

func (de *DiscoveryEngine) fetchColumns(ctx context.Context, db *sql.DB, query string) (map[string][]topology.ColumnNode, error) {
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	columns := make(map[string][]topology.ColumnNode)
	for rows.Next() {
		var tableName, colName, dataType string
		var comment sql.NullString
		var isNullable, isPrimaryKey bool

		if err := rows.Scan(&tableName, &colName, &dataType, &comment, &isNullable, &isPrimaryKey); err != nil {
			// Try alternative scan for drivers that return integers
			var nullableInt, pkInt int
			if err := rows.Scan(&tableName, &colName, &dataType, &comment, &nullableInt, &pkInt); err != nil {
				continue
			}
			isNullable = nullableInt != 0
			isPrimaryKey = pkInt != 0
		}

		commentText := ""
		if comment.Valid {
			commentText = comment.String
		}

		columns[tableName] = append(columns[tableName], topology.ColumnNode{
			Name:         colName,
			DataType:     dataType,
			Comment:      commentText,
			IsNullable:   isNullable,
			IsPrimaryKey: isPrimaryKey,
		})
	}

	return columns, rows.Err()
}

func (de *DiscoveryEngine) fetchForeignKeys(ctx context.Context, db *sql.DB, query string) (map[string][]topology.ForeignKey, error) {
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	foreignKeys := make(map[string][]topology.ForeignKey)
	for rows.Next() {
		var tableName, colName, refTable, refCol string
		if err := rows.Scan(&tableName, &colName, &refTable, &refCol); err != nil {
			continue
		}

		foreignKeys[tableName] = append(foreignKeys[tableName], topology.ForeignKey{
			ColumnName:    colName,
			RefTableName:  refTable,
			RefColumnName: refCol,
		})
	}

	return foreignKeys, rows.Err()
}

func (de *DiscoveryEngine) scoreTable(tableName string, table *topology.TableNode, originalTerms []string, expandedTerms []string) float64 {
	var score float64

	nameLower := strings.ToLower(tableName)
	commentLower := strings.ToLower(table.Comment)

	for _, term := range expandedTerms {
		term = strings.ToLower(term)

		// Exact match on table name
		if nameLower == term {
			score += 1.0
			continue
		}

		// Table name contains term or vice versa
		if strings.Contains(nameLower, term) || strings.Contains(term, nameLower) {
			score += 0.7
			continue
		}

		// Prefix match
		if strings.HasPrefix(nameLower, term) || strings.HasPrefix(term, nameLower) {
			score += 0.5
			continue
		}

		// Comment contains term
		if strings.Contains(commentLower, term) {
			score += 0.4
		}

		// Column name matches
		for _, col := range table.Columns {
			colName := strings.ToLower(col.Name)
			colComment := strings.ToLower(col.Comment)
			if colName == term || strings.Contains(colName, term) {
				score += 0.3
				break
			}
			if strings.Contains(colComment, term) {
				score += 0.2
				break
			}
		}
	}

	// Return score normalized by number of non-stop-word terms
	// This prevents dilution by irrelevant words like "please", "how", "many"
	return score
}

func (de *DiscoveryEngine) expandFKs(tables []string) []string {
	seen := make(map[string]bool)
	var result []string

	for _, name := range tables {
		if !seen[name] {
			result = append(result, name)
			seen[name] = true
		}

		if table, ok := de.graph.GetTable(name); ok {
			for _, fk := range table.ForeignKeys {
				if !seen[fk.RefTableName] {
					result = append(result, fk.RefTableName)
					seen[fk.RefTableName] = true
				}
			}
			for _, ik := range table.IncomingKeys {
				if !seen[ik.RefTableName] {
					result = append(result, ik.RefTableName)
					seen[ik.RefTableName] = true
				}
			}
		}
	}

	return result
}

// commonStopWords are words that don't help table discovery
var commonStopWords = map[string]bool{
	"please": true, "count": true, "how": true, "many": true, "much": true,
	"have": true, "has": true, "had": true, "the": true, "and": true,
	"for": true, "are": true, "is": true, "was": true, "were": true,
	"what": true, "which": true, "who": true, "when": true, "where": true,
	"why": true, "can": true, "you": true, "show": true, "me": true,
	"give": true, "list": true, "all": true, "some": true, "any": true,
	"there": true, "their": true, "them": true, "they": true, "this": true,
	"that": true, "these": true, "those": true, "with": true, "from": true,
	"about": true, "into": true, "through": true, "during": true, "before": true,
	"after": true, "above": true, "below": true, "between": true, "among": true,
}

func tokenize(query string) []string {
	var terms []string
	for _, term := range strings.Fields(query) {
		term = strings.TrimFunc(term, func(r rune) bool {
			return !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9'))
		})
		if len(term) > 2 && !commonStopWords[strings.ToLower(term)] {
			terms = append(terms, strings.ToLower(term))
		}
	}
	return terms
}
