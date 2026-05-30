import { useState, useEffect, useRef, useCallback } from 'react'
import { useDashboardStore } from '../stores/dashboardStore'
import { Trash2, Pin, Loader2, AlertCircle } from 'lucide-react'
import * as App from '../lib/bindings'
import { BarChart } from '../components/charts/BarChart'
import { LineChart } from '../components/charts/LineChart'
import { AreaChart } from '../components/charts/AreaChart'
import { PieChart } from '../components/charts/PieChart'
import { ScatterChart } from '../components/charts/ScatterChart'
import { TableChart } from '../components/charts/TableChart'
import { KpiCard } from '../components/charts/KpiCard'

/** Map a PinnedChart from Go (PascalCase) to UI-friendly camelCase */
function mapChart(c: any) {
  return {
    id: c.ID,
    title: c.Title,
    chartType: c.ChartType,
    sqlQuery: c.SQLQuery,
  }
}

/** Convert array-based SQL rows (from Go QueryResult) to object-based rows for charts */
function rowsToObjects(rows: any[], columns: string[]): Array<Record<string, any>> {
  return rows.map((row) => {
    const obj: Record<string, any> = {}
    if (Array.isArray(row)) {
      columns.forEach((col, i) => {
        obj[col] = row[i]
      })
    } else {
      Object.assign(obj, row)
    }
    return obj
  })
}

/** Per-chart state discriminated union */
type ChartState =
  | { status: 'loading' }
  | { status: 'error'; message: string }
  | { status: 'success'; columns: string[]; rows: any[] }

/** Render the appropriate chart component */
function ChartRenderer({ chartType, data, columns }: { chartType: string; data: any[]; columns: string[] }) {
  if (!data || data.length === 0) {
    return <div className="text-sm text-gray-400 text-center py-4">No data</div>
  }

  const xKey = columns[0] || 'x'
  const yKey = columns[1] || 'y'
  const objectData = rowsToObjects(data, columns)

  switch (chartType) {
    case 'bar':
      return <BarChart data={objectData} xAxisKey={xKey} yAxisKey={yKey} />
    case 'line':
      return <LineChart data={objectData} xAxisKey={xKey} yAxisKey={yKey} />
    case 'area':
      return <AreaChart data={objectData} xAxisKey={xKey} yAxisKey={yKey} />
    case 'pie':
      return <PieChart data={objectData} nameKey={xKey} valueKey={yKey} />
    case 'scatter':
      return <ScatterChart data={objectData} xAxisKey={xKey} yAxisKey={yKey} />
    case 'table':
      return <TableChart data={objectData} columns={columns} />
    case 'metric':
      return <KpiCard data={objectData} valueKey={yKey} />
    default:
      return <div className="text-sm text-gray-400 text-center py-4">Unknown chart type: {chartType}</div>
  }
}

