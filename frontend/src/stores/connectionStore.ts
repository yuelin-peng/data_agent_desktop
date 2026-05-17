import { create } from 'zustand'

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
      // In production, this would call the Wails backend binding:
      // const result = await window.go.app.App.ConnectionTest({...})
      // Simulated test for now
      await new Promise((resolve) => setTimeout(resolve, 1500))

      const simulatedResult: ConnectionTestResult = {
        success: true,
        message: `Connected to ${connection.dbType} at ${connection.host}${connection.port ? ':' + connection.port : ''}`,
        latencyMs: Math.floor(Math.random() * 100) + 20,
      }

      set({ testResult: simulatedResult, isTesting: false })
      return simulatedResult
    } catch (error) {
      const errorResult: ConnectionTestResult = {
        success: false,
        message: error instanceof Error ? error.message : 'Connection failed',
        latencyMs: 0,
      }
      set({ testResult: errorResult, isTesting: false })
      return errorResult
    }
  },
}))
