package contract

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// getProjectRoot returns the absolute path to the project root
func getProjectRoot() string {
	_, b, _, _ := runtime.Caller(0)
	// tests/contract/architecture_test.go -> project root is two levels up
	return filepath.Join(filepath.Dir(b), "..", "..")
}

// TestBindingLayerImportRestrictions verifies that internal/app does not import
// database drivers or SQL execution packages directly (FR-017, FR-020)
func TestBindingLayerImportRestrictions(t *testing.T) {
	root := getProjectRoot()
	cmd := exec.Command("go", "list", "-deps", "./internal/app/...")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("failed to list dependencies: %v\n%s", err, out)
	}

	deps := string(out)
	forbiddenImports := []string{
		"internal/service/db",
		"internal/repository",
		"github.com/go-sql-driver/mysql",
		"github.com/lib/pq",
		"github.com/microsoft/go-mssqldb",
		"github.com/mattn/go-sqlite3",
		"database/sql",
	}

	for _, forbidden := range forbiddenImports {
		if strings.Contains(deps, forbidden) {
			t.Errorf("internal/app MUST NOT import %s directly. Binding layer must delegate to service layer.", forbidden)
		}
	}
}

// TestRepositoryLayerImportRestrictions verifies that internal/repository does not import
// internal/service (repository should be at the bottom of the dependency stack)
func TestRepositoryLayerImportRestrictions(t *testing.T) {
	root := getProjectRoot()
	cmd := exec.Command("go", "list", "-deps", "./internal/repository/...")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("failed to list dependencies: %v\n%s", err, out)
	}

	deps := string(out)
	if strings.Contains(deps, "github.com/dataagent/desktop/internal/service") {
		t.Error("internal/repository MUST NOT import internal/service. Repository layer should not depend on service layer.")
	}
}

// TestNoCircularDependencies verifies the project builds without circular dependencies
func TestNoCircularDependencies(t *testing.T) {
	root := getProjectRoot()
	cmd := exec.Command("go", "build", "./...")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go build failed, possible circular dependency: %v\n%s", err, out)
	}
}
