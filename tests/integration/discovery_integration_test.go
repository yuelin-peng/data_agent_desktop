package integration

import (
	"context"
	"database/sql"
	"testing"

	"github.com/dataagent/desktop/internal/service/text2sql"
	_ "modernc.org/sqlite"
)

// mockLLMForIntegration returns fixed relevance responses for testing
type mockLLMForIntegration struct {
	response string
}

func (m *mockLLMForIntegration) Generate(ctx context.Context, dialect string, query string, schemas map[string]string, dbInfo string) (string, error) {
	return m.response, nil
}

func (m *mockLLMForIntegration) GenerateWithContext(ctx context.Context, dialect string, query string, schemas map[string]string, dbInfo string, context string) (string, error) {
	return m.response, nil
}

func (m *mockLLMForIntegration) GenerateFromPrompt(ctx context.Context, promptText string) (string, error) {
	return m.response, nil
}

func (m *mockLLMForIntegration) GenerateRawFromPrompt(ctx context.Context, promptText string) (string, error) {
	return m.response, nil
}

// setupTestDB creates a SQLite database with 20+ tables for integration testing
func setupTestDB(t *testing.T) *sql.DB {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("failed to open test db: %v", err)
	}

	// Create tables that would be relevant to orders
	tables := []string{
		`CREATE TABLE orders (id INTEGER PRIMARY KEY, customer_id INTEGER, total REAL, status TEXT, created_at TEXT)`,
		`CREATE TABLE customers (id INTEGER PRIMARY KEY, name TEXT, email TEXT, created_at TEXT)`,
		`CREATE TABLE order_items (id INTEGER PRIMARY KEY, order_id INTEGER, product_id INTEGER, quantity INTEGER, price REAL)`,
		`CREATE TABLE products (id INTEGER PRIMARY KEY, name TEXT, sku TEXT, category_id INTEGER, price REAL)`,
		`CREATE TABLE categories (id INTEGER PRIMARY KEY, name TEXT, description TEXT)`,
		// Add many irrelevant tables to test filtering
		`CREATE TABLE audit_logs (id INTEGER PRIMARY KEY, action TEXT, timestamp TEXT, details TEXT)`,
		`CREATE TABLE system_settings (id INTEGER PRIMARY KEY, key TEXT, value TEXT)`,
		`CREATE TABLE user_sessions (id INTEGER PRIMARY KEY, user_id INTEGER, token TEXT, expires_at TEXT)`,
		`CREATE TABLE notifications (id INTEGER PRIMARY KEY, user_id INTEGER, message TEXT, read BOOLEAN, created_at TEXT)`,
		`CREATE TABLE api_keys (id INTEGER PRIMARY KEY, name TEXT, key_hash TEXT, created_at TEXT)`,
		`CREATE TABLE inventory (id INTEGER PRIMARY KEY, product_id INTEGER, warehouse_id INTEGER, quantity INTEGER)`,
		`CREATE TABLE warehouses (id INTEGER PRIMARY KEY, name TEXT, location TEXT, capacity INTEGER)`,
		`CREATE TABLE shipping_rates (id INTEGER PRIMARY KEY, zone TEXT, weight_min REAL, weight_max REAL, rate REAL)`,
		`CREATE TABLE tax_rates (id INTEGER PRIMARY KEY, region TEXT, rate REAL, effective_date TEXT)`,
		`CREATE TABLE currencies (id INTEGER PRIMARY KEY, code TEXT, name TEXT, symbol TEXT)`,
		`CREATE TABLE payment_methods (id INTEGER PRIMARY KEY, name TEXT, provider TEXT, active BOOLEAN)`,
		`CREATE TABLE refunds (id INTEGER PRIMARY KEY, order_id INTEGER, amount REAL, reason TEXT, status TEXT)`,
		`CREATE TABLE reviews (id INTEGER PRIMARY KEY, product_id INTEGER, customer_id INTEGER, rating INTEGER, comment TEXT)`,
		`CREATE TABLE tags (id INTEGER PRIMARY KEY, name TEXT, color TEXT)`,
		`CREATE TABLE product_tags (id INTEGER PRIMARY KEY, product_id INTEGER, tag_id INTEGER)`,
		`CREATE TABLE discounts (id INTEGER PRIMARY KEY, code TEXT, amount REAL, type TEXT, expires_at TEXT)`,
		`CREATE TABLE subscriptions (id INTEGER PRIMARY KEY, customer_id INTEGER, plan TEXT, status TEXT, start_date TEXT)`,
	}

	for _, stmt := range tables {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("failed to create table: %v", err)
		}
	}

	return db
}

