package app

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/dataagent/desktop/internal/auditor"
	"github.com/dataagent/desktop/internal/model"
	"github.com/dataagent/desktop/internal/repository"
	"github.com/dataagent/desktop/internal/service/ai"
	"github.com/dataagent/desktop/internal/service/db"
	"github.com/dataagent/desktop/internal/service/llm"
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
	modelRepo      *repository.ModelConfigRepository
	keyring        *repository.KeyringService

	// Services
	executor  *db.Executor
	harvester *db.Harvester
	auditor   *auditor.Auditor
	generator *ai.Generator

	// LLM Support
	modelBindings *AppModelBindings
}

// NewApp creates a new App instance
func NewApp() *App {
	// Configure log format: time + file + line number
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	dataDir, err := repository.DataDir()
	if err != nil {
		panic("failed to initialize data directory: " + err.Error())
	}

	fileDB, err := repository.NewFileDB(dataDir)
	if err != nil {
		panic("failed to initialize file database: " + err.Error())
	}

	keyring := repository.NewKeyringService()
	modelRepo := repository.NewModelConfigRepository(fileDB)

	// Initialize AI services for production use (mock mode disabled)
	mcpAdapter := ai.NewMCPAdapter("", "")
	mockLLM := ai.NewMockLLM()
	generator := ai.NewGenerator(mcpAdapter, mockLLM, false)

	// Initialize LLM support services
	registryLoader, err := llm.NewRegistryLoader()
	if err != nil {
		panic("failed to initialize registry loader: " + err.Error())
	}

	llmClient := llm.NewClient()

	app := &App{
		connectionRepo: repository.NewConnectionRepository(fileDB),
		queryRepo:      repository.NewQueryRepository(fileDB),
		schemaRepo:     repository.NewSchemaRepository(fileDB),
		modelRepo:      modelRepo,
		keyring:        keyring,
		executor:       db.NewExecutor(),
		harvester:      db.NewHarvester(),
		auditor:        auditor.NewAuditor(),
		generator:      generator,
		modelBindings: NewAppModelBindings(
			context.Background(),
			modelRepo,
			keyring,
			registryLoader,
			llmClient,
		),
	}

	// Initialize pre-configured free models from registry
	app.initializePreconfiguredModels(registryLoader)

	// Discover and import local models on startup
	app.discoverLocalModelsOnStartup()

	return app
}

// SetContext sets the application context (called by Wails on startup)
func (a *App) SetContext(ctx context.Context) {
	a.ctx = ctx
}

// discoverLocalModelsOnStartup scans for local models and imports them
func (a *App) discoverLocalModelsOnStartup() {
	discovery := llm.NewLocalDiscovery()
	localModels, err := discovery.DiscoverAll()
	if err != nil {
		return // Silently fail if no local models detected
	}

	for _, localModel := range localModels {
		// Check if already imported
		existing, _ := a.modelRepo.List()
		found := false
		for _, e := range existing {
			if e.Provider == "local" && e.ModelIdentifier == localModel.Name {
				found = true
				break
			}
		}
		if found {
			continue
		}

		config := &model.ModelConfiguration{
			Name:            localModel.Name,
			Provider:        "local",
			BaseURL:         localModel.BaseURL,
			ModelIdentifier: localModel.Name,
			Classification:  "local",
			ContextWindow:   4096,
			IsPreconfigured: false,
			IsEnabled:       true,
			RequiresAuth:    false,
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		}
		a.modelRepo.Save(config)
	}
}

// initializePreconfiguredModels syncs ModelConfiguration entries with the registry.
// It adds new free endpoints, updates existing ones, and removes stale pre-configured models.
func (a *App) initializePreconfiguredModels(registryLoader *llm.RegistryLoader) {
	entries := registryLoader.GetEntries()

	// Build a set of valid registry keys for cleanup
	registryKeys := make(map[string]bool)
	for _, entry := range entries {
		if entry.Classification != "free" {
			continue
		}
		key := entry.BaseURL + "|" + entry.ModelIdentifier
		registryKeys[key] = true

		headersJSON := ""
		if len(entry.Headers) > 0 {
			b, _ := json.Marshal(entry.Headers)
			headersJSON = string(b)
		}

		config := &model.ModelConfiguration{
			Name:            entry.ProviderName + " " + entry.ModelIdentifier,
			Provider:        "remote",
			BaseURL:         entry.BaseURL,
			ModelIdentifier: entry.ModelIdentifier,
			Classification:  entry.Classification,
			ContextWindow:   4096,
			IsPreconfigured: true,
			IsEnabled:       true,
			RequiresAuth:    false,
			CustomHeaders:   headersJSON,
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		}

		// Only create if not already exists
		existing, _ := a.modelRepo.ListPreconfigured()
		found := false
		for _, e := range existing {
			if e.BaseURL == config.BaseURL && e.ModelIdentifier == config.ModelIdentifier {
				found = true
				// Update headers if they changed in the registry
				if e.CustomHeaders != config.CustomHeaders {
					e.CustomHeaders = config.CustomHeaders
					a.modelRepo.Save(e)
				}
				break
			}
		}
		if !found {
			a.modelRepo.Save(config)
		}
	}

	// Remove stale pre-configured models that no longer exist in the registry
	existing, _ := a.modelRepo.ListPreconfigured()
	for _, e := range existing {
		key := e.BaseURL + "|" + e.ModelIdentifier
		if !registryKeys[key] {
			a.modelRepo.Delete(e.ID)
		}
	}
}

