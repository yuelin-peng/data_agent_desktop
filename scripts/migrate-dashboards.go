package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/dataagent/desktop/internal/model"
	"github.com/dataagent/desktop/internal/repository"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run scripts/migrate-dashboards.go <data-dir>")
		fmt.Println("Example: go run scripts/migrate-dashboards.go ~/.config/dataagent")
		os.Exit(1)
	}

	dataDir := os.Args[1]

	// Initialize FileDB
	fileDB, err := repository.NewFileDB(dataDir)
	if err != nil {
		log.Fatalf("Failed to initialize FileDB: %v", err)
	}

	// Initialize SQLite
	dbPath := filepath.Join(dataDir, "dataagent.db")
	sqliteDB, err := repository.NewSQLiteDB(dbPath)
	if err != nil {
		log.Fatalf("Failed to initialize SQLite: %v", err)
	}
	defer sqliteDB.Close()

	// Create dashboard tables if they don't exist
	_, err = sqliteDB.DB().Exec(`CREATE TABLE IF NOT EXISTS dashboards (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		description TEXT,
		connection_id TEXT NOT NULL,
		layout_json TEXT NOT NULL DEFAULT '[]',
		auto_refresh_enabled BOOLEAN NOT NULL DEFAULT 0,
		auto_refresh_interval_seconds INTEGER NOT NULL DEFAULT 30,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		deleted_at TIMESTAMP
	)`)
	if err != nil {
		log.Fatalf("Failed to create dashboards table: %v", err)
	}

	// Migrate dashboards from FileDB to SQLite
	oldRepo := repository.NewDashboardRepository(fileDB)
	oldDashboards, err := oldRepo.List()
	if err != nil {
		log.Fatalf("Failed to list old dashboards: %v", err)
	}

	newRepo := repository.NewDashboardSQLiteRepository(sqliteDB.DB())

	migratedCount := 0
	for _, old := range oldDashboards {
		newDash := &model.Dashboard{
			ID:           old.ID,
			Name:         old.Name,
			Description:  old.Description,
			ConnectionID: "", // Will need to be set manually or inferred
			LayoutJSON:   old.LayoutJSON,
			CreatedAt:    old.CreatedAt,
			UpdatedAt:    old.UpdatedAt,
		}

		if err := newRepo.Create(newDash); err != nil {
			log.Printf("Failed to migrate dashboard %s: %v", old.ID, err)
			continue
		}
		migratedCount++
	}

	log.Printf("Migration complete: %d dashboards migrated", migratedCount)
}
