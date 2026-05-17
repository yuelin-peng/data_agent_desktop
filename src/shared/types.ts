// ==================== LLM ====================
export interface LlmProviderConfig {
  id: string
  name: string
  providerType: 'openai' | 'anthropic' | 'ollama' | 'deepseek' | 'kimi' | 'custom'
  baseUrl: string
  modelName: string
  temperature: number
  isDefault?: boolean
}

export interface ChatMessageType {
  id: string
  role: 'user' | 'assistant' | 'system'
  content: string
  sqlCardId?: string
  createdAt: number
}

export interface LlmGenerateRequest {
  providerId: string
  messages: ChatMessageType[]
  stream?: boolean
}

export interface LlmStreamChunk {
  content: string
  done: boolean
}

// ==================== MCP ====================
export interface McpServerConfig {
  id: string
  name: string
  transportType: 'stdio' | 'sse'
  command?: string
  args?: string[]
  env?: Record<string, string>
  sseUrl?: string
}

export type McpServerStatus = 'connected' | 'disconnected' | 'error'

export interface McpServerState extends McpServerConfig {
  status: McpServerStatus
  lastError?: string
}

export interface McpTool {
  name: string
  description: string
  inputSchema: object
}

export interface McpResource {
  uri: string
  name: string
  mimeType?: string
}

// ==================== Chat ====================
export interface SqlCard {
  id: string
  sql: string
  title: string
  explanation?: string
  executionStatus: 'pending' | 'success' | 'error' | 'blocked'
  executionTimeMs?: number
  rowCount?: number
  pinnedToDashboardId?: string
}

export interface QueryResult {
  columns: string[]
  rows: (string | number | null)[][]
}

export interface ChatRequest {
  sessionId: string
  connectionId: string
  providerId: string
  naturalLanguage: string
}

export interface ChatResponse {
  message: ChatMessageType
  sqlCard?: SqlCard
}

export interface ChatSession {
  id: string
  title: string
  connectionId: string
  llmProviderId: string
  createdAt: number
  updatedAt: number
}

// ==================== Dashboard ====================
export interface GridLayoutItem {
  i: string
  x: number
  y: number
  w: number
  h: number
}

export interface DashboardType {
  id: string
  name: string
  description?: string
  layout: GridLayoutItem[]
}

export interface WidgetType {
  id: string
  dashboardId: string
  sqlCardId: string
  title: string
  viewMode: 'table' | 'bar' | 'line' | 'pie' | 'kpi'
  position: GridLayoutItem
  config?: ChartConfig
}

export interface ChartConfig {
  xAxisColumn?: string
  yAxisColumn?: string
  aggregation?: 'sum' | 'avg' | 'count' | 'max' | 'min'
  color?: string
}

// ==================== Database ====================
export interface DbConnection {
  id: string
  name: string
  dbType: 'mysql' | 'postgres' | 'sqlserver' | 'sqlite'
  host: string
  port: number
  databaseName: string
  username: string
}

export interface ConnectionTestResult {
  success: boolean
  message: string
  latencyMs: number
}

export interface SchemaInfo {
  tableName: string
  columnName: string
  dataType: string
  comment?: string
}

// ==================== Share ====================
export interface ShareImageRequest {
  elementSelector: string
  mode: 'viewport' | 'fullpage'
  style: {
    padding: number
    gradient: string
    shadow: string
    borderRadius: number
  }
  includeWatermark: boolean
  format: 'png' | 'jpeg'
}

export interface ShareImageResult {
  blob: Uint8Array
  width: number
  height: number
}

// ==================== App ====================
export interface AppState {
  version: string
  defaultProviderId?: string
  theme: 'light'
}

export interface AuditLogEntry {
  id: string
  sqlCardId: string
  eventType: string
  details: object
  createdAt: number
}

// ==================== IPC API ====================
export interface WindowAPI {
  minimize: () => Promise<void>
  maximize: () => Promise<void>
  close: () => Promise<void>
  isMaximized: () => Promise<boolean>
  onMaximizeChange: (callback: (maximized: boolean) => void) => () => void
}

export interface AppEvents {
  onNewChat: (callback: () => void) => () => void
  onNewDashboard: (callback: () => void) => () => void
}

