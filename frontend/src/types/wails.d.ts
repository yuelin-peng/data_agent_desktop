export {}

declare global {
  interface Window {
    go: {
      main: {
        App: {
          ConnectionList(): Promise<Array<{
            id: string
            name: string
            dbType: string
            host: string
            port?: number
            databaseName?: string
            username?: string
          }>>
          ConnectionCreate(profile: {
            id?: string
            name: string
            dbType: string
            host?: string
            port?: number
            databaseName?: string
            username?: string
            password?: string
          }): Promise<{
            id: string
            name: string
            dbType: string
            host: string
            port?: number
            databaseName?: string
            username?: string
          }>
          ConnectionTest(profile: {
            id?: string
            name: string
            dbType: string
            host?: string
            port?: number
            databaseName?: string
            username?: string
            password?: string
          }): Promise<{
            success: boolean
            message: string
            latencyMs: number
          }>
          ConnectionDelete(id: string): Promise<void>
          ConnectionGetSchema(id: string): Promise<{
            tables: Record<string, Array<{
              column: string
              dataType: string
              comment: string
            }>>
          }>
          QueryExecute(request: {
            connectionId: string
            naturalLanguage: string
            visualizationType?: string
          }): Promise<{
            sessionId: string
            sql: string
            status: string
            columns: string[]
            rows: any[][]
            visualizationType?: string
            executionTimeMs: number
          }>
          QueryReExecute(sessionID: string): Promise<{
            sessionId: string
            sql: string
            status: string
            columns: string[]
            rows: any[][]
            visualizationType?: string
            executionTimeMs: number
          }>
          QueryHistoryList(connectionID: string, limit: number): Promise<Array<{
            id: string
            naturalLanguage: string
            status: string
            createdAt: string
          }>>
          // Text2SQL bindings
          Text2SqlExecute(sessionId: string, connectionId: string, query: string): Promise<void>
          Text2SqlCancel(sessionId: string): Promise<void>
          Text2SqlLoadMore(sessionId: string, connectionId: string, sql: string, offset: number): Promise<void>
        }
      }
    }
    // Wails Events API
    EventsOn(eventName: string, callback: (data?: any) => void): () => void
    EventsOff(eventName: string): void
  }
}
