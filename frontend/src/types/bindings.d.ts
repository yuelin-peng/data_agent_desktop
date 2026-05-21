// Type declarations for Wails v3 generated bindings
// Run `wails3 generate bindings ./...` to regenerate

declare module './bindings/github.com/dataagent/desktop/internal/app/app.js' {
  export function ConnectionList(): Promise<any[]>
  export function ConnectionCreate(profile: { id?: string; name: string; dbType: string; host?: string; port?: number; databaseName?: string; username?: string; password?: string }): Promise<any>
  export function ConnectionTest(profile: { id?: string; name: string; dbType: string; host?: string; port?: number; databaseName?: string; username?: string; password?: string }): Promise<any>
  export function ConnectionDelete(id: string): Promise<void>
  export function ConnectionGetSchema(id: string): Promise<any>
  export function QueryExecute(request: any): Promise<any>
  export function QueryReExecute(sessionID: string): Promise<any>
  export function QueryHistoryList(connectionID: string, limit: number): Promise<any[]>
  export function Text2SqlExecute(sessionID: string, connectionID: string, query: string): Promise<void>
  export function Text2SqlCancel(sessionID: string): Promise<void>
  export function Text2SqlLoadMore(sessionID: string, connectionID: string, sql: string, offset: number): Promise<void>
  export function SystemStatus(): Promise<any>
  export function SystemGetConfig(key: string): Promise<string>
  export function SystemSetConfig(key: string, value: string): Promise<void>
  export function SystemPurgeCache(connectionID: string): Promise<void>
  export function DashboardList(): Promise<any[]>
  export function DashboardCreate(name: string, description: string): Promise<any>
  export function DashboardGet(id: string): Promise<any>
  export function DashboardUpdate(dashboard: any): Promise<any>
  export function DashboardDelete(id: string): Promise<void>
  export function DashboardAddWidget(dashboardID: string, widget: any): Promise<any>
  export function DashboardRemoveWidget(dashboardID: string, widgetID: string): Promise<any>
  export function AliasList(connectionID: string): Promise<any[]>
  export function AliasCreate(alias: any): Promise<any>
  export function AliasDelete(id: string): Promise<void>
  export function MetricList(connectionID: string): Promise<any[]>
  export function MetricCreate(metric: any): Promise<any>
  export function MetricDelete(id: string): Promise<void>
  export function KnowledgeDocumentList(): Promise<any[]>
  export function KnowledgeDocumentUpload(filename: string, content: string): Promise<any>
  export function KnowledgeDocumentDelete(id: string): Promise<void>
  export function ExportChartAsImage(sessionID: string, format: string): Promise<any>
  export function ExportDashboardAsPDF(dashboardID: string): Promise<any>
}

declare module './bindings/github.com/dataagent/desktop/internal/model/models.js' {
  // Model types - add as needed
  export const ConnectionProfileDTO: any
  export const QueryRequestDTO: any
  export const QueryResultDTO: any
}

declare module '@wailsio/runtime' {
  export const Events: {
    On(eventName: string, callback: (data?: any) => void): () => void
    Off(eventName: string): void
    OffAll(): void
    Emit(eventName: string, data?: any): void
    Once(eventName: string, callback: (data?: any) => void): () => void
    OnMultiple(eventName: string, callback: (data?: any) => void, maxCalls: number): () => void
  }
  export const Call: {
    ByID(id: number, ...args: any[]): Promise<any>
    ByName(name: string, ...args: any[]): Promise<any>
  }
  export const Window: any
  export const Application: any
  export const Dialogs: any
  export const Clipboard: any
  export const Screens: any
  export const System: any
  export const Browser: any
  export const Flags: any
  export const Create: any
  export const WML: any
  export const IOS: any
  export const clientId: string
  export const objectNames: any
}
