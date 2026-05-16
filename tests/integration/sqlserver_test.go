package integration

import (
	"testing"
)

func TestSQLServerConnector(t *testing.T) {
	// Requires testcontainers-go (not available without network)
	t.Skip("SQL Server integration test requires testcontainers-go")
}
