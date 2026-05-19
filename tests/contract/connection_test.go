package contract

import (
	"testing"

	"github.com/dataagent/desktop/internal/app"
	"github.com/dataagent/desktop/internal/model"
)

func TestConnectionBindingsContract(t *testing.T) {
	a := app.NewApp()

	// Test ConnectionList returns expected type
	connections, err := a.ConnectionList()
	if err != nil {
		t.Logf("ConnectionList returned error: %v", err)
	}
	if connections != nil {
		for _, c := range connections {
			if c.ID == "" {
				t.Error("Connection ID should not be empty")
			}
		}
	}

	// Test ConnectionCreate returns DTO with fields populated
	profile := model.ConnectionProfileDTO{
		Name:         "Production SQLite",
		DbType:       "sqlite",
		DatabaseName: t.TempDir() + "/analytics.db",
	}
	created, err := a.ConnectionCreate(profile)
	if err != nil {
		t.Fatalf("ConnectionCreate failed: %v", err)
	}
	if created.Name != profile.Name {
		t.Errorf("Name mismatch: expected %q, got %q", profile.Name, created.Name)
	}
	if created.DbType != profile.DbType {
		t.Errorf("DbType mismatch: expected %q, got %q", profile.DbType, created.DbType)
	}

	// Test ConnectionTest returns structured result
	testResult, err := a.ConnectionTest(created)
	if err != nil {
		t.Fatalf("ConnectionTest failed: %v", err)
	}
	if testResult.Success && testResult.LatencyMs < 0 {
		t.Error("Latency should not be negative for successful test")
	}

	// Test ConnectionGetSchema returns map for existing connection
	schema, err := a.ConnectionGetSchema(created.ID)
	if err != nil {
		t.Fatalf("ConnectionGetSchema failed: %v", err)
	}
	if schema == nil {
		t.Fatal("Schema should not be nil")
	}

	// Cleanup
	_ = a.ConnectionDelete(created.ID)
}

func TestConnectionBindings_EdgeCases(t *testing.T) {
	a := app.NewApp()

	// Test with missing required fields
	emptyProfile := model.ConnectionProfileDTO{}
	_, err := a.ConnectionCreate(emptyProfile)
	if err == nil {
		t.Error("ConnectionCreate with empty profile should return error")
	}

	// Test with invalid db type
	invalidProfile := model.ConnectionProfileDTO{
		Name:         "Test",
		DbType:       "oracle",
		DatabaseName: "test",
	}
	_, err = a.ConnectionCreate(invalidProfile)
	if err == nil {
		t.Error("ConnectionCreate with invalid dbType should return error")
	}
}
