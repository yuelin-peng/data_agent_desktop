package app

import (
	"context"

	"github.com/dataagent/desktop/internal/auditor"
	"github.com/dataagent/desktop/internal/repository"
	"github.com/dataagent/desktop/internal/service/ai"
	"github.com/dataagent/desktop/internal/service/db"
)

// App represents the DataAgent Desktop application service.
// All exported methods on this struct are automatically bound to the frontend
// via Wails v3's service system.
type App struct {
	ctx context.Context

	// Repositories
	connectionRepo *repository.ConnectionRepository
	queryRepo      *repository.QueryRepository
	schemaRepo     *repository.SchemaRepository
	keyring        *repository.KeyringService

	// Services
	executor  *db.Executor
	harvester *db.Harvester
	auditor   *auditor.Auditor
	generator *ai.Generator
}

// NewApp creates a new App instance
func NewApp() *App {
	dataDir, err := repository.DataDir()
	if err != nil {
		panic("failed to initialize data directory: " + err.Error())
	}

	fileDB, err := repository.NewFileDB(dataDir)
	if err != nil {
		panic("failed to initialize file database: " + err.Error())
	}

	keyring := repository.NewKeyringService()

	// Initialize AI services with mock mode for deterministic testing
	mcpAdapter := ai.NewMCPAdapter("", "")
	mockLLM := ai.NewMockLLM()
	generator := ai.NewGenerator(mcpAdapter, mockLLM, true)

	return &App{
		connectionRepo: repository.NewConnectionRepository(fileDB),
		queryRepo:      repository.NewQueryRepository(fileDB),
		schemaRepo:     repository.NewSchemaRepository(fileDB),
		keyring:        keyring,
		executor:       db.NewExecutor(),
		harvester:      db.NewHarvester(),
		auditor:        auditor.NewAuditor(),
		generator:      generator,
	}
}

// SetContext sets the application context (called by Wails on startup)
func (a *App) SetContext(ctx context.Context) {
	a.ctx = ctx
}
