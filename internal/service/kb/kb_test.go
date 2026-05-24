package kb

import (
	"strings"
	"testing"
)

func TestFormulaParser(t *testing.T) {
	p := NewFormulaParser()
	if p == nil {
		t.Fatal("NewFormulaParser returned nil")
	}
}

func TestFormulaParser_Validate(t *testing.T) {
	p := NewFormulaParser()

	tests := []struct {
		name    string
		formula string
		wantErr bool
	}{
		{"valid simple", "a + b", false},
		{"valid complex", "(revenue - cost) / revenue * 100", false},
		{"valid with underscore", "total_sales / total_orders", false},
		{"empty", "", true},
		{"whitespace only", "   ", true},
		{"invalid char semicolon", "a; b", true},
		{"invalid char dollar", "$amount + $cost", true},
		{"invalid char at", "@value * 2", true},
		{"invalid char hash", "#count + 1", true},
		{"invalid char percent", "100% of total", true},
		{"invalid char caret", "2^3", true},
		{"valid numbers", "(price * 1.08) + 5.50", false},
		{"valid parens", "((a + b) * c) / d", false},
		{"single variable", "profit", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := p.Validate(tt.formula)
			if tt.wantErr {
				if err == nil {
					t.Errorf("Validate(%q): expected error, got nil", tt.formula)
				}
			} else {
				if err != nil {
					t.Errorf("Validate(%q): unexpected error: %v", tt.formula, err)
				}
			}
		})
	}
}

func TestFormulaParser_Validate_LongFormula(t *testing.T) {
	p := NewFormulaParser()

	// Very long but valid formula
	var parts []string
	for i := 0; i < 100; i++ {
		parts = append(parts, "var_"+string(rune('a'+i%26)))
	}
	formula := strings.Join(parts, " + ")

	err := p.Validate(formula)
	if err != nil {
		t.Errorf("Validate long formula: unexpected error: %v", err)
	}
}

func TestFormulaParser_Evaluate(t *testing.T) {
	p := NewFormulaParser()

	result, err := p.Evaluate("a + b", map[string]float64{"a": 1, "b": 2})
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result != 3 {
		t.Errorf("Evaluate(1 + 2) = %v, want 3", result)
	}

	// Division
	result2, err := p.Evaluate("a / b", map[string]float64{"a": 10, "b": 2})
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if result2 != 5 {
		t.Errorf("Evaluate(10 / 2) = %v, want 5", result2)
	}

	// Unknown variable
	_, err = p.Evaluate("x + y", map[string]float64{"a": 1})
	if err == nil {
		t.Error("expected error for unknown variable")
	}
}

func TestAliasResolver(t *testing.T) {
	r := NewAliasResolver()
	if r == nil {
		t.Fatal("NewAliasResolver returned nil")
	}
}

func TestAliasResolver_Resolve(t *testing.T) {
	r := NewAliasResolver()

	aliases := map[string]string{
		"user name":     "users.name",
		"total sales":   "orders.total",
		"email address": "users.email",
	}

	tests := []struct {
		name     string
		alias    string
		expected string
		wantErr  bool
	}{
		{"exact match", "user name", "users.name", false},
		{"uppercase", "USER NAME", "users.name", false},
		{"mixed case", "User Name", "users.name", false},
		{"not found", "unknown", "", true},
		{"empty alias", "", "", true},
		{"whitespace alias", "   ", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := r.Resolve(tt.alias, aliases)
			if tt.wantErr {
				if err == nil {
					t.Errorf("Resolve(%q): expected error, got nil", tt.alias)
				}
				return
			}
			if err != nil {
				t.Errorf("Resolve(%q): unexpected error: %v", tt.alias, err)
				return
			}
			if result != tt.expected {
				t.Errorf("Resolve(%q): expected %q, got %q", tt.alias, tt.expected, result)
			}
		})
	}
}

func TestAliasResolver_BuildAliasMap(t *testing.T) {
	r := NewAliasResolver()

	defs := []AliasDefinition{
		{Alias: "User Name", ColumnReference: "users.name"},
		{Alias: "Total Sales", ColumnReference: "orders.total"},
		{Alias: "user name", ColumnReference: "users.full_name"}, // duplicate lowercase key
	}

	result := r.BuildAliasMap(defs)

	if len(result) != 2 {
		t.Errorf("expected 2 entries (last duplicate wins), got %d", len(result))
	}

	// Last duplicate should win
	if result["user name"] != "users.full_name" {
		t.Errorf("expected last duplicate to win, got %q", result["user name"])
	}
}

func TestAliasResolver_BuildAliasMap_Empty(t *testing.T) {
	r := NewAliasResolver()

	result := r.BuildAliasMap(nil)
	if len(result) != 0 {
		t.Errorf("expected empty map, got %d entries", len(result))
	}

	result = r.BuildAliasMap([]AliasDefinition{})
	if len(result) != 0 {
		t.Errorf("expected empty map, got %d entries", len(result))
	}
}

