package model

import (
	"testing"
	"time"
)

// ========== Entity Tests ==========

func TestConnectionProfile(t *testing.T) {
	profile := ConnectionProfile{
		ID:           "conn-1",
		Name:         "Test Connection",
		DbType:       "mysql",
		Host:         "localhost",
		Port:         3306,
		DatabaseName: "testdb",
		Username:     "user",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if profile.ID != "conn-1" {
		t.Errorf("Expected ID 'conn-1', got %q", profile.ID)
	}
	if profile.Port != 3306 {
		t.Errorf("Expected Port 3306, got %d", profile.Port)
	}
}

func TestQuerySession(t *testing.T) {
	session := QuerySession{
		ID:              "session-1",
		ConnectionID:    "conn-1",
		NaturalLanguage: "show me sales",
		GeneratedSQL:    "SELECT * FROM sales",
		Status:          "success",
		ExecutionTimeMs: 150,
		RowCount:        42,
		CreatedAt:       time.Now(),
	}

	if session.Status != "success" {
		t.Errorf("Expected status 'success', got %q", session.Status)
	}
	if session.RowCount != 42 {
		t.Errorf("Expected RowCount 42, got %d", session.RowCount)
	}
}

func TestDashboard(t *testing.T) {
	dashboard := Dashboard{
		ID:          "dash-1",
		Name:        "Sales Dashboard",
		Description: "Main sales metrics",
		LayoutJSON:  `{"layout": "grid"}`,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if dashboard.Name != "Sales Dashboard" {
		t.Errorf("Expected name 'Sales Dashboard', got %q", dashboard.Name)
	}
}

func TestDashboardWidget(t *testing.T) {
	widget := DashboardWidget{
		ID:             "widget-1",
		DashboardID:    "dash-1",
		QuerySessionID: "session-1",
		WidgetType:     "chart",
		Title:          "Revenue Chart",
		ConfigJSON:     `{"type": "bar"}`,
		PositionJSON:   `{"x": 0, "y": 0}`,
	}

	if widget.WidgetType != "chart" {
		t.Errorf("Expected WidgetType 'chart', got %q", widget.WidgetType)
	}
}

func TestBusinessMetric(t *testing.T) {
	metric := BusinessMetric{
		ID:          "metric-1",
		Name:        "Total Revenue",
		Description: "Sum of all revenue",
		Formula:     "SUM(revenue)",
		ConnectionID: "conn-1",
		CreatedAt:   time.Now(),
	}

	if metric.Formula != "SUM(revenue)" {
		t.Errorf("Expected formula 'SUM(revenue)', got %q", metric.Formula)
	}
}

func TestFieldAlias(t *testing.T) {
	alias := FieldAlias{
		ID:           "alias-1",
		ConnectionID: "conn-1",
		TableName:    "orders",
		ColumnName:   "created_at",
		Alias:        "Order Date",
		Description:  "When the order was placed",
	}

	if alias.Alias != "Order Date" {
		t.Errorf("Expected alias 'Order Date', got %q", alias.Alias)
	}
}

func TestAuditLog(t *testing.T) {
	log := AuditLog{
		ID:             "audit-1",
		QuerySessionID: "session-1",
		EventType:      "sql_generated",
		DetailsJSON:    `{"sql": "SELECT 1"}`,
		CreatedAt:      time.Now(),
	}

	if log.EventType != "sql_generated" {
		t.Errorf("Expected EventType 'sql_generated', got %q", log.EventType)
	}
}

func TestKnowledgeDocument(t *testing.T) {
	doc := KnowledgeDocument{
		ID:         "doc-1",
		Filename:   "rules.pdf",
		Content:    "Business rules content",
		ChunkCount: 5,
		CreatedAt:  time.Now(),
	}

	if doc.ChunkCount != 5 {
		t.Errorf("Expected ChunkCount 5, got %d", doc.ChunkCount)
	}
}

func TestDocumentChunk(t *testing.T) {
	chunk := DocumentChunk{
		ID:         "chunk-1",
		DocumentID: "doc-1",
		ChunkText:  "This is a chunk of text",
		Keywords:   "sales,revenue",
	}

	if chunk.DocumentID != "doc-1" {
		t.Errorf("Expected DocumentID 'doc-1', got %q", chunk.DocumentID)
	}
}

func TestSchemaCache(t *testing.T) {
	cache := SchemaCache{
		ID:           "schema-1",
		ConnectionID: "conn-1",
		TableName:    "users",
		ColumnName:   "email",
		DataType:     "varchar",
		Comment:      "User email address",
		SampleValues: "user1@example.com,user2@example.com",
		Keywords:     "email,contact",
	}

	if cache.DataType != "varchar" {
		t.Errorf("Expected DataType 'varchar', got %q", cache.DataType)
	}
}

func TestAppConfig(t *testing.T) {
	config := AppConfig{
		Key:       "theme",
		Value:     "dark",
		UpdatedAt: time.Now(),
	}

	if config.Value != "dark" {
		t.Errorf("Expected Value 'dark', got %q", config.Value)
	}
}

func TestQueryContext(t *testing.T) {
	ctx := QueryContext{
		ConnectionID:    "conn-1",
		NaturalLanguage: "show me top customers",
		Dialect:         "mysql",
		SchemaContext:   []SchemaCache{{TableName: "customers"}},
		BusinessMetrics: []BusinessMetric{{Name: "Total Revenue"}},
		FieldAliases:    []FieldAlias{{Alias: "Customer Name"}},
		KnowledgeChunks: []DocumentChunk{{ChunkText: "Top customers are..."}},
	}

	if ctx.Dialect != "mysql" {
		t.Errorf("Expected Dialect 'mysql', got %q", ctx.Dialect)
	}
}

func TestSQLAuditResult(t *testing.T) {
	result := SQLAuditResult{
		Passed:         true,
		BlockedReason:  "",
		RiskLevel:      "low",
		DetectedIssues: []string{},
	}

	if !result.Passed {
		t.Error("Expected Passed to be true")
	}

	// Edge case: blocked result
	blocked := SQLAuditResult{
		Passed:         false,
		BlockedReason:  "DROP detected",
		RiskLevel:      "high",
		DetectedIssues: []string{"DROP statement"},
	}
	if blocked.Passed {
		t.Error("Expected Passed to be false")
	}
}

func TestQueryResult(t *testing.T) {
	result := QueryResult{
		Columns:    []string{"id", "name"},
		Rows:       [][]interface{}{{1, "Alice"}, {2, "Bob"}},
		RowCount:   2,
		DurationMs: 100,
	}

	if result.RowCount != 2 {
		t.Errorf("Expected RowCount 2, got %d", result.RowCount)
	}
	if len(result.Columns) != 2 {
		t.Errorf("Expected 2 columns, got %d", len(result.Columns))
	}

	// Edge case: empty result
	empty := QueryResult{
		Columns:    []string{},
		Rows:       [][]interface{}{},
		RowCount:   0,
		DurationMs: 0,
	}
	if empty.RowCount != 0 {
		t.Errorf("Expected RowCount 0, got %d", empty.RowCount)
	}

	// Edge case: large result
	large := QueryResult{
		Columns:    []string{"id"},
		Rows:       make([][]interface{}, 10000),
		RowCount:   10000,
		DurationMs: 5000,
	}
	if large.RowCount != 10000 {
		t.Errorf("Expected RowCount 10000, got %d", large.RowCount)
	}
}

// ========== DTO Tests ==========

func TestConnectionProfileDTO(t *testing.T) {
	dto := ConnectionProfileDTO{
		ID:           "conn-1",
		Name:         "Test",
		DbType:       "postgres",
		Host:         "localhost",
		Port:         5432,
		DatabaseName: "mydb",
		Username:     "admin",
		Password:     "secret",
	}

	if dto.Password != "secret" {
		t.Errorf("Expected Password 'secret', got %q", dto.Password)
	}

	// Edge case: empty DTO
	empty := ConnectionProfileDTO{}
	if empty.ID != "" {
		t.Error("Expected empty ID")
	}
}

func TestQueryRequestDTO(t *testing.T) {
	dto := QueryRequestDTO{
		ConnectionID:      "conn-1",
		NaturalLanguage:   "show sales",
		VisualizationType: "bar",
	}

	if dto.VisualizationType != "bar" {
		t.Errorf("Expected VisualizationType 'bar', got %q", dto.VisualizationType)
	}
}

func TestQueryResultDTO(t *testing.T) {
	dto := QueryResultDTO{
		SessionID:       "sess-1",
		SQL:             "SELECT 1",
		Status:          "success",
		Columns:         []string{"col1"},
		Rows:            [][]interface{}{{1}},
		ExecutionTimeMs: 50,
	}

	if dto.Status != "success" {
		t.Errorf("Expected Status 'success', got %q", dto.Status)
	}
}

func TestErrorDTO(t *testing.T) {
	dto := ErrorDTO{
		Code:    404,
		Message: "Not found",
		Detail:  "Resource does not exist",
	}

	if dto.Code != 404 {
		t.Errorf("Expected Code 404, got %d", dto.Code)
	}

	// Edge case: minimal error
	minimal := ErrorDTO{Code: 500, Message: "Error"}
	if minimal.Detail != "" {
		t.Errorf("Expected empty Detail, got %q", minimal.Detail)
	}
}

func TestDashboardDTO(t *testing.T) {
	dto := DashboardDTO{
		ID:          "dash-1",
		Name:        "Sales",
		Description: "Sales metrics",
		Layout:      []LayoutItem{{I: "widget-1", X: 0, Y: 0, W: 6, H: 4}},
		Widgets:     []WidgetDTO{{ID: "w1", Title: "Chart"}},
	}

	if len(dto.Layout) != 1 {
		t.Errorf("Expected 1 layout item, got %d", len(dto.Layout))
	}
}

func TestLayoutItem(t *testing.T) {
	item := LayoutItem{I: "w1", X: 0, Y: 0, W: 6, H: 4}
	if item.W != 6 {
		t.Errorf("Expected W 6, got %d", item.W)
	}
}

func TestPosition(t *testing.T) {
	pos := Position{X: 1, Y: 2, W: 3, H: 4}
	if pos.X != 1 {
		t.Errorf("Expected X 1, got %d", pos.X)
	}
}

func TestWidgetDTO(t *testing.T) {
	widget := WidgetDTO{
		ID:             "w1",
		QuerySessionID: "sess-1",
		WidgetType:     "chart",
		Title:          "Revenue",
		Config:         map[string]interface{}{"type": "bar"},
		Position:       Position{X: 0, Y: 0, W: 6, H: 4},
	}

	if widget.Title != "Revenue" {
		t.Errorf("Expected Title 'Revenue', got %q", widget.Title)
	}
}

func TestBusinessMetricDTO(t *testing.T) {
	dto := BusinessMetricDTO{
		ID:          "m1",
		Name:        "Revenue",
		Description: "Total revenue",
		Formula:     "SUM(amount)",
		ConnectionID: "conn-1",
	}

	if dto.Formula != "SUM(amount)" {
		t.Errorf("Expected Formula 'SUM(amount)', got %q", dto.Formula)
	}
}

func TestFieldAliasDTO(t *testing.T) {
	dto := FieldAliasDTO{
		ID:           "a1",
		ConnectionID: "conn-1",
		TableName:    "orders",
		ColumnName:   "created_at",
		Alias:        "Order Date",
		Description:  "Order creation date",
	}

	if dto.Alias != "Order Date" {
		t.Errorf("Expected Alias 'Order Date', got %q", dto.Alias)
	}
}

func TestSystemStatusDTO(t *testing.T) {
	dto := SystemStatusDTO{
		Version:           "1.0.0",
		LLMConnected:      true,
		StorageUsedBytes:  1024,
		StorageQuotaBytes: 1073741824,
		Platform:          "linux/amd64",
	}

	if !dto.LLMConnected {
		t.Error("Expected LLMConnected to be true")
	}
}

func TestConnectionTestResult(t *testing.T) {
	result := ConnectionTestResult{
		Success:   true,
		Message:   "Connected",
		LatencyMs: 25,
	}

	if result.LatencyMs != 25 {
		t.Errorf("Expected LatencyMs 25, got %d", result.LatencyMs)
	}

	// Edge case: failed connection
	failed := ConnectionTestResult{
		Success:   false,
		Message:   "Connection refused",
		LatencyMs: 0,
	}
	if failed.Success {
		t.Error("Expected Success to be false")
	}
}

func TestExportResultDTO(t *testing.T) {
	dto := ExportResultDTO{
		FilePath:      "/tmp/export.pdf",
		FileSizeBytes: 10240,
	}

	if dto.FileSizeBytes != 10240 {
		t.Errorf("Expected FileSizeBytes 10240, got %d", dto.FileSizeBytes)
	}
}

func TestQuerySessionSummaryDTO(t *testing.T) {
	dto := QuerySessionSummaryDTO{
		ID:              "sess-1",
		NaturalLanguage: "show sales",
		Status:          "success",
		CreatedAt:       time.Now(),
	}

	if dto.Status != "success" {
		t.Errorf("Expected Status 'success', got %q", dto.Status)
	}
}

func TestDashboardSummaryDTO(t *testing.T) {
	dto := DashboardSummaryDTO{
		ID:          "dash-1",
		Name:        "Sales",
		Description: "Sales Dashboard",
		UpdatedAt:   time.Now(),
	}

	if dto.Name != "Sales" {
		t.Errorf("Expected Name 'Sales', got %q", dto.Name)
	}
}

func TestKnowledgeDocumentDTO(t *testing.T) {
	dto := KnowledgeDocumentDTO{
		ID:         "doc-1",
		Filename:   "rules.pdf",
		ChunkCount: 10,
	}

	if dto.ChunkCount != 10 {
		t.Errorf("Expected ChunkCount 10, got %d", dto.ChunkCount)
	}
}

func TestKnowledgeDocumentSummaryDTO(t *testing.T) {
	dto := KnowledgeDocumentSummaryDTO{
		ID:        "doc-1",
		Filename:  "rules.pdf",
		CreatedAt: time.Now(),
	}

	if dto.Filename != "rules.pdf" {
		t.Errorf("Expected Filename 'rules.pdf', got %q", dto.Filename)
	}
}

// ========== Error Tests ==========

func TestAppError_Error(t *testing.T) {
	err := NewError(404, "Not found", "Resource missing")
	expected := "[404] Not found: Resource missing"
	if err.Error() != expected {
		t.Errorf("Expected error string %q, got %q", expected, err.Error())
	}
}

func TestAppError_ToDTO(t *testing.T) {
	appErr := NewError(500, "Server error", "Database timeout")
	dto := appErr.ToDTO()

	if dto.Code != 500 {
		t.Errorf("Expected Code 500, got %d", dto.Code)
	}
	if dto.Message != "Server error" {
		t.Errorf("Expected Message 'Server error', got %q", dto.Message)
	}
	if dto.Detail != "Database timeout" {
		t.Errorf("Expected Detail 'Database timeout', got %q", dto.Detail)
	}
}

func TestNewError(t *testing.T) {
	err := NewError(400, "Bad request", "Invalid input")
	if err.Code != 400 {
		t.Errorf("Expected Code 400, got %d", err.Code)
	}
	if err.Message != "Bad request" {
		t.Errorf("Expected Message 'Bad request', got %q", err.Message)
	}
}

func TestCommonErrors(t *testing.T) {
	// Test ErrLLMUnavailable
	if ErrLLMUnavailable.Code != ErrCodeServiceUnavailable {
		t.Errorf("Expected ErrLLMUnavailable code %d, got %d", ErrCodeServiceUnavailable, ErrLLMUnavailable.Code)
	}

	// Test ErrSafetyBlocked
	if ErrSafetyBlocked.Code != ErrCodeForbidden {
		t.Errorf("Expected ErrSafetyBlocked code %d, got %d", ErrCodeForbidden, ErrSafetyBlocked.Code)
	}

	// Test ErrConnectionLost
	if ErrConnectionLost.Code != ErrCodeBadGateway {
		t.Errorf("Expected ErrConnectionLost code %d, got %d", ErrCodeBadGateway, ErrConnectionLost.Code)
	}

	// Test ErrSchemaMismatch
	if ErrSchemaMismatch.Code != ErrCodeBadRequest {
		t.Errorf("Expected ErrSchemaMismatch code %d, got %d", ErrCodeBadRequest, ErrSchemaMismatch.Code)
	}

	// Test ErrNotFound
	if ErrNotFound.Code != ErrCodeNotFound {
		t.Errorf("Expected ErrNotFound code %d, got %d", ErrCodeNotFound, ErrNotFound.Code)
	}

	// Verify all errors have non-empty messages
	for name, err := range map[string]*AppError{
		"ErrLLMUnavailable":   ErrLLMUnavailable,
		"ErrSafetyBlocked":    ErrSafetyBlocked,
		"ErrConnectionLost":   ErrConnectionLost,
		"ErrSchemaMismatch":   ErrSchemaMismatch,
		"ErrNotFound":         ErrNotFound,
	} {
		if err.Message == "" {
			t.Errorf("Expected non-empty message for %s", name)
		}
	}
}

func TestErrorCodes(t *testing.T) {
	codes := map[string]int{
		"ErrCodeBadRequest":           ErrCodeBadRequest,
		"ErrCodeUnauthorized":         ErrCodeUnauthorized,
		"ErrCodeForbidden":            ErrCodeForbidden,
		"ErrCodeNotFound":             ErrCodeNotFound,
		"ErrCodeBadGateway":           ErrCodeBadGateway,
		"ErrCodeServiceUnavailable":   ErrCodeServiceUnavailable,
	}

	for name, code := range codes {
		if code == 0 {
			t.Errorf("Expected non-zero code for %s", name)
		}
	}

	// Verify standard HTTP status codes
	if ErrCodeBadRequest != 400 {
		t.Errorf("Expected ErrCodeBadRequest = 400, got %d", ErrCodeBadRequest)
	}
	if ErrCodeNotFound != 404 {
		t.Errorf("Expected ErrCodeNotFound = 404, got %d", ErrCodeNotFound)
	}
	if ErrCodeServiceUnavailable != 503 {
		t.Errorf("Expected ErrCodeServiceUnavailable = 503, got %d", ErrCodeServiceUnavailable)
	}
}

// Benchmark tests
func BenchmarkAppError_Error(b *testing.B) {
	err := NewError(500, "Error", "Detail")
	for i := 0; i < b.N; i++ {
		_ = err.Error()
	}
}

func BenchmarkAppError_ToDTO(b *testing.B) {
	err := NewError(500, "Error", "Detail")
	for i := 0; i < b.N; i++ {
		_ = err.ToDTO()
	}
}

func BenchmarkNewError(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = NewError(400, "Bad request", "Invalid")
	}
}
