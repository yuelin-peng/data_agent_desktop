package text2sql

import (
	"strings"
	"testing"
)

func TestExtractSQL_MarkdownBlock(t *testing.T) {
	input := "```sql\nSELECT * FROM users\n```"
	result := extractSQL(input)
	if result != "SELECT * FROM users" {
		t.Errorf("Expected 'SELECT * FROM users', got: %s", result)
	}
}

func TestExtractSQL_MultipleMarkdownBlocks(t *testing.T) {
	// Bug scenario: LLM outputs explanatory text with multiple SQL examples
	input := "To count the number of users who have registered, you can use a SELECT statement with a COUNT function. Here's an example query that should give you the desired result:\n\n" +
		"```sql\n" +
		"SELECT COUNT(DISTINCT user_id) AS num_users\n" +
		"FROM registration;\n" +
		"```\n\n" +
		"This query uses the COUNT function to count the number of distinct values in the user_id column, which should give you the total number of users who have registered. The DISTINCT keyword is used to ensure that only unique user IDs are counted.\n\n" +
		"You can also use a GROUP BY clause to group the results by the created_at column and get the count for each day:\n\n" +
		"```sql\n" +
		"SELECT created_at, COUNT(DISTINCT user_id) AS num_users\n" +
		"FROM registration\n" +
		"GROUP BY created_at;\n" +
		"```\n\n" +
		"This query will give you the number of users who have registered on each day."

	result := extractSQL(input)
	expected := "SELECT COUNT(DISTINCT user_id) AS num_users\nFROM registration;"
	if result != expected {
		t.Errorf("Expected first SQL block only.\nExpected:\n%s\nGot:\n%s", expected, result)
	}

	// Verify no explanatory text leaked through
	if strings.Contains(result, "To count") || strings.Contains(result, "You can also") {
		t.Error("Explanatory text leaked into extracted SQL")
	}

	// Verify only first statement
	if strings.Contains(result, "GROUP BY") {
		t.Error("Second SQL statement leaked into extracted SQL")
	}
}

func TestExtractSQL_RawSQL(t *testing.T) {
	input := "SELECT id, name FROM users WHERE status = 'active'"
	result := extractSQL(input)
	if result != input {
		t.Errorf("Expected raw SQL unchanged, got: %s", result)
	}
}

func TestExtractSQL_WithComments(t *testing.T) {
	input := "-- This is a comment\nSELECT * FROM users\n-- Another comment"
	result := extractSQL(input)
	expected := "SELECT * FROM users"
	if result != expected {
		t.Errorf("Expected comments stripped.\nExpected: %s\nGot: %s", expected, result)
	}
}

func TestExtractSQL_EmptyLines(t *testing.T) {
	input := "\n\nSELECT * FROM users\n\n"
	result := extractSQL(input)
	expected := "SELECT * FROM users"
	if result != expected {
		t.Errorf("Expected empty lines stripped.\nExpected: %s\nGot: %s", expected, result)
	}
}

func TestExtractSQL_ExplainsThenSQL(t *testing.T) {
	input := "Here is the query you need:\n\nSELECT * FROM orders"
	result := extractSQL(input)
	expected := "SELECT * FROM orders"
	if result != expected {
		t.Errorf("Expected SQL after blank line.\nExpected: %s\nGot: %s", expected, result)
	}
}

func TestExtractSQL_NoSQL(t *testing.T) {
	input := "I don't know how to answer that question."
	result := extractSQL(input)
	if result != "" {
		t.Errorf("Expected empty string for non-SQL input, got: %s", result)
	}
}
