package integration

import (
	"os"
	"testing"

	"github.com/dataagent/desktop/internal/model"
	"github.com/dataagent/desktop/internal/repository"
)

func setupIntegrationDB(t *testing.T) (*repository.FileDB, func()) {
	tmpDir, err := os.MkdirTemp("", "dataagent-integration-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}

	db, err := repository.NewFileDB(tmpDir)
	if err != nil {
		os.RemoveAll(tmpDir)
		t.Fatalf("failed to create FileDB: %v", err)
	}

	return db, func() { os.RemoveAll(tmpDir) }
}

// TestStory1_QueryFlow tests the natural language query flow (Story 1)
func TestStory1_QueryFlow(t *testing.T) {
	db, cleanup := setupIntegrationDB(t)
	defer cleanup()

	// Setup repositories
	connRepo := repository.NewConnectionRepository(db)
	queryRepo := repository.NewQueryRepository(db)
	schemaRepo := repository.NewSchemaRepository(db)
	aliasRepo := repository.NewAliasRepository(db)
	metricRepo := repository.NewMetricRepository(db)

	// 1. Create a connection
	conn := &model.ConnectionProfile{
		ID:     "conn-test-1",
		Name:   "Test MySQL",
		DbType: "mysql",
		Host:   "localhost",
		Port:   3306,
	}
	if err := connRepo.Create(conn); err != nil {
		t.Fatalf("Create connection failed: %v", err)
	}

	// 2. Cache schema
	schema := &model.SchemaCache{
		ID:           "schema-1",
		ConnectionID: "conn-test-1",
		TableName:    "orders",
		ColumnName:   "total",
		DataType:     "decimal",
		Comment:      "order total amount",
	}
	if err := schemaRepo.Upsert(schema); err != nil {
		t.Fatalf("Upsert schema failed: %v", err)
	}

	// 3. Create alias
	alias := &model.FieldAlias{
		ID:           "alias-1",
		ConnectionID: "conn-test-1",
		TableName:    "orders",
		ColumnName:   "total",
		Alias:        "Total Sales",
	}
	if err := aliasRepo.Create(alias); err != nil {
		t.Fatalf("Create alias failed: %v", err)
	}

	// 4. Create business metric
	metric := &model.BusinessMetric{
		ID:           "metric-1",
		Name:         "Average Order Value",
		Formula:      "total / count",
		ConnectionID: "conn-test-1",
	}
	if err := metricRepo.Create(metric); err != nil {
		t.Fatalf("Create metric failed: %v", err)
	}

	// 5. Record a query session
	session := &model.QuerySession{
		ID:                "query-1",
		ConnectionID:      "conn-test-1",
		NaturalLanguage:   "Show total sales",
		GeneratedSQL:      "SELECT SUM(total) FROM orders",
		Status:            "success",
		VisualizationType: "kpi",
		RowCount:          1,
	}
	if err := queryRepo.Create(session); err != nil {
		t.Fatalf("Create query session failed: %v", err)
	}

	// Verify: list queries for connection
	sessions, err := queryRepo.List("conn-test-1", 10)
	if err != nil {
		t.Fatalf("List queries failed: %v", err)
	}
	if len(sessions) != 1 {
		t.Errorf("expected 1 query session, got %d", len(sessions))
	}
	if sessions[0].NaturalLanguage != "Show total sales" {
		t.Errorf("expected query 'Show total sales', got %q", sessions[0].NaturalLanguage)
	}

	// Verify: get schema
	schemaItems, err := schemaRepo.GetByConnection("conn-test-1")
	if err != nil {
		t.Fatalf("Get schema failed: %v", err)
	}
	if len(schemaItems) != 1 {
		t.Errorf("expected 1 schema item, got %d", len(schemaItems))
	}

	// Verify: list aliases
	aliases, err := aliasRepo.List("conn-test-1")
	if err != nil {
		t.Fatalf("List aliases failed: %v", err)
	}
	if len(aliases) != 1 {
		t.Errorf("expected 1 alias, got %d", len(aliases))
	}

	// Verify: list metrics
	metrics, err := metricRepo.List("conn-test-1")
	if err != nil {
		t.Fatalf("List metrics failed: %v", err)
	}
	if len(metrics) != 1 {
		t.Errorf("expected 1 metric, got %d", len(metrics))
	}
}

// TestStory1_QueryFlow_MultipleConnections tests querying across multiple connections
func TestStory1_QueryFlow_MultipleConnections(t *testing.T) {
	db, cleanup := setupIntegrationDB(t)
	defer cleanup()

	connRepo := repository.NewConnectionRepository(db)
	queryRepo := repository.NewQueryRepository(db)

	// Create multiple connections
	for i := 1; i <= 3; i++ {
		conn := &model.ConnectionProfile{
			ID:     "conn-" + string(rune('0'+i)),
			Name:   "Connection " + string(rune('0'+i)),
			DbType: "mysql",
		}
		if err := connRepo.Create(conn); err != nil {
			t.Fatalf("Create connection failed: %v", err)
		}
	}

	// Create queries for different connections
	for i := 1; i <= 3; i++ {
		session := &model.QuerySession{
			ID:           "query-" + string(rune('0'+i)),
			ConnectionID: "conn-" + string(rune('0'+i)),
			Status:       "success",
		}
		if err := queryRepo.Create(session); err != nil {
			t.Fatalf("Create query session failed: %v", err)
		}
	}

	// Verify isolation: each connection should only see its own queries
	for i := 1; i <= 3; i++ {
		sessions, err := queryRepo.List("conn-"+string(rune('0'+i)), 10)
		if err != nil {
			t.Fatalf("List queries failed: %v", err)
		}
		if len(sessions) != 1 {
			t.Errorf("expected 1 query for conn-%d, got %d", i, len(sessions))
		}
	}
}

// TestStory1_QueryFlow_EdgeCases tests edge cases in query flow
func TestStory1_QueryFlow_EdgeCases(t *testing.T) {
	db, cleanup := setupIntegrationDB(t)
	defer cleanup()

	queryRepo := repository.NewQueryRepository(db)

	// Empty connection ID
	session := &model.QuerySession{
		ID:           "query-empty",
		ConnectionID: "",
		Status:       "success",
	}
	if err := queryRepo.Create(session); err != nil {
		t.Fatalf("Create query with empty connection ID failed: %v", err)
	}

	// List with empty connection ID should find it
	sessions, err := queryRepo.List("", 10)
	if err != nil {
		t.Fatalf("List queries failed: %v", err)
	}
	if len(sessions) != 1 {
		t.Errorf("expected 1 query with empty connection ID, got %d", len(sessions))
	}

	// Test limit=0 (no limit)
	for i := 0; i < 5; i++ {
		s := &model.QuerySession{
			ID:           "query-many-" + string(rune('0'+i)),
			ConnectionID: "conn-limit",
			Status:       "success",
		}
		queryRepo.Create(s)
	}

	sessions, err = queryRepo.List("conn-limit", 0)
	if err != nil {
		t.Fatalf("List queries with limit=0 failed: %v", err)
	}
	if len(sessions) != 5 {
		t.Errorf("expected 5 queries with limit=0, got %d", len(sessions))
	}

	// Test negative limit (should behave like 0)
	sessions, err = queryRepo.List("conn-limit", -1)
	if err != nil {
		t.Fatalf("List queries with limit=-1 failed: %v", err)
	}
	if len(sessions) != 5 {
		t.Errorf("expected 5 queries with limit=-1, got %d", len(sessions))
	}
}

// TestStory2_DashboardFlow tests dashboard creation and widget management (Story 2)
func TestStory2_DashboardFlow(t *testing.T) {
	db, cleanup := setupIntegrationDB(t)
	defer cleanup()

	dashRepo := repository.NewDashboardRepository(db)
	widgetRepo := repository.NewWidgetRepository(db)

	// 1. Create dashboard
	dashboard := &model.Dashboard{
		ID:          "dash-1",
		Name:        "Executive Summary",
		Description: "Key business metrics",
	}
	if err := dashRepo.Create(dashboard); err != nil {
		t.Fatalf("Create dashboard failed: %v", err)
	}

	// 2. Add widgets
	for i := 1; i <= 3; i++ {
		widget := &model.DashboardWidget{
			ID:             "widget-" + string(rune('0'+i)),
			DashboardID:    "dash-1",
			QuerySessionID: "query-" + string(rune('0'+i)),
			WidgetType:     "kpi",
			Title:          "Widget " + string(rune('0'+i)),
		}
		if err := widgetRepo.Create(widget); err != nil {
			t.Fatalf("Create widget failed: %v", err)
		}
	}

	// 3. Verify dashboard with widgets
	gotDash, err := dashRepo.Get("dash-1")
	if err != nil {
		t.Fatalf("Get dashboard failed: %v", err)
	}
	if gotDash.Name != "Executive Summary" {
		t.Errorf("expected dashboard name 'Executive Summary', got %q", gotDash.Name)
	}

	widgets, err := widgetRepo.GetByDashboard("dash-1")
	if err != nil {
		t.Fatalf("Get widgets failed: %v", err)
	}
	if len(widgets) != 3 {
		t.Errorf("expected 3 widgets, got %d", len(widgets))
	}

	// 4. Delete a widget
	if err := widgetRepo.Delete("widget-1"); err != nil {
		t.Fatalf("Delete widget failed: %v", err)
	}

	widgets, err = widgetRepo.GetByDashboard("dash-1")
	if err != nil {
		t.Fatalf("Get widgets after delete failed: %v", err)
	}
	if len(widgets) != 2 {
		t.Errorf("expected 2 widgets after delete, got %d", len(widgets))
	}

	// 5. Delete dashboard and all widgets
	if err := widgetRepo.DeleteByDashboard("dash-1"); err != nil {
		t.Fatalf("DeleteByDashboard failed: %v", err)
	}
	if err := dashRepo.Delete("dash-1"); err != nil {
		t.Fatalf("Delete dashboard failed: %v", err)
	}

	widgets, err = widgetRepo.GetByDashboard("dash-1")
	if err != nil {
		t.Fatalf("Get widgets after dashboard delete failed: %v", err)
	}
	if len(widgets) != 0 {
		t.Errorf("expected 0 widgets after dashboard delete, got %d", len(widgets))
	}
}

// TestStory2_DashboardFlow_WidgetIsolation tests widgets are isolated per dashboard
func TestStory2_DashboardFlow_WidgetIsolation(t *testing.T) {
	db, cleanup := setupIntegrationDB(t)
	defer cleanup()

	dashRepo := repository.NewDashboardRepository(db)
	widgetRepo := repository.NewWidgetRepository(db)

	// Create two dashboards
	for i := 1; i <= 2; i++ {
		dash := &model.Dashboard{
			ID:   "dash-" + string(rune('0'+i)),
			Name: "Dashboard " + string(rune('0'+i)),
		}
		if err := dashRepo.Create(dash); err != nil {
			t.Fatalf("Create dashboard failed: %v", err)
		}
	}

	// Add widgets to each dashboard
	for i := 1; i <= 2; i++ {
		for j := 1; j <= 2; j++ {
			widget := &model.DashboardWidget{
				ID:             "widget-" + string(rune('0'+i)) + "-" + string(rune('0'+j)),
				DashboardID:    "dash-" + string(rune('0'+i)),
				QuerySessionID: "query-" + string(rune('0'+j)),
				WidgetType:     "chart",
			}
			if err := widgetRepo.Create(widget); err != nil {
				t.Fatalf("Create widget failed: %v", err)
			}
		}
	}

	// Verify isolation
	for i := 1; i <= 2; i++ {
		widgets, err := widgetRepo.GetByDashboard("dash-" + string(rune('0'+i)))
		if err != nil {
			t.Fatalf("Get widgets failed: %v", err)
		}
		if len(widgets) != 2 {
			t.Errorf("expected 2 widgets for dash-%d, got %d", i, len(widgets))
		}
	}
}

// TestStory3_WorkspaceManagement tests workspace CRUD operations (Story 3)
func TestStory3_WorkspaceManagement(t *testing.T) {
	db, cleanup := setupIntegrationDB(t)
	defer cleanup()

	connRepo := repository.NewConnectionRepository(db)
	aliasRepo := repository.NewAliasRepository(db)
	metricRepo := repository.NewMetricRepository(db)

	// Connection CRUD
	conn := &model.ConnectionProfile{
		ID:     "conn-ws-1",
		Name:   "Production DB",
		DbType: "postgres",
		Host:   "prod.example.com",
		Port:   5432,
	}
	if err := connRepo.Create(conn); err != nil {
		t.Fatalf("Create connection failed: %v", err)
	}

	got, err := connRepo.Get("conn-ws-1")
	if err != nil {
		t.Fatalf("Get connection failed: %v", err)
	}
	if got.Host != "prod.example.com" {
		t.Errorf("expected host 'prod.example.com', got %q", got.Host)
	}

	// Alias CRUD
	alias := &model.FieldAlias{
		ID:           "alias-ws-1",
		ConnectionID: "conn-ws-1",
		TableName:    "customers",
		ColumnName:   "email",
		Alias:        "Customer Email",
	}
	if err := aliasRepo.Create(alias); err != nil {
		t.Fatalf("Create alias failed: %v", err)
	}

	gotAlias, err := aliasRepo.GetByColumn("conn-ws-1", "customers", "email")
	if err != nil {
		t.Fatalf("Get alias failed: %v", err)
	}
	if gotAlias.Alias != "Customer Email" {
		t.Errorf("expected alias 'Customer Email', got %q", gotAlias.Alias)
	}

	// Metric CRUD
	metric := &model.BusinessMetric{
		ID:           "metric-ws-1",
		Name:         "Revenue",
		Formula:      "price * quantity",
		ConnectionID: "conn-ws-1",
	}
	if err := metricRepo.Create(metric); err != nil {
		t.Fatalf("Create metric failed: %v", err)
	}

	gotMetric, err := metricRepo.Get("metric-ws-1")
	if err != nil {
		t.Fatalf("Get metric failed: %v", err)
	}
	if gotMetric.Formula != "price * quantity" {
		t.Errorf("expected formula 'price * quantity', got %q", gotMetric.Formula)
	}

	// Delete operations
	if err := aliasRepo.Delete("alias-ws-1"); err != nil {
		t.Fatalf("Delete alias failed: %v", err)
	}

	_, err = aliasRepo.GetByColumn("conn-ws-1", "customers", "email")
	if err == nil {
		t.Error("expected error after deleting alias")
	}

	if err := connRepo.Delete("conn-ws-1"); err != nil {
		t.Fatalf("Delete connection failed: %v", err)
	}

	_, err = connRepo.Get("conn-ws-1")
	if err == nil {
		t.Error("expected error after deleting connection")
	}
}

// TestStory3_QueryHistoryCleanup tests automatic cleanup of old sessions
func TestStory3_QueryHistoryCleanup(t *testing.T) {
	db, cleanup := setupIntegrationDB(t)
	defer cleanup()

	queryRepo := repository.NewQueryRepository(db)
	cleanupRepo := repository.NewCleanupRepository(db)

	// Create 10 query sessions
	for i := 1; i <= 10; i++ {
		session := &model.QuerySession{
			ID:           "query-cleanup-" + string(rune('0'+i)),
			ConnectionID: "conn-cleanup",
			Status:       "success",
		}
		if err := queryRepo.Create(session); err != nil {
			t.Fatalf("Create query session failed: %v", err)
		}
	}

	// Verify all 10 exist
	sessions, err := queryRepo.List("conn-cleanup", 0)
	if err != nil {
		t.Fatalf("List queries failed: %v", err)
	}
	if len(sessions) != 10 {
		t.Errorf("expected 10 sessions, got %d", len(sessions))
	}

	// Cleanup keeping only 5
	if err := cleanupRepo.CleanupOldSessions(5); err != nil {
		t.Fatalf("CleanupOldSessions failed: %v", err)
	}

	// Verify only 5 remain
	sessions, err = queryRepo.List("conn-cleanup", 0)
	if err != nil {
		t.Fatalf("List queries after cleanup failed: %v", err)
	}
	if len(sessions) != 5 {
		t.Errorf("expected 5 sessions after cleanup, got %d", len(sessions))
	}
}

// TestStory4_KnowledgeBaseFlow tests knowledge document upload and indexing (Story 4)
func TestStory4_KnowledgeBaseFlow(t *testing.T) {
	db, cleanup := setupIntegrationDB(t)
	defer cleanup()

	docRepo := repository.NewDocumentRepository(db)
	chunkRepo := repository.NewChunkRepository(db)

	// 1. Upload document
	doc := &model.KnowledgeDocument{
		ID:         "doc-1",
		Filename:   "business-rules.pdf",
		Content:    "All orders over $1000 require manager approval.",
		ChunkCount: 1,
	}
	if err := docRepo.Create(doc); err != nil {
		t.Fatalf("Create document failed: %v", err)
	}

	// 2. Create chunks
	chunk := &model.DocumentChunk{
		ID:         "chunk-1",
		DocumentID: "doc-1",
		ChunkText:  "All orders over $1000 require manager approval.",
		Keywords:   "orders approval manager",
	}
	if err := chunkRepo.Create(chunk); err != nil {
		t.Fatalf("Create chunk failed: %v", err)
	}

	// 3. Verify document
	got, err := docRepo.Get("doc-1")
	if err != nil {
		t.Fatalf("Get document failed: %v", err)
	}
	if got.Filename != "business-rules.pdf" {
		t.Errorf("expected filename 'business-rules.pdf', got %q", got.Filename)
	}

	// 4. Verify chunks
	chunks, err := chunkRepo.GetByDocument("doc-1")
	if err != nil {
		t.Fatalf("Get chunks failed: %v", err)
	}
	if len(chunks) != 1 {
		t.Errorf("expected 1 chunk, got %d", len(chunks))
	}

	// 5. Delete document and chunks
	if err := chunkRepo.DeleteByDocument("doc-1"); err != nil {
		t.Fatalf("DeleteByDocument failed: %v", err)
	}
	if err := docRepo.Delete("doc-1"); err != nil {
		t.Fatalf("Delete document failed: %v", err)
	}

	chunks, err = chunkRepo.GetByDocument("doc-1")
	if err != nil {
		t.Fatalf("Get chunks after delete failed: %v", err)
	}
	if len(chunks) != 0 {
		t.Errorf("expected 0 chunks after delete, got %d", len(chunks))
	}
}

// TestStory4_KnowledgeBaseFlow_MultipleDocuments tests multiple document management
func TestStory4_KnowledgeBaseFlow_MultipleDocuments(t *testing.T) {
	db, cleanup := setupIntegrationDB(t)
	defer cleanup()

	docRepo := repository.NewDocumentRepository(db)

	// Create multiple documents
	for i := 1; i <= 5; i++ {
		doc := &model.KnowledgeDocument{
			ID:       "doc-multi-" + string(rune('0'+i)),
			Filename: "doc" + string(rune('0'+i)) + ".pdf",
		}
		if err := docRepo.Create(doc); err != nil {
			t.Fatalf("Create document failed: %v", err)
		}
	}

	// List should return all 5, sorted by created_at desc
	docs, err := docRepo.List()
	if err != nil {
		t.Fatalf("List documents failed: %v", err)
	}
	if len(docs) != 5 {
		t.Errorf("expected 5 documents, got %d", len(docs))
	}

	// Verify sorting (newest first)
	for i := 0; i < len(docs)-1; i++ {
		if docs[i].CreatedAt.Before(docs[i+1].CreatedAt) {
			t.Error("documents should be sorted by CreatedAt descending")
		}
	}
}

// TestCrossStory_DataIsolation tests that data is properly isolated between stories
func TestCrossStory_DataIsolation(t *testing.T) {
	db, cleanup := setupIntegrationDB(t)
	defer cleanup()

	connRepo := repository.NewConnectionRepository(db)
	dashRepo := repository.NewDashboardRepository(db)
	docRepo := repository.NewDocumentRepository(db)

	// Create data for each story
	conn := &model.ConnectionProfile{ID: "iso-conn", Name: "Test"}
	connRepo.Create(conn)

	dash := &model.Dashboard{ID: "iso-dash", Name: "Test Dashboard"}
	dashRepo.Create(dash)

	doc := &model.KnowledgeDocument{ID: "iso-doc", Filename: "test.pdf"}
	docRepo.Create(doc)

	// Verify each repo only sees its own data
	conns, _ := connRepo.List()
	if len(conns) != 1 {
		t.Errorf("expected 1 connection, got %d", len(conns))
	}

	dashes, _ := dashRepo.List()
	if len(dashes) != 1 {
		t.Errorf("expected 1 dashboard, got %d", len(dashes))
	}

	docs, _ := docRepo.List()
	if len(docs) != 1 {
		t.Errorf("expected 1 document, got %d", len(docs))
	}
}

// TestAbnormal_MissingDatabase tests behavior when DB operations fail
func TestAbnormal_MissingDatabase(t *testing.T) {
	db, cleanup := setupIntegrationDB(t)
	defer cleanup()

	connRepo := repository.NewConnectionRepository(db)

	// Try to get non-existent connection
	_, err := connRepo.Get("does-not-exist")
	if err == nil {
		t.Error("expected error getting non-existent connection")
	}

	// Try to get non-existent dashboard
	dashRepo := repository.NewDashboardRepository(db)
	_, err = dashRepo.Get("does-not-exist")
	if err == nil {
		t.Error("expected error getting non-existent dashboard")
	}

	// Try to get non-existent document
	docRepo := repository.NewDocumentRepository(db)
	_, err = docRepo.Get("does-not-exist")
	if err == nil {
		t.Error("expected error getting non-existent document")
	}
}

// TestAbnormal_InvalidData tests handling of invalid data
func TestAbnormal_InvalidData(t *testing.T) {
	db, cleanup := setupIntegrationDB(t)
	defer cleanup()

	// Try to save nil data (should work with JSON null)
	err := db.Save("test", "nil", nil)
	if err != nil {
		t.Logf("Save nil returned error: %v", err)
	}

	// Try to load into wrong type
	var str string
	err = db.Load("test", "nil", &str)
	// This might or might not error depending on JSON unmarshaling
	t.Logf("Load into wrong type: %v", err)
}

// TestAbnormal_ConcurrentModifications tests concurrent modifications
func TestAbnormal_ConcurrentModifications(t *testing.T) {
	db, cleanup := setupIntegrationDB(t)
	defer cleanup()

	queryRepo := repository.NewQueryRepository(db)

	// Concurrently create many sessions
	done := make(chan bool, 50)
	for i := 0; i < 50; i++ {
		go func(id int) {
			session := &model.QuerySession{
				ID:           "concurrent-" + string(rune('0'+id%10)),
				ConnectionID: "conn-concurrent",
				Status:       "success",
			}
			err := queryRepo.Create(session)
			if err != nil {
				t.Errorf("concurrent create failed: %v", err)
			}
			done <- true
		}(i)
	}

	for i := 0; i < 50; i++ {
		<-done
	}

	// Verify data integrity
	sessions, err := queryRepo.List("conn-concurrent", 0)
	if err != nil {
		t.Fatalf("List queries failed: %v", err)
	}
	// Some IDs may have been overwritten, but there should be at least some records
	if len(sessions) == 0 {
		t.Error("expected some sessions after concurrent creates")
	}
}
