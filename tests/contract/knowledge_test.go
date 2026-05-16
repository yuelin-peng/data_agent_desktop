package contract

import (
	"testing"

	"github.com/dataagent/desktop/internal/app"
	"github.com/dataagent/desktop/internal/model"
)

func TestKnowledgeBindingsContract(t *testing.T) {
	a := app.NewApp()

	// Test MetricCreate
	metric := model.BusinessMetricDTO{
		Name:         "Average Order Value",
		Description:  "Average value per order",
		Formula:      "total_revenue / order_count",
		ConnectionID: "conn-1",
	}
	createdMetric, err := a.MetricCreate(metric)
	if err != nil {
		t.Fatalf("MetricCreate failed: %v", err)
	}
	if createdMetric.Name != metric.Name {
		t.Errorf("Expected name %q, got %q", metric.Name, createdMetric.Name)
	}
	if createdMetric.Formula != metric.Formula {
		t.Errorf("Expected formula %q, got %q", metric.Formula, createdMetric.Formula)
	}

	// Test MetricList
	metrics, err := a.MetricList("conn-1")
	if err != nil {
		t.Fatalf("MetricList failed: %v", err)
	}
	if metrics == nil {
		t.Fatal("Metrics should not be nil")
	}

	// Test MetricDelete
	if err := a.MetricDelete("metric-1"); err != nil {
		t.Fatalf("MetricDelete failed: %v", err)
	}

	// Test AliasCreate
	alias := model.FieldAliasDTO{
		ConnectionID: "conn-1",
		TableName:    "orders",
		ColumnName:   "total",
		Alias:        "Order Total",
		Description:  "Total order amount",
	}
	createdAlias, err := a.AliasCreate(alias)
	if err != nil {
		t.Fatalf("AliasCreate failed: %v", err)
	}
	if createdAlias.Alias != alias.Alias {
		t.Errorf("Expected alias %q, got %q", alias.Alias, createdAlias.Alias)
	}

	// Test AliasList
	aliases, err := a.AliasList("conn-1")
	if err != nil {
		t.Fatalf("AliasList failed: %v", err)
	}
	if aliases == nil {
		t.Fatal("Aliases should not be nil")
	}

	// Test AliasDelete
	if err := a.AliasDelete("alias-1"); err != nil {
		t.Fatalf("AliasDelete failed: %v", err)
	}

	// Test KnowledgeDocumentUpload
	uploaded, err := a.KnowledgeDocumentUpload("business-rules.pdf", "All orders over $1000 require approval")
	if err != nil {
		t.Fatalf("KnowledgeDocumentUpload failed: %v", err)
	}
	if uploaded.Filename != "business-rules.pdf" {
		t.Errorf("Expected filename 'business-rules.pdf', got %q", uploaded.Filename)
	}

	// Test KnowledgeDocumentList
	docs, err := a.KnowledgeDocumentList()
	if err != nil {
		t.Fatalf("KnowledgeDocumentList failed: %v", err)
	}
	if docs == nil {
		t.Fatal("Docs should not be nil")
	}

	// Test KnowledgeDocumentDelete
	if err := a.KnowledgeDocumentDelete("doc-1"); err != nil {
		t.Fatalf("KnowledgeDocumentDelete failed: %v", err)
	}
}

func TestKnowledgeBindings_EdgeCases(t *testing.T) {
	a := app.NewApp()

	// Test with empty metric
	emptyMetric := model.BusinessMetricDTO{}
	created, err := a.MetricCreate(emptyMetric)
	if err != nil {
		t.Fatalf("MetricCreate with empty metric failed: %v", err)
	}
	if created.Name != "" {
		t.Errorf("Expected empty name, got %q", created.Name)
	}

	// Test with empty alias
	emptyAlias := model.FieldAliasDTO{}
	createdAlias, err := a.AliasCreate(emptyAlias)
	if err != nil {
		t.Fatalf("AliasCreate with empty alias failed: %v", err)
	}
	if createdAlias.Alias != "" {
		t.Errorf("Expected empty alias, got %q", createdAlias.Alias)
	}

	// Test with empty document
	uploaded, err := a.KnowledgeDocumentUpload("", "")
	if err != nil {
		t.Fatalf("KnowledgeDocumentUpload with empty params failed: %v", err)
	}
	if uploaded.Filename != "" {
		t.Errorf("Expected empty filename, got %q", uploaded.Filename)
	}
}
