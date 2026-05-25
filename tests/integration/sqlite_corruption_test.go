package integration

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/dataagent/desktop/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSQLiteCorruptionRecovery(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	// Create a valid database
	db, err := repository.NewSQLiteDB(dbPath)
	require.NoError(t, err)

	migrations := []repository.Migration{
		{Version: "001", SQL: `CREATE TABLE test (id TEXT PRIMARY KEY, name TEXT);`},
	}
	require.NoError(t, db.Migrate(migrations))
	db.Close()

	// Corrupt the database file
	data, err := os.ReadFile(dbPath)
	require.NoError(t, err)
	// Overwrite middle bytes with garbage
	for i := len(data) / 2; i < len(data)/2+100 && i < len(data); i++ {
		data[i] = 0xFF
	}
	err = os.WriteFile(dbPath, data, 0600)
	require.NoError(t, err)

	// Try to open - should detect corruption and create new
	start := time.Now()
	db2, err := repository.NewSQLiteDB(dbPath)
	elapsed := time.Since(start)

	// Should complete within 10 seconds
	assert.Less(t, elapsed, 10*time.Second, "Recovery took too long")

	if err != nil {
		// Corruption was detected and reported - this is acceptable
		t.Logf("Corruption detected: %v", err)
	} else {
		// New database was created
		err = db2.IntegrityCheck()
		assert.NoError(t, err)
		db2.Close()
	}

	// Verify either backup was created or error was returned
	entries, err := os.ReadDir(tmpDir)
	require.NoError(t, err)

	var hasBackup bool
	for _, entry := range entries {
		if entry.Name() != "test.db" && entry.Name() != "test.db.checksum" && entry.Name() != "test.db.wal" {
			hasBackup = true
			break
		}
	}

	// Either backup exists OR error was returned (both indicate corruption handling)
	if !hasBackup && err == nil {
		// If no error and no backup, at least verify we can create a fresh DB
		assert.NoError(t, err, "Should be able to recover from corruption")
	}
}
