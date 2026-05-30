import { create } from 'zustand'

export interface Dashboard {
  id: string
  name: string
  description?: string
  connectionId?: string
  layout?: LayoutItem[]
  widgets?: Widget[]
  autoRefreshEnabled?: boolean
  autoRefreshIntervalSeconds?: number
}

export interface LayoutItem {
  i: string
  x: number
  y: number
  w: number
  h: number
}

export interface Widget {
  id: string
  widgetType: string
  title: string
  config: Record<string, any>
  position: {
    x: number
    y: number
    w: number
    h: number
  }
}

export interface PinnedChart {
  id: string
  dashboardId: string
  messageId: string
  title: string
  chartType: string
  sqlQuery: string
  configJson: string
  positionJson: string
}

export interface DashboardInput {
  id: string
  dashboardId: string
  fieldName: string
  inputType: 'dropdown' | 'date'
  label: string
  defaultValue?: string
  configJson: string
}

interface DashboardStore {
  dashboards: Dashboard[]
  activeDashboard: Dashboard | null
  charts: PinnedChart[]
  inputs: DashboardInput[]
  isLoading: boolean
  setDashboards: (dashboards: Dashboard[]) => void
  setActiveDashboard: (dashboard: Dashboard | null) => void
  setCharts: (charts: PinnedChart[]) => void
  setInputs: (inputs: DashboardInput[]) => void
  addChart: (chart: PinnedChart) => void
  removeChart: (chartId: string) => void
  addDashboard: (dashboard: Dashboard) => void
  removeDashboard: (dashboardId: string) => void
  setIsLoading: (loading: boolean) => void
}

export const useDashboardStore = create<DashboardStore>((set) => ({
  dashboards: [],
  activeDashboard: null,
  charts: [],
  inputs: [],
  isLoading: false,
  setDashboards: (dashboards) => set({ dashboards }),
  setActiveDashboard: (dashboard) => set({ activeDashboard: dashboard }),
  setCharts: (charts) => set({ charts }),
  setInputs: (inputs) => set({ inputs }),
  addChart: (chart) => set((state) => ({ charts: [...state.charts, chart] })),
  removeChart: (chartId) => set((state) => ({ charts: state.charts.filter((c) => c.id !== chartId) })),
  addDashboard: (dashboard) => set((state) => ({ dashboards: [...state.dashboards, dashboard] })),
  removeDashboard: (dashboardId) =>
    set((state) => ({
      dashboards: state.dashboards.filter((d) => d.id !== dashboardId),
      activeDashboard: state.activeDashboard?.id === dashboardId ? null : state.activeDashboard,
    })),
  setIsLoading: (loading) => set({ isLoading: loading }),
}))
