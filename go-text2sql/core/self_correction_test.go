package core

import (
	"testing"

	"github.com/dataagent/desktop/go-text2sql/config"
)

func TestSelfCorrection_CanRetry(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Execution.MaxRetries = 3
	sc := NewSelfCorrection(cfg)

	if !sc.CanRetry(1) {
		t.Error("Expected CanRetry(1) to be true")
	}
	if !sc.CanRetry(2) {
		t.Error("Expected CanRetry(2) to be true")
	}
	if !sc.CanRetry(3) {
		t.Error("Expected CanRetry(3) to be true")
	}
	if sc.CanRetry(4) {
		t.Error("Expected CanRetry(4) to be false (exceeds max)")
	}
}

func TestSelfCorrection_BuildCorrectionPrompt(t *testing.T) {
	cfg := config.DefaultConfig()
	sc := NewSelfCorrection(cfg)

	sql := "SELECT * FROM usres"
	dbError := "Error 1146: Table 'test.usres' doesn't exist"

	prompt := sc.BuildCorrectionPrompt(sql, dbError)

	if prompt == "" {
		t.Error("Expected non-empty correction prompt")
	}
	if !contains(prompt, sql) {
		t.Error("Expected prompt to contain original SQL")
	}
	if !contains(prompt, dbError) {
		t.Error("Expected prompt to contain error message")
	}
}

func TestSelfCorrection_ExtractErrorMessage(t *testing.T) {
	cfg := config.DefaultConfig()
	sc := NewSelfCorrection(cfg)

	tests := []struct {
		input    string
		expected string
	}{
		{"Error 1146: Table 'db.users' doesn't exist", "Table not found"},
		{"Error 1054: Unknown column 'name' in 'field list'", "Column not found"},
		{"near \"SELEC\": syntax error", "SQL syntax error"},
		{"Some generic error", "Some generic error"},
	}

	for _, tt := range tests {
		result := sc.ExtractErrorMessage(testError(tt.input))
		if result != tt.expected {
			t.Errorf("ExtractErrorMessage(%q) = %q, expected %q", tt.input, result, tt.expected)
		}
	}
}

func TestSelfCorrection_MaxRetries(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Execution.MaxRetries = 2
	sc := NewSelfCorrection(cfg)

	// Should allow retries 1 and 2
	if !sc.CanRetry(1) || !sc.CanRetry(2) {
		t.Error("Expected retries 1 and 2 to be allowed")
	}

	// Should not allow retry 3
	if sc.CanRetry(3) {
		t.Error("Expected retry 3 to be denied with max=2")
	}
}

// Helper types and functions

type testError string

func (e testError) Error() string {
	return string(e)
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsImpl(s, substr))
}

func containsImpl(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