export default function DashboardCanvas() {
  const { activeDashboard, charts, setCharts } = useDashboardStore()
  const [chartStates, setChartStates] = useState<Record<string, ChartState>>({})
  const mountedRef = useRef(true)

  useEffect(() => {
    mountedRef.current = true
    return () => { mountedRef.current = false }
  }, [])

  /** Load chart list + execute all SQL queries */
  const loadCharts = useCallback(async () => {
    if (!activeDashboard?.id) return

    try {
      // 1. Load chart metadata
      const list = await App.GetDashboardCharts(activeDashboard.id)
      const mappedCharts = (list || []).map(mapChart)
      if (!mountedRef.current) return
      setCharts(mappedCharts)

      if (mappedCharts.length === 0) {
        setChartStates({})
        return
      }

      // 2. Mark all charts as loading
      const loadingStates: Record<string, ChartState> = {}
      for (const chart of mappedCharts) {
        loadingStates[chart.id] = { status: 'loading' }
      }
      setChartStates(loadingStates)

      // 3. Execute all SQL queries in a single batch backend call
      let batchResults: any[] = []
      try {
        batchResults = await App.ExecuteDashboardCharts(activeDashboard.id)
      } catch (err: any) {
        console.error('Dashboard chart batch query failed:', err)
      }

      if (!mountedRef.current) return

      // 4. Merge batch results into chart states
      const nextStates: Record<string, ChartState> = {}
      const retryIds: string[] = []

      for (const chart of mappedCharts) {
        const result = (batchResults || []).find((r: any) => {
          const resultId = r.chartId ?? r.ChartID ?? r.chartID ?? ''
          return resultId === chart.id
        })

        if (result) {
          if (result.error) {
            nextStates[chart.id] = { status: 'error', message: result.error }
          } else {
            nextStates[chart.id] = {
              status: 'success',
              columns: result.columns || result.Columns || [],
              rows: result.rows || result.Rows || [],
            }
          }
        } else {
          // No result yet — keep loading and retry individually
          nextStates[chart.id] = { status: 'loading' }
          retryIds.push(chart.id)
        }
      }

      setChartStates(nextStates)

      // 5. Retry individual charts that didn't get a result
      for (const chartId of retryIds) {
        try {
          const singleResult = await App.ExecuteChartQuery(chartId)
          if (!mountedRef.current) return
          if (singleResult) {
            setChartStates((prev) => ({
              ...prev,
              [chartId]: {
                status: 'success',
                columns: singleResult.Columns || singleResult.columns || [],
                rows: singleResult.Rows || singleResult.rows || [],
              },
            }))
          }
        } catch (err: any) {
          if (!mountedRef.current) return
          setChartStates((prev) => ({
            ...prev,
            [chartId]: {
              status: 'error',
              message: err?.message || 'Query execution failed',
            },
          }))
        }
      }
    } catch (err) {
      console.error('Failed to load dashboard:', err)
    }
  }, [activeDashboard?.id, setCharts])

  // Load chart list + data when dashboard changes
  useEffect(() => {
    if (!activeDashboard?.id) return
    loadCharts()
  }, [activeDashboard?.id, loadCharts])

  const handleDeleteChart = async (chartId: string) => {
    try {
      await App.UnpinChart(chartId)
      setCharts(charts.filter((c: any) => c.id !== chartId))
      setChartStates((prev) => {
        const next = { ...prev }
        delete next[chartId]
        return next
      })
    } catch (err) {
      console.error('Failed to unpin chart:', err)
    }
  }

  const handleRefresh = () => {
    setChartStates({})
    loadCharts()
  }

  if (!activeDashboard) {
    return (
      <div className="flex items-center justify-center h-96 text-gray-400 dark:text-gray-500">
        Select or create a dashboard to get started
      </div>
    )
  }

  const loadingCount = Object.values(chartStates).filter((s) => s.status === 'loading').length

  return (
    <div className="p-4 h-full flex flex-col">
      <div className="flex items-center justify-between mb-4">
        <h2 className="text-xl font-bold text-gray-900 dark:text-gray-100">{activeDashboard.name}</h2>
        <div className="flex items-center gap-2">
          {loadingCount > 0 && (
            <div className="flex items-center gap-2 text-sm text-gray-500">
              <Loader2 size={16} className="animate-spin" />
              Loading {loadingCount} chart{loadingCount > 1 ? 's' : ''}...
            </div>
          )}
          <button
            onClick={handleRefresh}
            className="p-2 text-gray-500 hover:text-blue-600 hover:bg-blue-50 dark:hover:bg-blue-900/20 rounded-lg transition"
            title="Refresh all charts"
          >
            <Loader2 size={16} className={loadingCount > 0 ? 'animate-spin' : ''} />
          </button>
        </div>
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
          {charts.map((chart: any) => {
            const state = chartStates[chart.id]

            return (
              <div
                key={chart.id}
                className="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 shadow-sm overflow-hidden"
              >
                <div className="flex items-center justify-between px-4 py-2 border-b border-gray-100 dark:border-gray-800">
                  <span className="text-sm font-medium text-gray-700 dark:text-gray-300">{chart.title}</span>
                  <div className="flex items-center gap-1">
                    {state?.status === 'loading' && (
                      <Loader2 size={14} className="animate-spin text-gray-400" />
                    )}
                    {state?.status === 'error' && (
                      <AlertCircle size={14} className="text-red-500" />
                    )}
                    <button
                      onClick={() => handleDeleteChart(chart.id)}
                      className="p-1 text-gray-400 hover:text-red-600 hover:bg-red-50 dark:hover:bg-red-900/20 rounded transition"
                      title="Unpin chart"
                    >
                      <Trash2 size={14} />
                    </button>
                  </div>
                </div>
                <div className="p-4" style={{ height: '300px' }}>
                  {!state || state.status === 'loading' ? (
                    <div className="flex flex-col items-center justify-center h-full gap-2">
                      <Loader2 size={24} className="animate-spin text-gray-400" />
                      <span className="text-sm text-gray-400">Loading chart data...</span>
                    </div>
                  ) : state.status === 'error' ? (
                    <div className="flex flex-col items-center justify-center h-full gap-2 px-4">
                      <AlertCircle size={24} className="text-red-500" />
                      <span className="text-sm text-red-600 dark:text-red-400 text-center">
                        {state.message}
                      </span>
                    </div>
                  ) : (
                    <ChartRenderer
                      chartType={chart.chartType}
                      data={state.rows}
                      columns={state.columns}
                    />
                  )}
                </div>
              </div>
            )
          })}
        </div>
      )}
    </div>
  )
}
