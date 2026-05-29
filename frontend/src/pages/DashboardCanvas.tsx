import { useState, useEffect } from 'react'
import { useDashboardStore } from '../stores/dashboardStore'
import { RefreshCw, Trash2, Pin } from 'lucide-react'
import * as App from '../lib/bindings'

/** Map a PinnedChart from Go (PascalCase) to UI-friendly camelCase */
function mapChart(c: any) {
  return {
    id: c.ID,
    title: c.Title,
    chartType: c.ChartType,
    sqlQuery: c.SQLQuery,
  }
}

export default function DashboardCanvas() {
  const { activeDashboard, charts, setCharts } = useDashboardStore()
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    if (!activeDashboard?.id) return
    let cancelled = false
    setLoading(true)
    const load = async () => {
      try {
        const list = await App.GetDashboardCharts(activeDashboard.id)
        if (!cancelled) {
          setCharts((list || []).map(mapChart))
        }
      } catch (err) {
        console.error('Failed to load charts:', err)
      } finally {
        if (!cancelled) setLoading(false)
      }
    }
    load()
    return () => { cancelled = true }
  }, [activeDashboard?.id, setCharts])

  const handleDeleteChart = async (chartId: string) => {
    try {
      await App.UnpinChart(chartId)
      setCharts(charts.filter((c: any) => c.id !== chartId))
    } catch (err) {
      console.error('Failed to unpin chart:', err)
    }
  }

  if (!activeDashboard) {
    return (
      <div className="flex items-center justify-center h-96 text-gray-400 dark:text-gray-500">
        Select or create a dashboard to get started
      </div>
    )
  }

  return (
    <div className="p-4 h-full flex flex-col">
      <div className="flex items-center justify-between mb-4">
        <h2 className="text-xl font-bold text-gray-900 dark:text-gray-100">{activeDashboard.name}</h2>
        <button
          onClick={() => {
            if (!activeDashboard?.id) return
            setLoading(true)
            App.GetDashboardCharts(activeDashboard.id)
              .then((list: any) => setCharts((list || []).map(mapChart)))
              .catch((err: any) => console.error('Refresh failed:', err))
              .finally(() => setLoading(false))
          }}
          className="p-2 text-gray-500 hover:text-blue-600 hover:bg-blue-50 dark:hover:bg-blue-900/20 rounded-lg transition"
          title="Refresh"
        >
          <RefreshCw size={18} className={loading ? 'animate-spin' : ''} />
        </button>
      </div>

      {charts.length === 0 ? (
        <div className="flex-1 flex items-center justify-center">
          <div className="text-center">
            <Pin size={48} className="mx-auto mb-4 text-gray-300 dark:text-gray-700" />
            <h3 className="text-lg font-medium text-gray-600 dark:text-gray-400 mb-2">No charts pinned yet</h3>
            <p className="text-sm text-gray-400 dark:text-gray-500">
              Pin SQL queries from chat messages to build your dashboard
            </p>
          </div>
        </div>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 gap-4 overflow-y-auto">
          {charts.map((chart: any) => (
            <div
              key={chart.id}
              className="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 shadow-sm overflow-hidden"
            >
              <div className="flex items-center justify-between px-4 py-2 border-b border-gray-100 dark:border-gray-800">
                <span className="text-sm font-medium text-gray-700 dark:text-gray-300">{chart.title}</span>
                <button
                  onClick={() => handleDeleteChart(chart.id)}
                  className="p-1 text-gray-400 hover:text-red-600 hover:bg-red-50 dark:hover:bg-red-900/20 rounded transition"
                  title="Unpin chart"
                >
                  <Trash2 size={14} />
                </button>
              </div>
              <div className="p-4">
                <div className="text-xs text-gray-400 dark:text-gray-500 mb-2">{chart.chartType}</div>
                <pre className="text-xs font-mono text-gray-600 dark:text-gray-400 bg-gray-50 dark:bg-gray-800 p-2 rounded overflow-auto">
                  {chart.sqlQuery}
                </pre>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
