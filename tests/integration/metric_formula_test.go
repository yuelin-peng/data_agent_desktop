package integration

import (
	"testing"

	"github.com/dataagent/desktop/internal/service/kb"
)

func TestMetricFormulaApplication(t *testing.T) {
	// Test formula validation
	parser := kb.NewFormulaParser()

	validFormulas := []string{
		"revenue - cost",
		"(price * quantity) / total",
		"sum(amount) / count(*)",
	}

	for _, formula := range validFormulas {
		if err := parser.Validate(formula); err != nil {
			t.Errorf("Validate(%q): unexpected error: %v", formula, err)
		}
	}

	invalidFormulas := []string{
		"",
		"  ",
		"revenue; cost",
		"price $ 100",
	}

	for _, formula := range invalidFormulas {
		if err := parser.Validate(formula); err == nil {
			t.Errorf("Validate(%q): expected error", formula)
		}
	}
}

func TestMetricFormulaIntegration(t *testing.T) {
	// Integration test: alias resolution + formula validation
	aliasResolver := kb.NewAliasResolver()
	formulaParser := kb.NewFormulaParser()

	aliases := []kb.AliasDefinition{
		{Alias: "Total Revenue", ColumnReference: "orders.total"},
		{Alias: "Order Count", ColumnReference: "orders.id"},
	}

	aliasMap := aliasResolver.BuildAliasMap(aliases)

	// Resolve alias
	col, err := aliasResolver.Resolve("Total Revenue", aliasMap)
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}
	if col != "orders.total" {
		t.Errorf("expected 'orders.total', got %q", col)
	}

	// Validate formula using resolved column
	formula := "Total Revenue / Order Count"
	if err := formulaParser.Validate(formula); err != nil {
		t.Errorf("Validate(%q): unexpected error: %v", formula, err)
	}
}
