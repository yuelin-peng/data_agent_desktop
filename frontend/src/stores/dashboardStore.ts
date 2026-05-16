import { create } from 'zustand'

interface Dashboard {
  id: string
  name: string
  description?: string
  layout: any[]
  widgets: any[]
}

interface DashboardStore {
  dashboards: Dashboard[]
  activeDashboard: Dashboard | null
  setDashboards: (dashboards: Dashboard[]) => void
  setActiveDashboard: (dashboard: Dashboard | null) => void
  addDashboard: (dashboard: Dashboard) => void
  updateDashboard: (dashboard: Dashboard) => void
}

export const useDashboardStore = create<DashboardStore>((set) => ({
  dashboards: [],
  activeDashboard: null,
  setDashboards: (dashboards) => set({ dashboards }),
  setActiveDashboard: (dashboard) => set({ activeDashboard: dashboard }),
  addDashboard: (dashboard) =>
    set((state) => ({ dashboards: [...state.dashboards, dashboard] })),
  updateDashboard: (dashboard) =>
    set((state) => ({
      dashboards: state.dashboards.map((d) =>
        d.id === dashboard.id ? dashboard : d
      ),
    })),
}))