func TestRelevanceFiltering_EndToEnd(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	cfg := text2sql.DefaultConfig()
	cfg.Discovery.Relevance.Enabled = true
	cfg.Discovery.Relevance.TimeoutSeconds = 5

	// Create mock LLM that returns only order-related tables
	mockLLM := &mockLLMForIntegration{
		response: `{"relevant_tables": ["orders", "customers", "order_items", "products"], "reasoning": "These tables contain order and customer data needed to answer the question"}`,
	}

	// Create discovery engine with mock LLM
	discovery := text2sql.NewDiscoveryEngine(cfg)
	ctx := context.Background()
	if err := discovery.BuildTopology(ctx, db, "sqlite"); err != nil {
		t.Fatalf("failed to build topology: %v", err)
	}

	assessor := text2sql.NewRelevanceAssessor(mockLLM, &cfg.Discovery.Relevance, nil)
	discovery.SetRelevanceAssessor(assessor)

	// Test: Ask about orders
	query := "show me all orders from last month"
	result, err := discovery.DiscoverWithContext(ctx, query)
	if err != nil {
		t.Fatalf("discovery failed: %v", err)
	}

	// Verify that only relevant tables are returned
	if len(result.Tables) == 0 {
		t.Fatal("expected tables in result")
	}

	// Check that irrelevant tables are filtered out
	irrelevantTables := []string{"audit_logs", "system_settings", "api_keys", "shipping_rates", "tax_rates"}
	for _, irrelevant := range irrelevantTables {
		for _, table := range result.Tables {
			if table == irrelevant {
				t.Errorf("expected table '%s' to be filtered out, but it was included", irrelevant)
			}
		}
	}

	t.Logf("Selected tables: %v", result.Tables)
}

func TestRelevanceFiltering_FallbackOnFailure(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	cfg := text2sql.DefaultConfig()
	cfg.Discovery.Relevance.Enabled = true

	// Create mock LLM that simulates failure
	mockLLM := &mockLLMForIntegration{
		response: "", // Empty response triggers fallback
	}

	discovery := text2sql.NewDiscoveryEngine(cfg)
	ctx := context.Background()
	if err := discovery.BuildTopology(ctx, db, "sqlite"); err != nil {
		t.Fatalf("failed to build topology: %v", err)
	}

	// Inject mock assessor that will fail
	assessor := text2sql.NewRelevanceAssessor(mockLLM, &cfg.Discovery.Relevance, nil)
	discovery.SetRelevanceAssessor(assessor)

	query := "show me all orders"
	result, err := discovery.DiscoverWithContext(ctx, query)
	if err != nil {
		t.Fatalf("discovery failed: %v", err)
	}

	// On failure, should fallback to all tables (or keyword results)
	if len(result.Tables) == 0 {
		t.Fatal("expected fallback tables in result")
	}

	t.Logf("Fallback tables: %v (count: %d)", result.Tables, len(result.Tables))
}

func TestRelevanceFiltering_BypassSmallSchema(t *testing.T) {
	// Create DB with only 3 tables (below bypass threshold of 5)
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("failed to open test db: %v", err)
	}
	defer db.Close()

	for _, stmt := range []string{
		`CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT)`,
		`CREATE TABLE posts (id INTEGER PRIMARY KEY, user_id INTEGER, title TEXT)`,
		`CREATE TABLE comments (id INTEGER PRIMARY KEY, post_id INTEGER, body TEXT)`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("failed to create table: %v", err)
		}
	}

	cfg := text2sql.DefaultConfig()
	cfg.Discovery.Relevance.Enabled = true

	discovery := text2sql.NewDiscoveryEngine(cfg)
	ctx := context.Background()
	if err := discovery.BuildTopology(ctx, db, "sqlite"); err != nil {
		t.Fatalf("failed to build topology: %v", err)
	}

	query := "show me posts with comments"
	result, err := discovery.DiscoverWithContext(ctx, query)
	if err != nil {
		t.Fatalf("discovery failed: %v", err)
	}

	// Should bypass LLM and return all tables
	if len(result.Tables) != 3 {
		t.Fatalf("expected all 3 tables when bypassing, got %d", len(result.Tables))
	}

	t.Logf("Bypassed tables: %v", result.Tables)
}
