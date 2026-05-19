import { create } from 'zustand'

interface Connection {
  id: string
  name: string
  dbType: string
  host: string
  port?: number
  databaseName?: string
  username?: string
}

interface ConnectionStore {
  connections: Connection[]
  activeConnection: Connection | null
  isLoading: boolean
  setConnections: (connections: Connection[]) => void
  setActiveConnection: (connection: Connection | null) => void
  setIsLoading: (loading: boolean) => void
}

export const useConnectionStore = create<ConnectionStore>((set) => ({
  connections: [],
  activeConnection: null,
  isLoading: false,
  setConnections: (connections) => set({ connections }),
  setActiveConnection: (connection) => set({ activeConnection: connection }),
  setIsLoading: (loading) => set({ isLoading: loading }),
}))