func TestChunker(t *testing.T) {
	c := NewChunker()
	if c == nil {
		t.Fatal("NewChunker returned nil")
	}
	if c.chunkSize != 1000 {
		t.Errorf("expected chunkSize=1000, got %d", c.chunkSize)
	}
}

func TestChunker_Chunk(t *testing.T) {
	c := NewChunker()

	// Short text should be single chunk
	text := "This is a short text"
	chunks := c.Chunk(text)
	if len(chunks) != 1 {
		t.Errorf("expected 1 chunk for short text, got %d", len(chunks))
	}
	if chunks[0] != text {
		t.Errorf("expected chunk to match input, got %q", chunks[0])
	}
}

func TestChunker_Chunk_LongText(t *testing.T) {
	c := NewChunker()

	// Generate text longer than chunk size
	var words []string
	for i := 0; i < 500; i++ {
		words = append(words, "word")
	}
	text := strings.Join(words, " ")

	chunks := c.Chunk(text)
	if len(chunks) < 2 {
		t.Errorf("expected multiple chunks for long text, got %d", len(chunks))
	}

	// Verify all content is preserved
	reconstructed := strings.Join(chunks, " ")
	if reconstructed != text {
		t.Error("chunking should preserve all content")
	}
}

func TestChunker_Chunk_Empty(t *testing.T) {
	c := NewChunker()

	chunks := c.Chunk("")
	if len(chunks) != 0 {
		t.Errorf("expected 0 chunks for empty text, got %d", len(chunks))
	}

	chunks = c.Chunk("   ")
	if len(chunks) != 0 {
		t.Errorf("expected 0 chunks for whitespace-only text, got %d", len(chunks))
	}
}

func TestChunker_ExtractKeywords(t *testing.T) {
	c := NewChunker()

	text := "The quick brown fox jumps over the lazy dog"
	keywords := c.ExtractKeywords(text)

	// Should exclude stop words and short words
	expectedKeywords := []string{"quick", "brown", "jumps", "over", "lazy"}
	for _, kw := range expectedKeywords {
		found := false
		for _, k := range keywords {
			if k == kw {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected keyword %q not found in %v", kw, keywords)
		}
	}

	// Should not contain stop words
	stopWords := []string{"the", "is", "are", "was"}
	for _, sw := range stopWords {
		for _, k := range keywords {
			if k == sw {
				t.Errorf("stop word %q should not be in keywords", sw)
			}
		}
	}
}

func TestChunker_ExtractKeywords_Empty(t *testing.T) {
	c := NewChunker()

	keywords := c.ExtractKeywords("")
	if len(keywords) != 0 {
		t.Errorf("expected 0 keywords for empty text, got %d", len(keywords))
	}
}

func TestChunker_ExtractKeywords_Duplicates(t *testing.T) {
	c := NewChunker()

	text := "apple banana apple cherry banana apple"
	keywords := c.ExtractKeywords(text)

	// Should not have duplicates
	seen := make(map[string]bool)
	for _, k := range keywords {
		if seen[k] {
			t.Errorf("duplicate keyword %q found", k)
		}
		seen[k] = true
	}
}

func TestIndex(t *testing.T) {
	idx := NewIndex()
	if idx == nil {
		t.Fatal("NewIndex returned nil")
	}
	if len(idx.entries) != 0 {
		t.Error("new index should be empty")
	}
}

func TestIndex_AddAndSearch(t *testing.T) {
	idx := NewIndex()

	idx.Add("email", IndexEntry{TableName: "users", ColumnName: "email", Score: 1.0})
	idx.Add("user", IndexEntry{TableName: "users", ColumnName: "name", Score: 0.8})
	idx.Add("order", IndexEntry{TableName: "orders", ColumnName: "total", Score: 1.0})

	results := idx.Search("email user")
	if len(results) != 2 {
		t.Errorf("expected 2 results, got %d", len(results))
	}

	// Search for non-existent keyword
	results = idx.Search("nonexistent")
	if len(results) != 0 {
		t.Errorf("expected 0 results, got %d", len(results))
	}
}

func TestIndex_Search_DuplicatePrevention(t *testing.T) {
	idx := NewIndex()

	// Same entry under different keywords
	idx.Add("email", IndexEntry{TableName: "users", ColumnName: "email", Score: 1.0})
	idx.Add("mail", IndexEntry{TableName: "users", ColumnName: "email", Score: 0.9})

	results := idx.Search("email mail")
	if len(results) != 1 {
		t.Errorf("expected 1 unique result, got %d", len(results))
	}
}

func TestIndex_Search_EmptyQuery(t *testing.T) {
	idx := NewIndex()
	idx.Add("test", IndexEntry{TableName: "t", ColumnName: "c", Score: 1.0})

	results := idx.Search("")
	if len(results) != 0 {
		t.Errorf("expected 0 results for empty query, got %d", len(results))
	}
}

func TestIndex_BuildFromSchema(t *testing.T) {
	idx := NewIndex()

	idx.BuildFromSchema("users", "email", "user email address")

	// Should be searchable by column name and comment words
	results := idx.Search("email")
	if len(results) == 0 {
		t.Error("expected results for 'email'")
	}

	results = idx.Search("address")
	if len(results) == 0 {
		t.Error("expected results for 'address'")
	}
}

func TestIndex_BuildFromSchema_EmptyComment(t *testing.T) {
	idx := NewIndex()

	idx.BuildFromSchema("users", "id", "")

	results := idx.Search("id")
	if len(results) == 0 {
		t.Error("expected results for column name even with empty comment")
	}
}

func TestPIIDetector(t *testing.T) {
	d, err := NewPIIDetector()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d == nil {
		t.Fatal("NewPIIDetector returned nil")
	}
	if len(d.patterns) == 0 {
		t.Error("expected patterns to be initialized")
	}
}

func TestPIIDetector_DetectColumns(t *testing.T) {
	d, _ := NewPIIDetector()

	tests := []struct {
		name        string
		columns     []string
		expectPII   bool
		expectCount int
	}{
		{"email column", []string{"user_id", "email", "created_at"}, true, 1},
		{"phone column", []string{"id", "phone_number", "status"}, true, 1},
		{"ssn column", []string{"id", "ssn", "name"}, true, 2},
		{"credit card", []string{"id", "credit_card_number"}, true, 1},
		{"name column", []string{"id", "first_name", "last_name"}, true, 2},
		{"no pii", []string{"id", "status", "created_at"}, false, 0},
		{"empty", []string{}, false, 0},
		{"mixed case", []string{"ID", "Email", "PHONE"}, true, 2},
		{"partial match", []string{"user_email", "customer_phone"}, true, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := d.DetectColumns(tt.columns)
			if result.HasPII != tt.expectPII {
				t.Errorf("DetectColumns(%v): expected HasPII=%v, got %v",
					tt.columns, tt.expectPII, result.HasPII)
			}
			if len(result.Fields) != tt.expectCount {
				t.Errorf("DetectColumns(%v): expected %d fields, got %d",
					tt.columns, tt.expectCount, len(result.Fields))
			}
		})
	}
}