// ListModelConfigurations returns all enabled model configurations
func (a *App) ListModelConfigurations() ([]*ModelConfigDTO, error) {
	return a.modelBindings.ListModelConfigurations()
}

// GetActiveModel returns the currently selected model
func (a *App) GetActiveModel() (*ModelConfigDTO, error) {
	return a.modelBindings.GetActiveModel()
}

// SetActiveModel sets the currently selected model for chat
func (a *App) SetActiveModel(modelConfigID string) error {
	return a.modelBindings.SetActiveModel(modelConfigID)
}

// AddModelConfiguration creates a new model configuration
func (a *App) AddModelConfiguration(name, provider, baseUrl, modelIdentifier, classification string, contextWindow int, customHeadersJSON string) (*ModelConfigDTO, error) {
	return a.modelBindings.AddModelConfiguration(name, provider, baseUrl, modelIdentifier, classification, contextWindow, customHeadersJSON)
}

// UpdateModelConfiguration updates an existing configuration
func (a *App) UpdateModelConfiguration(id, name, baseUrl, modelIdentifier string, contextWindow int, customHeadersJSON string) (*ModelConfigDTO, error) {
	return a.modelBindings.UpdateModelConfiguration(id, name, baseUrl, modelIdentifier, contextWindow, customHeadersJSON)
}

// DeleteModelConfiguration removes a configuration and its API key
func (a *App) DeleteModelConfiguration(id string) error {
	return a.modelBindings.DeleteModelConfiguration(id)
}

// SetModelAPIKey stores an API key for a paid model configuration
func (a *App) SetModelAPIKey(modelConfigID, apiKey string) error {
	return a.modelBindings.SetModelAPIKey(modelConfigID, apiKey)
}

// ValidateModelAPIKey tests an API key against the configured endpoint
func (a *App) ValidateModelAPIKey(modelConfigID string) error {
	return a.modelBindings.ValidateModelAPIKey(modelConfigID)
}

// RemoveModelAPIKey deletes the stored API key for a configuration
func (a *App) RemoveModelAPIKey(modelConfigID string) error {
	return a.modelBindings.RemoveModelAPIKey(modelConfigID)
}

// SetModelEnabled enables or disables a configuration
func (a *App) SetModelEnabled(id string, enabled bool) error {
	return a.modelBindings.SetModelEnabled(id, enabled)
}

// DiscoverLocalModels scans for available local models
func (a *App) DiscoverLocalModels() ([]*model.LocalModelInfo, error) {
	return a.modelBindings.DiscoverLocalModels()
}

// ImportLocalModel creates a ModelConfiguration from a detected local model
func (a *App) ImportLocalModel(name, provider, baseUrl string) (*ModelConfigDTO, error) {
	return a.modelBindings.ImportLocalModel(name, provider, baseUrl)
}

// RefreshRegistry updates the local cache of the free endpoint registry
func (a *App) RefreshRegistry() error {
	return a.modelBindings.RefreshRegistry()
}

// GetRegistryVersion returns the current registry version
func (a *App) GetRegistryVersion() (string, error) {
	return a.modelBindings.GetRegistryVersion()
}

// ClassifyEndpoint checks the registry for a known classification
func (a *App) ClassifyEndpoint(baseUrl, modelIdentifier string) (string, error) {
	return a.modelBindings.ClassifyEndpoint(baseUrl, modelIdentifier)
}

// SwitchModel handles mid-conversation model switching with context preservation
func (a *App) SwitchModel(sessionID, newModelConfigID string) (*model.SwitchModelResult, error) {
	return a.modelBindings.SwitchModel(sessionID, newModelConfigID)
}
