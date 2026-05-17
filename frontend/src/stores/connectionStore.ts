import { create } from 'zustand'
// @ts-ignore - Wails v3 generated bindings don't have TS declarations
import * as AppBinding from '../../bindings/github.com/dataagent/desktop/internal/app'

export interface Connection {
  id: string
  name: string
  dbType: string
  host: string
  port?: number
  databaseName?: string
  username?: string
  password?: string
}

export interface ConnectionTestResult {
  success: boolean
  message: string
  latencyMs: number
}

interface ConnectionStore {
  connections: Connection[]
  activeConnection: Connection | null
  testResult: ConnectionTestResult | null
  isTesting: boolean
  setConnections: (connections: Connection[]) => void
  setActiveConnection: (connection: Connection | null) => void
  addConnection: (connection: Connection) => void
  removeConnection: (id: string) => void
  setTestResult: (result: ConnectionTestResult | null) => void
  setIsTesting: (testing: boolean) => void
  testConnection: (connection: Connection) => Promise<ConnectionTestResult>
}

export const useConnectionStore = create<ConnectionStore>((set) => ({
  connections: [],
  activeConnection: null,
  testResult: null,
  isTesting: false,

  setConnections: (connections) => set({ connections }),
  setActiveConnection: (connection) => set({ activeConnection: connection }),

  addConnection: (connection) =>
    set((state) => ({ connections: [...state.connections, connection] })),

  removeConnection: (id) =>
    set((state) => ({
      connections: state.connections.filter((c) => c.id !== id),
    })),

  setTestResult: (result) => set({ testResult: result }),
  setIsTesting: (isTesting) => set({ isTesting }),

  testConnection: async (connection: Connection) => {
    set({ isTesting: true, testResult: null })

    try {
      // Call actual Wails v3 backend binding
      const result = await AppBinding.App.ConnectionTest({
        id: connection.id || '',
        name: connection.name || '',
        dbType: connection.dbType,
        host: connection.host,
        port: connection.port || 0,
        databaseName: connection.databaseName || '',
        username: connection.username || '',
        password: connection.password || '',
      })

      const testResult: ConnectionTestResult = {
        success: result.success,
        message: result.message,
        latencyMs: result.latencyMs,
      }

      set({ testResult, isTesting: false })
      return testResult
    } catch (error) {
      const errorResult: ConnectionTestResult = {
        success: false,
        message: error instanceof Error ? error.message : 'Connection test failed',
        latencyMs: 0,
      }
      set({ testResult: errorResult, isTesting: false })
      return errorResult
    }
  },
}))