func TestPIIDetector_DetectValues(t *testing.T) {
	d, _ := NewPIIDetector()

	tests := []struct {
		name      string
		values    []string
		expectPII bool
	}{
		{"email value", []string{"user@example.com"}, true},
		{"phone value", []string{"555-123-4567"}, true},
		{"ssn value", []string{"123-45-6789"}, true},
		{"no pii", []string{"hello", "world", "123"}, false},
		{"empty", []string{}, false},
		{"mixed", []string{"hello", "test@email.com", "world"}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := d.DetectValues(tt.values)
			if result.HasPII != tt.expectPII {
				t.Errorf("DetectValues(%v): expected HasPII=%v, got %v",
					tt.values, tt.expectPII, result.HasPII)
			}
		})
	}
}

func TestPIIDetector_MaskValue(t *testing.T) {
	d, _ := NewPIIDetector()

	tests := []struct {
		input    string
		expected string
	}{
		{"john.doe@example.com", "jo****************om"},
		{"555-123-4567", "55********67"},
		{"ab", "****"},
		{"", "****"},
		{"a", "****"},
		{"short", "sh*rt"},
	}

	for _, tt := range tests {
		result := d.MaskValue(tt.input)
		if result != tt.expected {
			t.Errorf("MaskValue(%q): expected %q, got %q", tt.input, tt.expected, result)
		}
	}
}

func TestPIIDetector_DetectValues_CreditCard(t *testing.T) {
	d, _ := NewPIIDetector()

	// Test various credit card formats
	cards := []string{
		"4111111111111111", // Visa
		"5555555555554444", // Mastercard
		"378282246310005",  // Amex
	}

	for _, card := range cards {
		result := d.DetectValues([]string{card})
		if !result.HasPII {
			t.Errorf("DetectValues(%q): expected PII detection for credit card", card)
		}
	}
}

func TestPIIDetector_InvalidPattern(t *testing.T) {
	// Test that NewPIIDetector handles valid patterns correctly
	// (we can't easily test invalid patterns since they're hardcoded)
	d, err := NewPIIDetector()
	if err != nil {
		t.Fatalf("NewPIIDetector failed: %v", err)
	}

	// All patterns should have compiled successfully
	for _, p := range d.patterns {
		if p.Regex == nil && p.Name != "name" && p.Name != "dob" && p.Name != "address" && p.Name != "national_id" {
			t.Errorf("pattern %q should have compiled regex", p.Name)
		}
	}
}
