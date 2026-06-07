package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/dataagent/desktop/internal/auditor"
	"github.com/dataagent/desktop/internal/model"
	"github.com/dataagent/desktop/internal/repository"
	"github.com/dataagent/desktop/internal/service/ai"
	"github.com/dataagent/desktop/internal/service/chat"
	"github.com/dataagent/desktop/internal/service/db"
	"github.com/dataagent/desktop/internal/service/llm"
	"github.com/dataagent/desktop/internal/service/provider"
)

// App represents the DataAgent Desktop application service.
// All exported methods on this struct are automatically bound to the frontend
// via Wails v3's service system.
type App struct {
	ctx context.Context

	// Legacy Repositories (FileDB)
	connectionRepo *repository.ConnectionRepository
	schemaRepo     *repository.SchemaRepository
	modelRepo      *repository.ModelConfigRepository
	keyring        repository.Keyring

	// New SQLite Repositories
	sqliteDB          *repository.SQLiteDB
	chatSessionRepo   *repository.ChatSessionRepository
	chatMessageRepo   *repository.ChatMessageRepository
	connectionSQLRepo *repository.ConnectionSQLiteRepository
	configFileRepo    *repository.ConfigFileRepository
	auditLogRepo      *repository.AuditLogRepository

	// New Bindings
	chatBindings      *ChatBindings
	settingsBindings  *SettingsBindings
	exportBindings    *ExportBindings
	dashboardBindings *DashboardBindings

	// Services
	executor  *db.Executor
	harvester *db.Harvester
	auditor   *auditor.Auditor
	generator *ai.Generator

	// Provider Registry
	providerRegistry *provider.Registry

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

	keyring := repository.NewKeyringOS(repository.NewKeyringService())
	modelRepo := repository.NewModelConfigRepository(fileDB)

	// Initialize SQLite database
	dbPath := filepath.Join(dataDir, "dataagent.db")
	sqliteDB, err := repository.NewSQLiteDB(dbPath)
	if err != nil {
		panic("failed to initialize SQLite database: " + err.Error())
	}

	// Run migrations
	migrations := []repository.Migration{
		{Version: "001", SQL: getInitialSchemaSQL()},
		{Version: "002", SQL: getAddMessageMetadataSQL()},
		{Version: "003", SQL: getChatDashboardIntegrationSQL()},
		{Version: "004", Func: getFixDashboardSchemaV004()},
	}
	if err := sqliteDB.Migrate(migrations); err != nil {
		panic("failed to run database migrations: " + err.Error())
	}

	// Set SQLite file permissions (0600)
	os.Chmod(dbPath, 0600)

	// Initialize repositories
	chatSessionRepo := repository.NewChatSessionRepository(sqliteDB.DB())
	chatMessageRepo := repository.NewChatMessageRepository(sqliteDB.DB())
	connectionSQLRepo := repository.NewConnectionSQLiteRepository(sqliteDB.DB())
	auditLogRepo := repository.NewAuditLogRepository(sqliteDB.DB())
	dashboardRepo := repository.NewDashboardSQLiteRepository(sqliteDB.DB())

	// Initialize config file repository
	configPath := filepath.Join(dataDir, "config.json")
	configFileRepo := repository.NewConfigFileRepository(configPath)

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
	strategyRegistry := llm.DefaultStrategyRegistry()

	// Initialize provider registry
	providerRegistry := provider.NewRegistry()
	providerRegistry.RegisterBuiltinProviders()
	providersDir := filepath.Join(dataDir, "providers")
	if err := os.MkdirAll(providersDir, 0755); err == nil {
		if err := providerRegistry.LoadFromDirectory(providersDir); err != nil {
			log.Printf("Warning: failed to load provider configs from %s: %v", providersDir, err)
		}
	}

	app := &App{
		connectionRepo:    repository.NewConnectionRepository(fileDB),
		schemaRepo:        repository.NewSchemaRepository(fileDB),
		modelRepo:         modelRepo,
		keyring:           keyring,
		sqliteDB:          sqliteDB,
		chatSessionRepo:   chatSessionRepo,
		chatMessageRepo:   chatMessageRepo,
		connectionSQLRepo: connectionSQLRepo,
		configFileRepo:    configFileRepo,
		auditLogRepo:      auditLogRepo,
		executor:          db.NewExecutor(),
		harvester:         db.NewHarvester(),
		auditor:           auditor.NewAuditor(),
		generator:         generator,
		providerRegistry:  providerRegistry,
		modelBindings: NewAppModelBindings(
			context.Background(),
			modelRepo,
			keyring,
			registryLoader,
			strategyRegistry,
			llmClient,
		),
	}

	// Initialize new bindings
	app.chatBindings = NewChatBindings(chatSessionRepo, chatMessageRepo, connectionSQLRepo, app.connectionRepo, auditLogRepo)
	app.settingsBindings = NewSettingsBindings(configFileRepo)
	app.exportBindings = NewExportBindings(chatSessionRepo, chatMessageRepo, connectionSQLRepo, configFileRepo, auditLogRepo)
	app.dashboardBindings = NewDashboardBindings(dashboardRepo, app)

	// Migrate FileDB connections to SQLite on first run
	app.migrateConnectionsIfNeeded(fileDB, connectionSQLRepo, keyring)

	// Migrate FileDB config to JSON config file on first run
	if err := configFileRepo.MigrateFromFileDB(fileDB); err != nil {
		log.Printf("Failed to migrate config from FileDB: %v", err)
	}

	// Ensure config file exists before watching (creates default if missing)
	if _, err := configFileRepo.Load(); err != nil {
		log.Printf("Failed to load config file: %v", err)
	}

	// Start watching config file for external changes
	if err := configFileRepo.Watch(func() {
		log.Println("Config file changed externally. Prompting user to reload...")
		// TODO: Emit event to frontend via Wails EventsEmit
	}); err != nil {
		log.Printf("Failed to watch config file: %v", err)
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

// getInitialSchemaSQL returns the initial schema migration SQL
func getInitialSchemaSQL() string {
	return `CREATE TABLE IF NOT EXISTS chat_sessions (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		connection_id TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		deleted_at TIMESTAMP
	);
	CREATE TABLE IF NOT EXISTS chat_messages (
		id TEXT PRIMARY KEY,
		session_id TEXT NOT NULL,
		role TEXT NOT NULL CHECK(role IN ('user', 'assistant')),
		content TEXT NOT NULL,
		model_id TEXT,
		timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		sequence INTEGER NOT NULL DEFAULT 0
	);
	CREATE TABLE IF NOT EXISTS connection_profiles (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		db_type TEXT NOT NULL,
		host TEXT NOT NULL,
		port INTEGER,
		database_name TEXT,
		username TEXT,
		keyring_key TEXT NOT NULL,
		sampling_config TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE IF NOT EXISTS audit_logs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		event_type TEXT NOT NULL,
		details_json TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_sessions_connection ON chat_sessions(connection_id);
	CREATE INDEX IF NOT EXISTS idx_sessions_deleted ON chat_sessions(deleted_at) WHERE deleted_at IS NOT NULL;
	CREATE INDEX IF NOT EXISTS idx_sessions_created ON chat_sessions(created_at);
	CREATE INDEX IF NOT EXISTS idx_messages_session ON chat_messages(session_id);
	CREATE INDEX IF NOT EXISTS idx_messages_sequence ON chat_messages(session_id, sequence);
	CREATE INDEX IF NOT EXISTS idx_audit_created ON audit_logs(created_at);`
}

// getAddMessageMetadataSQL returns the migration to add metadata column to chat_messages
func getAddMessageMetadataSQL() string {
	return `ALTER TABLE chat_messages ADD COLUMN metadata TEXT;`
}

// getChatDashboardIntegrationSQL returns the migration for feature 013
func getChatDashboardIntegrationSQL() string {
	return `ALTER TABLE chat_sessions ADD COLUMN draft_content TEXT;
	CREATE TABLE IF NOT EXISTS dashboards (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		description TEXT,
		layout_json TEXT NOT NULL DEFAULT '[]',
		auto_refresh_enabled BOOLEAN NOT NULL DEFAULT 0,
		auto_refresh_interval_seconds INTEGER NOT NULL DEFAULT 30,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		deleted_at TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_dashboards_deleted ON dashboards(deleted_at) WHERE deleted_at IS NULL;
	CREATE TABLE IF NOT EXISTS pinned_charts (
		id TEXT PRIMARY KEY,
		dashboard_id TEXT NOT NULL,
		message_id TEXT NOT NULL,
		connection_id TEXT NOT NULL,
		title TEXT NOT NULL,
		chart_type TEXT NOT NULL CHECK(chart_type IN ('bar','line','area','pie','table','metric','scatter')),
		sql_query TEXT NOT NULL,
		config_json TEXT NOT NULL DEFAULT '{}',
		position_json TEXT NOT NULL DEFAULT '{}',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_charts_dashboard ON pinned_charts(dashboard_id);
	CREATE TABLE IF NOT EXISTS dashboard_inputs (
		id TEXT PRIMARY KEY,
		dashboard_id TEXT NOT NULL,
		field_name TEXT NOT NULL,
		input_type TEXT NOT NULL CHECK(input_type IN ('dropdown','date')),
		label TEXT NOT NULL,
		default_value TEXT,
		config_json TEXT NOT NULL DEFAULT '{}',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_inputs_dashboard ON dashboard_inputs(dashboard_id);`
}

// getFixDashboardSchemaV004 fixes the schema for databases that ran the old v003 migration
// where pinned_charts was missing the connection_id column and dashboards had connection_id
func getFixDashboardSchemaV004() func(*sql.Tx) error {
	return func(tx *sql.Tx) error {
		// Check if pinned_charts has connection_id column
		var hasConnectionID bool
		rows, err := tx.Query("SELECT name FROM pragma_table_info('pinned_charts') WHERE name = 'connection_id'")
		if err != nil {
			return err
		}
		hasConnectionID = rows.Next()
		rows.Close()

		if !hasConnectionID {
			// Add connection_id to pinned_charts with default empty string
			if _, err := tx.Exec("ALTER TABLE pinned_charts ADD COLUMN connection_id TEXT NOT NULL DEFAULT ''"); err != nil {
				return fmt.Errorf("failed to add connection_id to pinned_charts: %w", err)
			}
		}

		// Check if dashboards has connection_id column (old schema) and drop it if present
		rows, err = tx.Query("SELECT name FROM pragma_table_info('dashboards') WHERE name = 'connection_id'")
		if err != nil {
			return err
		}
		hasDashboardConnID := rows.Next()
		rows.Close()

		if hasDashboardConnID {
			// Drop the index on connection_id first, then drop the column
			if _, err := tx.Exec("DROP INDEX IF EXISTS idx_dashboards_connection"); err != nil {
				return fmt.Errorf("failed to drop idx_dashboards_connection: %w", err)
			}
			if _, err := tx.Exec("ALTER TABLE dashboards DROP COLUMN connection_id"); err != nil {
				return fmt.Errorf("failed to drop connection_id from dashboards: %w", err)
			}
		}

		return nil
	}
}

// migrateConnectionsIfNeeded migrates FileDB connections to SQLite on first run
func (a *App) migrateConnectionsIfNeeded(fileDB *repository.FileDB, sqlRepo *repository.ConnectionSQLiteRepository, keyring repository.Keyring) {
	// Check if already migrated
	connections, _ := sqlRepo.List()
	if len(connections) > 0 {
		return // Already has data, skip migration
	}

	// Read from FileDB
	oldRepo := repository.NewConnectionRepository(fileDB)
	oldConnections, err := oldRepo.List()
	if err != nil {
		log.Printf("No FileDB connections to migrate: %v", err)
		return
	}

	for _, old := range oldConnections {
		if err := sqlRepo.Create(&old); err != nil {
			log.Printf("Failed to migrate connection %s: %v", old.ID, err)
			continue
		}
		log.Printf("Migrated connection %s to SQLite", old.ID)
	}

	if len(oldConnections) > 0 {
		log.Printf("Successfully migrated %d connections from FileDB to SQLite", len(oldConnections))
	}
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
			APIKeyURL:       entry.APIKeyURL,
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
				updated := false
				// Update headers if they changed in the registry
				if e.CustomHeaders != config.CustomHeaders {
					e.CustomHeaders = config.CustomHeaders
					updated = true
				}
				// Update APIKeyURL if it changed in the registry
				if e.APIKeyURL != config.APIKeyURL {
					e.APIKeyURL = config.APIKeyURL
					updated = true
				}
				if updated {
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

// ==================== Chat Bindings ====================

// ListSessionGroups returns all sessions grouped by connection
func (a *App) ListSessionGroups() ([]model.SessionGroup, error) {
	return a.chatBindings.ListSessionGroups()
}

// SearchSessions searches sessions by name
func (a *App) SearchSessions(query string) ([]model.ChatSession, error) {
	return a.chatBindings.SearchSessions(query)
}

// CreateSession creates a new chat session
func (a *App) CreateSession(connectionID, firstMessage string) (*model.ChatSession, error) {
	return a.chatBindings.CreateSession(connectionID, firstMessage)
}

// GetSession retrieves a session by ID
func (a *App) GetSession(id string) (*model.ChatSession, error) {
	return a.chatBindings.GetSession(id)
}

// GetSessionMessages returns messages for a session with pagination
func (a *App) GetSessionMessages(sessionID string, offset, limit int) ([]model.ChatMessage, error) {
	return a.chatBindings.GetSessionMessages(sessionID, offset, limit)
}

// SendMessage adds a message to a session
func (a *App) SendMessage(sessionID, role, content, modelID, metadata string) (*model.ChatMessage, error) {
	return a.chatBindings.SendMessage(sessionID, role, content, modelID, metadata)
}

// DeleteSession soft-deletes a session
func (a *App) DeleteSession(id string) error {
	return a.chatBindings.DeleteSession(id)
}

// RenameSession updates a session's name
func (a *App) RenameSession(id, name string) error {
	return a.chatBindings.RenameSession(id, name)
}

// HasConnections checks if any connections exist
func (a *App) HasConnections() (bool, error) {
	return a.chatBindings.HasConnections()
}

// ==================== Settings Bindings ====================

// GetConfig returns the current configuration
func (a *App) GetConfig() (*model.AppConfigFile, error) {
	return a.settingsBindings.GetConfig()
}

// UpdateConfig updates the configuration and saves to file
func (a *App) UpdateConfig(cfg *model.AppConfigFile) error {
	return a.settingsBindings.UpdateConfig(cfg)
}

// UpdateTheme updates only theme settings
func (a *App) UpdateTheme(theme model.ThemeConfig) error {
	return a.settingsBindings.UpdateTheme(theme)
}

// UpdateLLM updates only LLM settings
func (a *App) UpdateLLM(llm model.LLMConfig) error {
	return a.settingsBindings.UpdateLLM(llm)
}

// UpdateSystem updates only system settings
func (a *App) UpdateSystem(system model.SystemConfig) error {
	return a.settingsBindings.UpdateSystem(system)
}

// ValidateConfig validates a configuration without saving
func (a *App) ValidateConfig(cfg *model.AppConfigFile) error {
	return a.settingsBindings.ValidateConfig(cfg)
}

// ==================== Export/Import Bindings ====================

// ExportData exports all data to a ZIP file
func (a *App) ExportData(outputDir string) (*chat.ExportResult, error) {
	return a.exportBindings.ExportData(outputDir)
}

// ImportData imports data from a ZIP file
func (a *App) ImportData(zipPath string) (*chat.ImportResult, error) {
	return a.exportBindings.ImportData(zipPath)
}

// ==================== Query Execution ====================

// ExecuteSQL executes a SQL query against a connection
func (a *App) ExecuteSQL(connectionID, query string) (*model.QueryResult, error) {
	conn, err := a.connectionSQLRepo.Get(connectionID)
	if err != nil {
		// Fallback to FileDB
		conn, err = a.connectionRepo.Get(connectionID)
		if err != nil {
			return nil, fmt.Errorf("connection not found: %w", err)
		}
	}

	password, err := a.keyring.Get(conn.KeyringKey)
	if err != nil {
		return nil, fmt.Errorf("failed to get password: %w", err)
	}

	dsn := buildDSN(*conn, password)

	dbConn, err := sql.Open(conn.DbType, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}
	defer dbConn.Close()

	if err := dbConn.Ping(); err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	rows, err := a.executor.Execute(dbConn, query)
	if err != nil {
		return nil, fmt.Errorf("query execution failed: %w", err)
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	var result [][]interface{}
	for rows.Next() {
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}
		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, err
		}
		result = append(result, values)
	}

	return &model.QueryResult{
		Columns:  columns,
		Rows:     result,
		RowCount: len(result),
	}, rows.Err()
}

// ==================== Dashboard Bindings ====================

// CreateDashboard creates a new dashboard
func (a *App) CreateDashboard(name, description string) (*model.Dashboard, error) {
	return a.dashboardBindings.CreateDashboard(name, description)
}

// ListAllDashboards returns all dashboards
func (a *App) ListAllDashboards() ([]model.Dashboard, error) {
	return a.dashboardBindings.ListAllDashboards()
}

// GetDashboard retrieves a dashboard by ID
func (a *App) GetDashboard(id string) (*model.DashboardDTO, error) {
	return a.dashboardBindings.GetDashboard(id)
}

// UpdateDashboard updates a dashboard
func (a *App) UpdateDashboard(id, name, description string) error {
	return a.dashboardBindings.UpdateDashboard(id, name, description)
}

// DeleteDashboard deletes a dashboard
func (a *App) DeleteDashboard(id string) error {
	return a.dashboardBindings.DeleteDashboard(id)
}

// PinSQLToDashboard pins a SQL query to a dashboard
func (a *App) PinSQLToDashboard(dashboardID, messageID, connectionID, title, chartType, sqlQuery string, config map[string]interface{}) (*model.PinnedChart, error) {
	return a.dashboardBindings.PinSQLToDashboard(dashboardID, messageID, connectionID, title, chartType, sqlQuery, config)
}

// UnpinChart removes a chart from a dashboard
func (a *App) UnpinChart(chartID string) error {
	return a.dashboardBindings.UnpinChart(chartID)
}

// UpdateDashboardLayout updates dashboard layout
func (a *App) UpdateDashboardLayout(dashboardID string, layout []model.LayoutItem) error {
	return a.dashboardBindings.UpdateDashboardLayout(dashboardID, layout)
}

// GetDashboardCharts returns charts for a dashboard
func (a *App) GetDashboardCharts(dashboardID string) ([]model.PinnedChart, error) {
	return a.dashboardBindings.GetDashboardCharts(dashboardID)
}

// ExecuteChartQuery executes a chart query
func (a *App) ExecuteChartQuery(chartID string) (*model.QueryResult, error) {
	return a.dashboardBindings.ExecuteChartQuery(chartID)
}

// SaveDashboardInputs saves dashboard inputs
func (a *App) SaveDashboardInputs(dashboardID string, inputs []model.DashboardInput) error {
	return a.dashboardBindings.SaveDashboardInputs(dashboardID, inputs)
}

// GetDashboardInputs returns dashboard inputs
func (a *App) GetDashboardInputs(dashboardID string) ([]model.DashboardInput, error) {
	return a.dashboardBindings.GetDashboardInputs(dashboardID)
}

// SetAutoRefresh sets auto-refresh for a dashboard
func (a *App) SetAutoRefresh(dashboardID string, enabled bool, intervalSeconds int) error {
	return a.dashboardBindings.SetAutoRefresh(dashboardID, enabled, intervalSeconds)
}

// ExtractInputFields extracts potential input fields from a SQL query
func (a *App) ExtractInputFields(sqlQuery string) ([]model.ExtractedFieldDTO, error) {
	return a.dashboardBindings.ExtractInputFields(sqlQuery)
}

// UpdateChartType updates the chart type of a pinned chart
func (a *App) UpdateChartType(chartID, chartType string) error {
	return a.dashboardBindings.UpdateChartType(chartID, chartType)
}

// GetSessionDraft retrieves the draft content for a session
func (a *App) GetSessionDraft(sessionID string) (string, error) {
	return a.chatBindings.GetSessionDraft(sessionID)
}

// SaveSessionDraft persists draft content for a session
func (a *App) SaveSessionDraft(sessionID, draft string) error {
	return a.chatBindings.SaveSessionDraft(sessionID, draft)
}

// ExecuteDashboardCharts executes all chart queries for a dashboard in a single batch call
func (a *App) ExecuteDashboardCharts(dashboardID string) ([]ChartQueryResult, error) {
	return a.dashboardBindings.ExecuteDashboardCharts(dashboardID)
}
