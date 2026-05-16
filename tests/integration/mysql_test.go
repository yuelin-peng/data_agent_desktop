package integration

import (
	"testing"
)

func TestMySQLConnector(t *testing.T) {
	// Requires testcontainers-go (not available without network)
	t.Skip("MySQL integration test requires testcontainers-go")
}
