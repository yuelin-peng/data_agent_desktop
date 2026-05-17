# IPC Contract: Main ↔ Renderer Process

Electron's ContextBridge exposes a typed API surface between the main process (Node.js backend) and the renderer process (React UI). All IPC channels are prefixed with `da:` (DataAgent).

## Type Definitions

```typescript
// src/shared/types.ts

// ==================== LLM ====================
export interface LlmProviderConfig {
  id: string;
  name: string;
  providerType: 'openai' | 'anthropic' | 'ollama' | 'deepseek' | 'custom';
  baseUrl: string;
  modelName: string;
  temperature: number;
  // apiKey is NEVER exposed to renderer; stored encrypted in main
}

export interface LlmGenerateRequest {
  providerId: string;
  messages: ChatMessage[];
  stream?: boolean;
}

export interface LlmStreamChunk {
  content: string;
  done: boolean;
}

// ==================== MCP ====================
export interface McpServerConfig {
  id: string;
  name: string;
  transportType: 'stdio' | 'sse';
  command?: string;
  args?: string[];
  env?: Record<string, string>;
  sseUrl?: string;
}

export type McpServerStatus = 'connected' | 'disconnected' | 'error';

export interface McpServerState extends McpServerConfig {
  status: McpServerStatus;
  lastError?: string;
}

export interface McpTool {
  name: string;
  description: string;
  inputSchema: object;
}

export interface McpResource {
  uri: string;
  name: string;
  mimeType?: string;
}

// ==================== Chat ====================
export interface ChatMessage {
  id: string;
  role: 'user' | 'assistant' | 'system';
  content: string;
  sqlCardId?: string;
  createdAt: number;
}

export interface SqlCard {
  id: string;
  sql: string;
  title: string;
  explanation?: string;
  executionStatus: 'pending' | 'success' | 'error' | 'blocked';
  executionTimeMs?: number;
  rowCount?: number;
}

export interface QueryResult {
  columns: string[];
  rows: (string | number | null)[][];
}

export interface ChatRequest {
  sessionId: string;
  connectionId: string;
  providerId: string;
  naturalLanguage: string;
}

export interface ChatResponse {
  message: ChatMessage;
  sqlCard?: SqlCard;
}

// ==================== Dashboard ====================
export interface Dashboard {
  id: string;
  name: string;
  description?: string;
  layout: GridLayoutItem[];
}

export interface GridLayoutItem {
  i: string; // widget id
  x: number;
  y: number;
  w: number;
  h: number;
}

export interface Widget {
  id: string;
  dashboardId: string;
  sqlCardId: string;
  title: string;
  viewMode: 'table' | 'bar' | 'line' | 'pie' | 'kpi';
  position: GridLayoutItem;
  config?: ChartConfig;
}

export interface ChartConfig {
  xAxisColumn?: string;
  yAxisColumn?: string;
  aggregation?: 'sum' | 'avg' | 'count' | 'max' | 'min';
  color?: string;
}

// ==================== Database ====================
export interface DbConnection {
  id: string;
  name: string;
  dbType: 'mysql' | 'postgres' | 'sqlserver' | 'sqlite';
  host: string;
  port: number;
  databaseName: string;
  username: string;
  // password is NEVER exposed to renderer
}

export interface ConnectionTestResult {
  success: boolean;
  message: string;
  latencyMs: number;
}

export interface SchemaInfo {
  tableName: string;
  columnName: string;
  dataType: string;
  comment?: string;
}

// ==================== Share ====================
export interface ShareImageRequest {
  elementSelector: string;
  mode: 'viewport' | 'fullpage';
  style: {
    padding: number;
    gradient: string;
    shadow: string;
    borderRadius: number;
  };
  includeWatermark: boolean;
  format: 'png' | 'jpeg';
}

export interface ShareImageResult {
  blob: Uint8Array;
  width: number;
  height: number;
}

// ==================== App ====================
export interface AppState {
  version: string;
  defaultProviderId?: string;
  theme: 'light';
}

export interface AuditLogEntry {
  id: string;
  sqlCardId: string;
  eventType: string;
  details: object;
  createdAt: number;
}
```

## IPC Channels

### `da:llm`

| Method | Direction | Signature | Description |
|--------|-----------|-----------|-------------|
| `listProviders` | Renderer→Main | `() => LlmProviderConfig[]` | List all configured LLM providers (without API keys) |
| `createProvider` | Renderer→Main | `(config: Omit<LlmProviderConfig, 'id'>, apiKey: string) => LlmProviderConfig` | Create new provider (apiKey encrypted in main) |
| `updateProvider` | Renderer→Main | `(id: string, config: Partial<LlmProviderConfig>, apiKey?: string) => LlmProviderConfig` | Update provider config |
| `deleteProvider` | Renderer→Main | `(id: string) => void` | Delete provider |
| `setDefaultProvider` | Renderer→Main | `(id: string) => void` | Set active default provider |
| `generateStream` | Renderer→Main | `(request: LlmGenerateRequest) => void` | Initiate streaming generation |
| `onStreamChunk` | Main→Renderer | `(chunk: LlmStreamChunk) => void` | Streaming response chunks |

### `da:mcp`