export interface ElectronAPI {
  llm: {
    listProviders: () => Promise<LlmProviderConfig[]>
    createProvider: (config: Omit<LlmProviderConfig, 'id'>, apiKey: string) => Promise<LlmProviderConfig>
    updateProvider: (id: string, config: Partial<LlmProviderConfig>, apiKey?: string) => Promise<LlmProviderConfig>
    deleteProvider: (id: string) => Promise<void>
    setDefaultProvider: (id: string) => Promise<void>
    generateStream: (request: LlmGenerateRequest) => Promise<void>
    onStreamChunk: (callback: (chunk: LlmStreamChunk) => void) => () => void
  }
  mcp: {
    listServers: () => Promise<McpServerState[]>
    addServer: (config: McpServerConfig) => Promise<McpServerState>
    updateServer: (id: string, config: Partial<McpServerConfig>) => Promise<McpServerState>
    deleteServer: (id: string) => Promise<void>
    listTools: (serverId: string) => Promise<McpTool[]>
    listResources: (serverId: string) => Promise<McpResource[]>
    onStatusChange: (callback: (serverId: string, status: McpServerStatus, error?: string) => void) => () => void
  }
  chat: {
    createSession: (connectionId: string, providerId: string) => Promise<ChatSession>
    listSessions: (limit?: number) => Promise<ChatSession[]>
    getSession: (sessionId: string) => Promise<ChatSession & { messages: ChatMessageType[] }>
    deleteSession: (sessionId: string) => Promise<void>
    sendMessage: (request: ChatRequest) => Promise<void>
    onMessage: (callback: (message: ChatMessageType) => void) => () => void
    onSqlCard: (callback: (sqlCard: SqlCard) => void) => () => void
    executeSql: (sqlCardId: string) => Promise<QueryResult>
    editSql: (sqlCardId: string, newSql: string) => Promise<SqlCard>
    pinToDashboard: (sqlCardId: string, dashboardId?: string) => Promise<DashboardType>
  }
  dashboard: {
    listDashboards: () => Promise<DashboardType[]>
    createDashboard: (name: string, description?: string) => Promise<DashboardType>
    renameDashboard: (id: string, name: string) => Promise<DashboardType>
    deleteDashboard: (id: string) => Promise<void>
    getDashboard: (id: string) => Promise<{ dashboard: DashboardType; widgets: WidgetType[] }>
    updateLayout: (dashboardId: string, layout: GridLayoutItem[]) => Promise<void>
    updateWidget: (widget: Partial<WidgetType> & { id: string }) => Promise<WidgetType>
    deleteWidget: (widgetId: string) => Promise<void>
    toggleViewMode: (widgetId: string, viewMode: WidgetType['viewMode']) => Promise<WidgetType>
  }
  db: {
    listConnections: () => Promise<DbConnection[]>
    createConnection: (config: Omit<DbConnection, 'id'>, password: string) => Promise<DbConnection>
    updateConnection: (id: string, config: Partial<DbConnection>, password?: string) => Promise<DbConnection>
    deleteConnection: (id: string) => Promise<void>
    testConnection: (id: string) => Promise<ConnectionTestResult>
    testConnectionConfig: (config: Omit<DbConnection, 'id'>, password: string) => Promise<ConnectionTestResult>
    getSchema: (connectionId: string) => Promise<SchemaInfo[]>
    refreshSchema: (connectionId: string) => Promise<SchemaInfo[]>
  }
  share: {
    captureImage: (request: ShareImageRequest) => Promise<ShareImageResult>
    saveToFile: (blob: Uint8Array, format: 'png' | 'jpeg') => Promise<string>
    copyToClipboard: (blob: Uint8Array) => Promise<void>
  }
  app: {
    getState: () => Promise<AppState>
    getAuditLogs: (limit?: number) => Promise<AuditLogEntry[]>
    exportDashboard: (dashboardId: string) => Promise<string>
    importDashboard: (json: string) => Promise<DashboardType>
    onThemeChange: (callback: (theme: string) => void) => () => void
    onError: (callback: (error: { code: string; message: string }) => void) => () => void
  }
  window: WindowAPI
  events: AppEvents
}

declare global {
  interface Window {
    electron: ElectronAPI
  }
}
