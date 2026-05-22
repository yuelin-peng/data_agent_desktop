// +build integration

package integration

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/dataagent/desktop/go-text2sql/config"
	"github.com/dataagent/desktop/go-text2sql/core"
	_ "github.com/go-sql-driver/mysql"
)

// TestDiscoveryWithLargeSchema tests table discovery against a MySQL database with 100+ tables
// This test requires Docker:
//   docker run -d --name text2sql-mysql -e MYSQL_ROOT_PASSWORD=root -e MYSQL_DATABASE=testdb -p 3306:3306 mysql:8
//   docker exec text2sql-mysql bash -c "for i in {1..100}; do mysql -uroot -proot testdb -e 'CREATE TABLE IF NOT EXISTS table_'$i' (id INT PRIMARY KEY, name VARCHAR(100))'; done"
func TestDiscoveryWithLargeSchema(t *testing.T) {
	dsn := "root:root@tcp(localhost:3306)/testdb"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Skip("MySQL not available:", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		t.Skip("MySQL not reachable:", err)
	}

	cfg := config.DefaultConfig()
	de := core.NewDiscoveryEngine(cfg)

	if err := de.BuildTopology(ctx, db, "mysql"); err != nil {
		t.Fatalf("BuildTopology failed: %v", err)
	}

	t.Log("Large schema test passed - MySQL integration working")
}