| Method | Direction | Signature | Description |
|--------|-----------|-----------|-------------|
| `listServers` | Renderer→Main | `() => McpServerState[]` | List all MCP servers with live status |
| `addServer` | Renderer→Main | `(config: McpServerConfig) => McpServerState` | Add and connect new MCP server |
| `updateServer` | Renderer→Main | `(id: string, config: Partial<McpServerConfig>) => McpServerState` | Update server config |
| `deleteServer` | Renderer→Main | `(id: string) => void` | Disconnect and remove server |
| `listTools` | Renderer→Main | `(serverId: string) => McpTool[]` | List available tools from server |
| `listResources` | Renderer→Main | `(serverId: string) => McpResource[]` | List available resources from server |
| `onStatusChange` | Main→Renderer | `(serverId: string, status: McpServerStatus, error?: string) => void` | Live status updates |

### `da:chat`

| Method | Direction | Signature | Description |
|--------|-----------|-----------|-------------|
| `createSession` | Renderer→Main | `(connectionId: string, providerId: string) => ChatSession` | Start new chat session |
| `listSessions` | Renderer→Main | `(limit?: number) => ChatSession[]` | List recent sessions |
| `getSession` | Renderer→Main | `(sessionId: string) => ChatSession` | Get session with messages |
| `deleteSession` | Renderer→Main | `(sessionId: string) => void` | Delete session |
| `sendMessage` | Renderer→Main | `(request: ChatRequest) => void` | Send user message, trigger LLM |
| `onMessage` | Main→Renderer | `(message: ChatMessage) => void` | New message from assistant |
| `onSqlCard` | Main→Renderer | `(sqlCard: SqlCard) => void` | SQL card generated |
| `executeSql` | Renderer→Main | `(sqlCardId: string) => QueryResult` | Execute SQL and return results |
| `editSql` | Renderer→Main | `(sqlCardId: string, newSql: string) => SqlCard` | Manual SQL edit |
| `pinToDashboard` | Renderer→Main | `(sqlCardId: string, dashboardId?: string) => Dashboard` | Pin query to dashboard |

### `da:dashboard`

| Method | Direction | Signature | Description |
|--------|-----------|-----------|-------------|
| `listDashboards` | Renderer→Main | `() => Dashboard[]` | List all dashboards |
| `createDashboard` | Renderer→Main | `(name: string, description?: string) => Dashboard` | Create new dashboard |
| `renameDashboard` | Renderer→Main | `(id: string, name: string) => Dashboard` | Rename dashboard |
| `deleteDashboard` | Renderer→Main | `(id: string) => void` | Delete dashboard and widgets |
| `getDashboard` | Renderer→Main | `(id: string) => { dashboard: Dashboard; widgets: Widget[] }` | Get dashboard with widgets |
| `updateLayout` | Renderer→Main | `(dashboardId: string, layout: GridLayoutItem[]) => void` | Update widget positions |
| `updateWidget` | Renderer→Main | `(widget: Partial<Widget> & { id: string }) => Widget` | Update widget config |
| `deleteWidget` | Renderer→Main | `(widgetId: string) => void` | Remove widget from dashboard |
| `toggleViewMode` | Renderer→Main | `(widgetId: string, viewMode: Widget['viewMode']) => Widget` | Change widget visualization |

### `da:db`

| Method | Direction | Signature | Description |
|--------|-----------|-----------|-------------|
| `listConnections` | Renderer→Main | `() => DbConnection[]` | List connections (no passwords) |
| `createConnection` | Renderer→Main | `(config: Omit<DbConnection, 'id'>, password: string) => DbConnection` | Create connection |
| `updateConnection` | Renderer→Main | `(id: string, config: Partial<DbConnection>, password?: string) => DbConnection` | Update connection |
| `deleteConnection` | Renderer→Main | `(id: string) => void` | Delete connection |
| `testConnection` | Renderer→Main | `(id: string) => ConnectionTestResult` | Test connectivity |
| `getSchema` | Renderer→Main | `(connectionId: string) => SchemaInfo[]` | Get cached schema |
| `refreshSchema` | Renderer→Main | `(connectionId: string) => SchemaInfo[]` | Re-harvest schema from DB |

### `da:share`

| Method | Direction | Signature | Description |
|--------|-----------|-----------|-------------|
| `captureImage` | Renderer→Main | `(request: ShareImageRequest) => ShareImageResult` | Capture DOM element as image |
| `saveToFile` | Renderer→Main | `(blob: Uint8Array, format: 'png' | 'jpeg') => string` | Save blob to user-selected path |
| `copyToClipboard` | Renderer→Main | `(blob: Uint8Array) => void` | Copy image to system clipboard |

### `da:app`

| Method | Direction | Signature | Description |
|--------|-----------|-----------|-------------|
| `getState` | Renderer→Main | `() => AppState` | Get app version and config |
| `getAuditLogs` | Renderer→Main | `(limit?: number) => AuditLogEntry[]` | Get security audit trail |
| `exportDashboard` | Renderer→Main | `(dashboardId: string) => string` | Export dashboard as JSON string |
| `importDashboard` | Renderer→Main | `(json: string) => Dashboard` | Import dashboard from JSON |
| `onThemeChange` | Main→Renderer | `(theme: string) => void` | Theme update events |
| `onError` | Main→Renderer | `(error: { code: string; message: string }) => void` | Global error notifications |
```
