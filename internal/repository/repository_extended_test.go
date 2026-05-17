package repository

import (
	"os"
	"testing"
	"time"

	"github.com/dataagent/desktop/internal/model"
)

func setupRepoTestDB(t *testing.T) (*FileDB, func()) {
	tmpDir, err := os.MkdirTemp("", "repo-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}

	db, err := NewFileDB(tmpDir)
	if err != nil {
		os.RemoveAll(tmpDir)
		t.Fatalf("Failed to create FileDB: %v", err)
	}

	cleanup := func() {
		os.RemoveAll(tmpDir)
	}

	return db, cleanup
}

// ========== AliasRepository Tests ==========

func TestNewAliasRepository(t *testing.T) {
	db, cleanup := setupRepoTestDB(t)
	defer cleanup()

	repo := NewAliasRepository(db)
	if repo == nil {
		t.Fatal("NewAliasRepository() returned nil")
	}
}

func TestAliasRepository_Create(t *testing.T) {
	db, cleanup := setupRepoTestDB(t)
	defer cleanup()
	repo := NewAliasRepository(db)

	alias := &model.FieldAlias{
		ID:           "a1",
		ConnectionID: "conn-1",
		TableName:    "orders",
		ColumnName:   "created_at",
		Alias:        "Order Date",
	}
	err := repo.Create(alias)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if alias.CreatedAt.IsZero() {
		t.Error("Expected CreatedAt to be set")
	}

	// Create with existing timestamp
	alias2 := &model.FieldAlias{
		ID:           "a2",
		ConnectionID: "conn-1",
		TableName:    "customers",
		ColumnName:   "name",
		Alias:        "Customer Name",
		CreatedAt:    time.Now().Add(-1 * time.Hour),
	}
	err = repo.Create(alias2)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
}

func TestAliasRepository_List(t *testing.T) {
	db, cleanup := setupRepoTestDB(t)
	defer cleanup()
	repo := NewAliasRepository(db)

	// Create aliases for different connections
	repo.Create(&model.FieldAlias{ID: "a1", ConnectionID: "conn-1", TableName: "orders", ColumnName: "created_at", Alias: "Order Date"})
	repo.Create(&model.FieldAlias{ID: "a2", ConnectionID: "conn-1", TableName: "customers", ColumnName: "name", Alias: "Customer Name"})
	repo.Create(&model.FieldAlias{ID: "a3", ConnectionID: "conn-2", TableName: "products", ColumnName: "price", Alias: "Product Price"})

	// List conn-1 aliases
	aliases, err := repo.List("conn-1")
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(aliases) != 2 {
		t.Errorf("Expected 2 aliases, got %d", len(aliases))
	}

	// Verify sorting (by TableName, then ColumnName)
	if aliases[0].TableName > aliases[1].TableName {
		t.Error("Expected aliases to be sorted by TableName")
	}

	// List conn-2 aliases
	aliases2, err := repo.List("conn-2")
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(aliases2) != 1 {
		t.Errorf("Expected 1 alias, got %d", len(aliases2))
	}

	// List nonexistent connection
	empty, err := repo.List("conn-3")
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(empty) != 0 {
		t.Errorf("Expected 0 aliases, got %d", len(empty))
	}
}

func TestAliasRepository_GetByColumn(t *testing.T) {
	db, cleanup := setupRepoTestDB(t)
	defer cleanup()
	repo := NewAliasRepository(db)

	repo.Create(&model.FieldAlias{ID: "a1", ConnectionID: "conn-1", TableName: "orders", ColumnName: "created_at", Alias: "Order Date"})

	// Normal case
	alias, err := repo.GetByColumn("conn-1", "orders", "created_at")
	if err != nil {
		t.Fatalf("GetByColumn() error = %v", err)
	}
	if alias.Alias != "Order Date" {
		t.Errorf("Expected Alias 'Order Date', got %q", alias.Alias)
	}

	// Not found
	_, err = repo.GetByColumn("conn-1", "orders", "nonexistent")
	if err == nil {
		t.Error("Expected error for nonexistent column")
	}

	// Wrong connection
	_, err = repo.GetByColumn("conn-2", "orders", "created_at")
	if err == nil {
		t.Error("Expected error for wrong connection")
	}
}

func TestAliasRepository_Delete(t *testing.T) {
	db, cleanup := setupRepoTestDB(t)
	defer cleanup()
	repo := NewAliasRepository(db)

	repo.Create(&model.FieldAlias{ID: "a1", ConnectionID: "conn-1", TableName: "orders", ColumnName: "created_at", Alias: "Order Date"})

	err := repo.Delete("a1")
	if err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	// Verify deletion
	aliases, _ := repo.List("conn-1")
	if len(aliases) != 0 {
		t.Errorf("Expected 0 aliases after delete, got %d", len(aliases))
	}

	// Delete nonexistent
	err = repo.Delete("nonexistent")
	if err != nil {
		t.Logf("Delete(nonexistent) error: %v", err)
	}
}

// ========== ChunkRepository Tests ==========

func TestNewChunkRepository(t *testing.T) {
	db, cleanup := setupRepoTestDB(t)
	defer cleanup()

	repo := NewChunkRepository(db)
	if repo == nil {
		t.Fatal("NewChunkRepository() returned nil")
	}
}

func TestChunkRepository_Create(t *testing.T) {
	db, cleanup := setupRepoTestDB(t)
	defer cleanup()
	repo := NewChunkRepository(db)

	chunk := &model.DocumentChunk{
		ID:         "c1",
		DocumentID: "doc-1",
		ChunkText:  "This is a chunk",
		Keywords:   "sales,revenue",
	}
	err := repo.Create(chunk)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
}

func TestChunkRepository_GetByDocument(t *testing.T) {
	db, cleanup := setupRepoTestDB(t)
	defer cleanup()
	repo := NewChunkRepository(db)

	repo.Create(&model.DocumentChunk{ID: "c1", DocumentID: "doc-1", ChunkText: "Chunk 1"})
	repo.Create(&model.DocumentChunk{ID: "c2", DocumentID: "doc-1", ChunkText: "Chunk 2"})
	repo.Create(&model.DocumentChunk{ID: "c3", DocumentID: "doc-2", ChunkText: "Chunk 3"})

	// Get chunks for doc-1
	chunks, err := repo.GetByDocument("doc-1")
	if err != nil {
		t.Fatalf("GetByDocument() error = %v", err)
	}
	if len(chunks) != 2 {
		t.Errorf("Expected 2 chunks, got %d", len(chunks))
	}

	// Get chunks for doc-2
	chunks2, err := repo.GetByDocument("doc-2")
	if err != nil {
		t.Fatalf("GetByDocument() error = %v", err)
	}
	if len(chunks2) != 1 {
		t.Errorf("Expected 1 chunk, got %d", len(chunks2))
	}

	// Get chunks for nonexistent document
	empty, err := repo.GetByDocument("doc-3")
	if err != nil {
		t.Fatalf("GetByDocument() error = %v", err)
	}
	if len(empty) != 0 {
		t.Errorf("Expected 0 chunks, got %d", len(empty))
	}
}

func TestChunkRepository_DeleteByDocument(t *testing.T) {
	db, cleanup := setupRepoTestDB(t)
	defer cleanup()
	repo := NewChunkRepository(db)

	repo.Create(&model.DocumentChunk{ID: "c1", DocumentID: "doc-1", ChunkText: "Chunk 1"})
	repo.Create(&model.DocumentChunk{ID: "c2", DocumentID: "doc-1", ChunkText: "Chunk 2"})

	err := repo.DeleteByDocument("doc-1")
	if err != nil {
		t.Fatalf("DeleteByDocument() error = %v", err)
	}

	// Verify deletion
	chunks, _ := repo.GetByDocument("doc-1")
	if len(chunks) != 0 {
		t.Errorf("Expected 0 chunks after delete, got %d", len(chunks))
	}

	// Delete nonexistent document
	err = repo.DeleteByDocument("doc-3")
	if err != nil {
		t.Fatalf("DeleteByDocument(nonexistent) error = %v", err)
	}
}

// ========== DocumentRepository Tests ==========

func TestNewDocumentRepository(t *testing.T) {
	db, cleanup := setupRepoTestDB(t)
	defer cleanup()

	repo := NewDocumentRepository(db)
	if repo == nil {
		t.Fatal("NewDocumentRepository() returned nil")
	}
}

func TestDocumentRepository_Create(t *testing.T) {
	db, cleanup := setupRepoTestDB(t)
	defer cleanup()
	repo := NewDocumentRepository(db)

	doc := &model.KnowledgeDocument{
		ID:       "doc-1",
		Filename: "rules.pdf",
		Content:  "Business rules",
	}
	err := repo.Create(doc)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if doc.CreatedAt.IsZero() {
		t.Error("Expected CreatedAt to be set")
	}

	// Create with existing timestamp
	doc2 := &model.KnowledgeDocument{
		ID:        "doc-2",
		Filename:  "metrics.pdf",
		Content:   "Metrics",
		CreatedAt: time.Now().Add(-1 * time.Hour),
	}
	err = repo.Create(doc2)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
}

func TestDocumentRepository_List(t *testing.T) {
	db, cleanup := setupRepoTestDB(t)
	defer cleanup()
	repo := NewDocumentRepository(db)

	repo.Create(&model.KnowledgeDocument{ID: "doc-1", Filename: "rules.pdf", Content: "Rules", CreatedAt: time.Now()})
	repo.Create(&model.KnowledgeDocument{ID: "doc-2", Filename: "metrics.pdf", Content: "Metrics", CreatedAt: time.Now().Add(-1 * time.Hour)})

	docs, err := repo.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(docs) != 2 {
		t.Errorf("Expected 2 documents, got %d", len(docs))
	}

	// Verify sorting (newest first)
	if docs[0].ID != "doc-1" {
		t.Error("Expected documents sorted by CreatedAt descending")
	}

	// Empty list
	empty, err := repo.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	// Still 2 docs since we didn't delete
	if len(empty) != 2 {
		t.Errorf("Expected 2 documents, got %d", len(empty))
	}
}

func TestDocumentRepository_Get(t *testing.T) {
	db, cleanup := setupRepoTestDB(t)
	defer cleanup()
	repo := NewDocumentRepository(db)

	repo.Create(&model.KnowledgeDocument{ID: "doc-1", Filename: "rules.pdf", Content: "Rules"})

	doc, err := repo.Get("doc-1")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if doc.Filename != "rules.pdf" {
		t.Errorf("Expected Filename 'rules.pdf', got %q", doc.Filename)
	}

	// Not found
	_, err = repo.Get("nonexistent")
	if err == nil {
		t.Error("Expected error for nonexistent document")
	}
}

func TestDocumentRepository_Delete(t *testing.T) {
	db, cleanup := setupRepoTestDB(t)
	defer cleanup()
	repo := NewDocumentRepository(db)

	repo.Create(&model.KnowledgeDocument{ID: "doc-1", Filename: "rules.pdf", Content: "Rules"})

	err := repo.Delete("doc-1")
	if err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	// Verify deletion
	_, err = repo.Get("doc-1")
	if err == nil {
		t.Error("Expected error after delete")
	}
}

// ========== MetricRepository Tests ==========

func TestNewMetricRepository(t *testing.T) {
	db, cleanup := setupRepoTestDB(t)
	defer cleanup()

	repo := NewMetricRepository(db)
	if repo == nil {
		t.Fatal("NewMetricRepository() returned nil")
	}
}

func TestMetricRepository_Create(t *testing.T) {
	db, cleanup := setupRepoTestDB(t)
	defer cleanup()
	repo := NewMetricRepository(db)

	metric := &model.BusinessMetric{
		ID:           "m1",
		Name:         "Total Revenue",
		Formula:      "SUM(revenue)",
		ConnectionID: "conn-1",
	}
	err := repo.Create(metric)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if metric.CreatedAt.IsZero() {
		t.Error("Expected CreatedAt to be set")
	}
}

func TestMetricRepository_List(t *testing.T) {
	db, cleanup := setupRepoTestDB(t)
	defer cleanup()
	repo := NewMetricRepository(db)

	repo.Create(&model.BusinessMetric{ID: "m1", Name: "Revenue", Formula: "SUM(sales)", ConnectionID: "conn-1"})
	repo.Create(&model.BusinessMetric{ID: "m2", Name: "Orders", Formula: "COUNT(*)", ConnectionID: "conn-1"})
	repo.Create(&model.BusinessMetric{ID: "m3", Name: "Global Metric", Formula: "AVG(price)", ConnectionID: ""})
	repo.Create(&model.BusinessMetric{ID: "m4", Name: "Products", Formula: "COUNT(*)", ConnectionID: "conn-2"})

	// List conn-1 metrics (should include global metrics too)
	metrics, err := repo.List("conn-1")
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(metrics) != 3 {
		t.Errorf("Expected 3 metrics (2 conn-specific + 1 global), got %d", len(metrics))
	}

	// Verify sorting (by Name)
	if metrics[0].Name > metrics[1].Name {
		t.Error("Expected metrics to be sorted by Name")
	}

	// List conn-2 metrics
	metrics2, err := repo.List("conn-2")
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(metrics2) != 2 {
		t.Errorf("Expected 2 metrics (1 conn-specific + 1 global), got %d", len(metrics2))
	}

	// List nonexistent connection (should still return global)
	globalOnly, err := repo.List("conn-3")
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(globalOnly) != 1 {
		t.Errorf("Expected 1 global metric, got %d", len(globalOnly))
	}
}

func TestMetricRepository_Get(t *testing.T) {
	db, cleanup := setupRepoTestDB(t)
	defer cleanup()
	repo := NewMetricRepository(db)

	repo.Create(&model.BusinessMetric{ID: "m1", Name: "Revenue", Formula: "SUM(sales)", ConnectionID: "conn-1"})

	metric, err := repo.Get("m1")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if metric.Name != "Revenue" {
		t.Errorf("Expected Name 'Revenue', got %q", metric.Name)
	}

	// Not found
	_, err = repo.Get("nonexistent")
	if err == nil {
		t.Error("Expected error for nonexistent metric")
	}
}

func TestMetricRepository_Delete(t *testing.T) {
	db, cleanup := setupRepoTestDB(t)
	defer cleanup()
	repo := NewMetricRepository(db)

	repo.Create(&model.BusinessMetric{ID: "m1", Name: "Revenue", Formula: "SUM(sales)", ConnectionID: "conn-1"})

	err := repo.Delete("m1")
	if err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	// Verify deletion
	_, err = repo.Get("m1")
	if err == nil {
		t.Error("Expected error after delete")
	}
}

// ========== WidgetRepository Direct Tests ==========

func TestWidgetRepository_Delete(t *testing.T) {
	db, cleanup := setupRepoTestDB(t)
	defer cleanup()
	repo := NewWidgetRepository(db)

	repo.Create(&model.DashboardWidget{ID: "w1", DashboardID: "dash-1", Title: "Widget", CreatedAt: time.Now(), UpdatedAt: time.Now()})

	err := repo.Delete("w1")
	if err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	// Verify deletion
	widgets, _ := repo.GetByDashboard("dash-1")
	if len(widgets) != 0 {
		t.Errorf("Expected 0 widgets after delete, got %d", len(widgets))
	}
}

func TestWidgetRepository_DeleteByDashboard(t *testing.T) {
	db, cleanup := setupRepoTestDB(t)
	defer cleanup()
	repo := NewWidgetRepository(db)

	repo.Create(&model.DashboardWidget{ID: "w1", DashboardID: "dash-1", Title: "Widget 1", CreatedAt: time.Now(), UpdatedAt: time.Now()})
	repo.Create(&model.DashboardWidget{ID: "w2", DashboardID: "dash-1", Title: "Widget 2", CreatedAt: time.Now(), UpdatedAt: time.Now()})
	repo.Create(&model.DashboardWidget{ID: "w3", DashboardID: "dash-2", Title: "Widget 3", CreatedAt: time.Now(), UpdatedAt: time.Now()})

	err := repo.DeleteByDashboard("dash-1")
	if err != nil {
		t.Fatalf("DeleteByDashboard() error = %v", err)
	}

	// Verify dash-1 widgets deleted
	widgets, _ := repo.GetByDashboard("dash-1")
	if len(widgets) != 0 {
		t.Errorf("Expected 0 widgets for dash-1, got %d", len(widgets))
	}

	// Verify dash-2 widgets still exist
	widgets2, _ := repo.GetByDashboard("dash-2")
	if len(widgets2) != 1 {
		t.Errorf("Expected 1 widget for dash-2, got %d", len(widgets2))
	}

	// Delete nonexistent dashboard
	err = repo.DeleteByDashboard("dash-3")
	if err != nil {
		t.Fatalf("DeleteByDashboard(nonexistent) error = %v", err)
	}
}
