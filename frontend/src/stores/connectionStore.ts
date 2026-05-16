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
  setConnections: (connections: Connection[]) => void
  setActiveConnection: (connection: Connection | null) => void
  addConnection: (connection: Connection) => void
  removeConnection: (id: string) => void
}

export const useConnectionStore = create<ConnectionStore>((set) => ({
  connections: [],
  activeConnection: null,
  setConnections: (connections) => set({ connections }),
  setActiveConnection: (connection) => set({ activeConnection: connection }),
  addConnection: (connection) =>
    set((state) => ({ connections: [...state.connections, connection] })),
  removeConnection: (id) =>
    set((state) => ({
      connections: state.connections.filter((c) => c.id !== id),
    })),
}))
