import React, { useState, useEffect, useCallback } from 'react'
import { Layout, Layouts, Responsive, WidthProvider } from 'react-grid-layout'
import { RefreshCw, Settings, Pin, Trash2, Plus } from 'lucide-react'
import { useDashboardStore } from '../stores/dashboardStore'
import * as App from '../lib/bindings'

const ResponsiveGridLayout = WidthProvider(Responsive)

interface DashboardPageProps {
  dashboardId?: string
}

/** Map a PinnedChart from Go (PascalCase) to UI-friendly camelCase */
function mapChart(c: any) {
  return {
    id: c.ID,
    dashboardId: c.DashboardID,
    messageId: c.MessageID,
    title: c.Title,
    chartType: c.ChartType,
    sqlQuery: c.SQLQuery,
    configJson: c.ConfigJSON,
    positionJson: c.PositionJSON,
  }
}

export const DashboardPage: React.FC<DashboardPageProps> = ({ dashboardId }) => {
  const { activeDashboard, setActiveDashboard, charts, setCharts, inputs, setInputs, setIsLoading } = useDashboardStore()
  const [layouts, setLayouts] = useState<Layouts>({})
  const [refreshInterval, setRefreshInterval] = useState<ReturnType<typeof setInterval> | null>(null)
  const [showCreateModal, setShowCreateModal] = useState(false)
  const [newDashboardName, setNewDashboardName] = useState('')

  const loadDashboard = useCallback(async () => {
    if (!dashboardId) return
    setIsLoading(true)
    try {
      const dashboard = await App.GetDashboard(dashboardId)
      setActiveDashboard(dashboard)
      if (dashboard?.layout) {
        setLayouts({ lg: dashboard.layout })
      }
      const chartList = await App.GetDashboardCharts(dashboardId)
      // Go PinnedChart uses PascalCase fields (ID, Title, SQLQuery) — map to camelCase
      setCharts((chartList || []).map(mapChart))
      const inputList = await App.GetDashboardInputs(dashboardId)
      setInputs(inputList || [])
    } catch (err) {
      console.error('Failed to load dashboard:', err)
    } finally {
      setIsLoading(false)
    }
  }, [dashboardId, setActiveDashboard, setCharts, setInputs, setIsLoading])

  useEffect(() => {
    loadDashboard()
  }, [loadDashboard])

  // Auto-refresh
  useEffect(() => {
    if (refreshInterval) {
      clearInterval(refreshInterval)
    }
    if (activeDashboard?.autoRefreshEnabled && activeDashboard?.autoRefreshIntervalSeconds) {
      const interval = setInterval(() => {
        loadDashboard()
      }, activeDashboard.autoRefreshIntervalSeconds * 1000)
      setRefreshInterval(interval)
    }
    return () => {
      if (refreshInterval) clearInterval(refreshInterval)
    }
  }, [activeDashboard?.autoRefreshEnabled, activeDashboard?.autoRefreshIntervalSeconds])

  const handleLayoutChange = async (currentLayout: Layout[]) => {
    if (!dashboardId) return
    try {
      await App.UpdateDashboardLayout(dashboardId, currentLayout)
    } catch (err) {
      console.error('Failed to update layout:', err)
    }
  }

  const handleRefresh = () => {
    loadDashboard()
  }

  const handleDeleteChart = async (chartId: string) => {
    try {
      await App.UnpinChart(chartId)
      setCharts(charts.filter((c: any) => c.id !== chartId))
    } catch (err) {
      console.error('Failed to unpin chart:', err)
    }
  }

  const handleCreateDashboard = async () => {
    if (!newDashboardName.trim()) return
    try {
      await App.CreateDashboard(newDashboardName.trim(), '', '')
      setShowCreateModal(false)
      setNewDashboardName('')
    } catch (err) {
      console.error('Failed to create dashboard:', err)
    }
  }

  if (!dashboardId) {
    return (
      <div className="flex h-full items-center justify-center bg-gray-50 dark:bg-gray-950">
        <div className="text-center">
          <h2 className="text-xl font-semibold text-gray-700 dark:text-gray-300 mb-4">No Dashboard Selected</h2>
          <button
            onClick={() => setShowCreateModal(true)}
            className="flex items-center gap-2 px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition mx-auto"
          >
            <Plus size={18} />
            Create Dashboard
          </button>
        </div>
        {showCreateModal && (
          <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
            <div className="bg-white dark:bg-gray-900 rounded-xl p-6 w-96 shadow-xl">
              <h3 className="text-lg font-semibold mb-4">Create Dashboard</h3>
              <input
                type="text"
                placeholder="Dashboard name"
                value={newDashboardName}
                onChange={(e) => setNewDashboardName(e.target.value)}
                className="w-full px-3 py-2 border border-gray-300 dark:border-gray-700 rounded-lg mb-4 dark:bg-gray-800 dark:text-gray-200"
                onKeyDown={(e) => e.key === 'Enter' && handleCreateDashboard()}
              />
              <div className="flex gap-2 justify-end">
                <button
                  onClick={() => setShowCreateModal(false)}
                  className="px-4 py-2 text-gray-600 dark:text-gray-400 hover:bg-gray-100 dark:hover:bg-gray-800 rounded-lg"
                >
                  Cancel
                </button>
                <button
                  onClick={handleCreateDashboard}
                  className="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700"
                >
                  Create
                </button>
              </div>
            </div>
          </div>
        )}
      </div>
    )
  }

  return (
    <div className="flex h-full flex-col bg-gray-50 dark:bg-gray-950">
      {/* Dashboard Header */}
      <div className="sticky top-0 z-10 flex items-center justify-between border-b border-gray-200 dark:border-gray-800 bg-white dark:bg-gray-900 px-6 py-3 shadow-sm">
        <div className="flex items-center gap-3">
          <h1 className="text-lg font-semibold text-gray-800 dark:text-gray-200">
            {activeDashboard?.name || 'Dashboard'}
          </h1>
          {activeDashboard?.description && (
            <span className="text-sm text-gray-500 dark:text-gray-400">{activeDashboard.description}</span>
          )}
        </div>
        <div className="flex items-center gap-2">
          <button
            onClick={handleRefresh}
            className="p-2 text-gray-500 hover:text-blue-600 hover:bg-blue-50 dark:hover:bg-blue-900/20 rounded-lg transition"
            title="Refresh"
          >
            <RefreshCw size={18} />
          </button>
          <button
            className="p-2 text-gray-500 hover:text-gray-700 dark:hover:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-800 rounded-lg transition"
            title="Settings"
          >
            <Settings size={18} />
          </button>
        </div>
      </div>

      {/* Dashboard Inputs */}
      {inputs.length > 0 && (
        <div className="px-6 py-3 border-b border-gray-200 dark:border-gray-800 bg-white dark:bg-gray-900">
          <div className="flex items-center gap-4">
            {inputs.map((input: any) => (
              <div key={input.id} className="flex items-center gap-2">
                <label className="text-sm text-gray-600 dark:text-gray-400">{input.label}</label>
                {input.inputType === 'dropdown' ? (
                  <select className="px-3 py-1.5 border border-gray-300 dark:border-gray-700 rounded-lg text-sm dark:bg-gray-800 dark:text-gray-200">
                    <option value="">Select...</option>
                  </select>
                ) : (
                  <input
                    type="date"
                    defaultValue={input.defaultValue}
                    className="px-3 py-1.5 border border-gray-300 dark:border-gray-700 rounded-lg text-sm dark:bg-gray-800 dark:text-gray-200"
                  />
                )}
              </div>
            ))}
          </div>
        </div>
      )}

      {/* Dashboard Grid */}
      <div className="flex-1 overflow-auto p-6">
        {charts.length === 0 ? (
          <div className="flex h-full items-center justify-center text-gray-400 dark:text-gray-600">
            <div className="text-center">
              <Pin size={48} className="mx-auto mb-4 text-gray-300 dark:text-gray-700" />
              <h3 className="text-lg font-medium text-gray-600 dark:text-gray-400 mb-2">No charts pinned yet</h3>
              <p className="text-sm text-gray-400 dark:text-gray-500">
                Pin SQL queries from chat messages to build your dashboard
              </p>
            </div>
          </div>
        ) : (
          <ResponsiveGridLayout
            className="layout"
            layouts={layouts}
            breakpoints={{ lg: 1200, md: 996, sm: 768, xs: 480, xxs: 0 }}
            cols={{ lg: 12, md: 10, sm: 6, xs: 4, xxs: 2 }}
            rowHeight={60}
            onLayoutChange={handleLayoutChange}
            draggableHandle=".drag-handle"
          >
            {charts.map((chart: any) => (
              <div
                key={chart.id}
                data-grid={{ x: 0, y: 0, w: 6, h: 4 }}
                className="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 shadow-sm overflow-hidden"
              >
                <div className="flex items-center justify-between px-4 py-2 border-b border-gray-100 dark:border-gray-800 drag-handle cursor-move">
                  <span className="text-sm font-medium text-gray-700 dark:text-gray-300">{chart.title}</span>
                  <div className="flex items-center gap-1">
                    <button
                      onClick={() => handleDeleteChart(chart.id)}
                      className="p-1 text-gray-400 hover:text-red-600 hover:bg-red-50 dark:hover:bg-red-900/20 rounded transition"
                      title="Unpin chart"
                    >
                      <Trash2 size={14} />
                    </button>
                  </div>
                </div>
                <div className="p-4 h-full">
                  <div className="text-xs text-gray-400 dark:text-gray-500 mb-2">{chart.chartType}</div>
                  <pre className="text-xs font-mono text-gray-600 dark:text-gray-400 bg-gray-50 dark:bg-gray-800 p-2 rounded overflow-auto">
                    {chart.sqlQuery}
                  </pre>
                </div>
              </div>
            ))}
          </ResponsiveGridLayout>
        )}
      </div>
    </div>
  )
}

export default DashboardPage
