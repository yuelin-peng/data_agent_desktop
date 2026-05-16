package integration

import (
	"testing"
)

func TestPostgresConnector(t *testing.T) {
	// Requires testcontainers-go (not available without network)
	t.Skip("PostgreSQL integration test requires testcontainers-go")
}
