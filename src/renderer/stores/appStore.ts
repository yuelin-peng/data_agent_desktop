import { create } from 'zustand'

interface AppState {
  activeWorkspace: 'chat' | 'dashboard' | 'settings' | 'mcp'
  sidebarCollapsed: boolean
  theme: 'light'
  setActiveWorkspace: (workspace: AppState['activeWorkspace']) => void
  toggleSidebar: () => void
}

export const useAppStore = create<AppState>((set) => ({
  activeWorkspace: 'chat',
  sidebarCollapsed: false,
  theme: 'light',
  setActiveWorkspace: (workspace) => set({ activeWorkspace: workspace }),
  toggleSidebar: () => set((state) => ({ sidebarCollapsed: !state.sidebarCollapsed }))
}))
