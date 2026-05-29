import { useState, useEffect, useRef, useCallback } from 'react'
import { useDashboardStore } from '../stores/dashboardStore'
import { Trash2, Pin, Loader2 } from 'lucide-react'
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
    // Go returns rows as either arrays or objects depending on serialization path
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

/** Render the appropriate chart component */
function ChartRenderer({ chartType, data, columns }: { chartType: string; data: any[]; columns: string[] }) {
  if (!data || data.length === 0) {
    return <div className="text-sm text-gray-400 text-center py-4">No data</div>
  }

  const xKey = columns[0] || 'x'
  const yKey = columns[1] || 'y'

  // Go QueryResult.Rows is [][]interface{} (array of arrays), not objects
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
  const [chartData, setChartData] = useState<Record<string, { columns: string[]; rows: any[] }>>({})
  const [loadingCharts, setLoadingCharts] = useState<Set<string>>(new Set())
  const mountedRef = useRef(true)

  useEffect(() => {
    mountedRef.current = true
    return () => { mountedRef.current = false }
  }, [])

  /** Load chart list + execute all SQL queries */
  const loadCharts = useCallback(async () => {
    if (!activeDashboard?.id) return

    // Reset loading state for all current charts
    const currentChartIds = new Set(charts.map((c: any) => c.id))
    setLoadingCharts(currentChartIds)

    try {
      // 1. Load chart metadata (refresh from backend)
      const list = await App.GetDashboardCharts(activeDashboard.id)
      const mappedCharts = (list || []).map(mapChart)
      if (!mountedRef.current) return
      setCharts(mappedCharts)

      if (mappedCharts.length === 0) {
        setChartData({})
        setLoadingCharts(new Set())
        return
      }

      // 2. Execute all SQL queries in a single batch backend call
      let batchResults: any[] = []
      try {
        batchResults = await App.ExecuteDashboardCharts(activeDashboard.id)
      } catch (err: any) {
        console.error('Dashboard chart batch query failed:', err)
      }

      if (!mountedRef.current) return

      console.log('[DashboardCanvas] batchResults:', batchResults)
      console.log('[DashboardCanvas] mappedCharts:', mappedCharts)

      // 3. Merge batch results into chartData
      const newData: Record<string, { columns: string[]; rows: any[] }> = {}
      const stillLoading = new Set<string>()

      for (const chart of mappedCharts) {
        // Look for matching result by chart ID (handle both camelCase and PascalCase keys)
        const result = (batchResults || []).find((r: any) => {
          const resultId = r.chartId ?? r.ChartID ?? r.chartID ?? ''
          return resultId === chart.id
        })

        if (result) {
          console.log(`[DashboardCanvas] Chart ${chart.id} (${chart.title}) result:`, result)
          if (result.error) {
            console.warn(`Chart ${chart.id} query error:`, result.error)
          }
          newData[chart.id] = {
            columns: result.columns || result.Columns || [],
            rows: result.rows || result.Rows || [],
          }
        } else {
          console.warn(`[DashboardCanvas] No batch result found for chart ${chart.id} (${chart.title})`)
          newData[chart.id] = { columns: [], rows: [] }
          stillLoading.add(chart.id)
        }
      }

      setChartData(newData)
      setLoadingCharts(stillLoading)

      // 4. Retry individual charts that didn't get data (one-off fallback)
      if (stillLoading.size > 0) {
        console.log('[DashboardCanvas] Retrying charts without data:', Array.from(stillLoading))
        for (const chartId of stillLoading) {
          try {
            const singleResult = await App.ExecuteChartQuery(chartId)
            if (singleResult && mountedRef.current) {
              setChartData((prev) => ({
                ...prev,
                [chartId]: {
                  columns: singleResult.Columns || singleResult.columns || [],
                  rows: singleResult.Rows || singleResult.rows || [],
                },
              }))
              setLoadingCharts((prev) => {
                const next = new Set(prev)
                next.delete(chartId)
                return next
              })
            }
          } catch (err) {
            console.warn(`Retry failed for chart ${chartId}:`, err)
            setLoadingCharts((prev) => {
              const next = new Set(prev)
              next.delete(chartId)
              return next
            })
          }
        }
      }
    } catch (err) {
      console.error('Failed to load dashboard:', err)
      setLoadingCharts(new Set())
    }
  }, [activeDashboard?.id, charts.map((c: any) => c.id).join(','), setCharts])

  // Load chart list + data when dashboard changes
  useEffect(() => {
    if (!activeDashboard?.id) return
    loadCharts()
  }, [activeDashboard?.id, loadCharts])

  const handleDeleteChart = async (chartId: string) => {
    try {
      await App.UnpinChart(chartId)
      setCharts(charts.filter((c: any) => c.id !== chartId))
      setChartData((prev) => {
        const next = { ...prev }
        delete next[chartId]
        return next
      })
      setLoadingCharts((prev) => {
        const next = new Set(prev)
        next.delete(chartId)
        return next
      })
    } catch (err) {
      console.error('Failed to unpin chart:', err)
    }
  }

  const handleRefresh = () => {
    setChartData({})
    setLoadingCharts(new Set(charts.map((c: any) => c.id)))
    loadCharts()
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
        <div className="flex items-center gap-2">
          {loadingCharts.size > 0 && (
            <div className="flex items-center gap-2 text-sm text-gray-500">
              <Loader2 size={16} className="animate-spin" />
              Loading {loadingCharts.size} chart{loadingCharts.size > 1 ? 's' : ''}...
            </div>
          )}
          <button
            onClick={handleRefresh}
            className="p-2 text-gray-500 hover:text-blue-600 hover:bg-blue-50 dark:hover:bg-blue-900/20 rounded-lg transition"
            title="Refresh all charts"
          >
            <Loader2 size={16} className={loadingCharts.size > 0 ? 'animate-spin' : ''} />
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
            const data = chartData[chart.id]
            const isLoading = loadingCharts.has(chart.id)

            return (
              <div
                key={chart.id}
                className="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 shadow-sm overflow-hidden"
              >
                <div className="flex items-center justify-between px-4 py-2 border-b border-gray-100 dark:border-gray-800">
                  <span className="text-sm font-medium text-gray-700 dark:text-gray-300">{chart.title}</span>
                  <div className="flex items-center gap-1">
                    {isLoading && (
                      <Loader2 size={14} className="animate-spin text-gray-400" />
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
                  {isLoading && !data ? (
                    <div className="flex items-center justify-center h-full">
                      <Loader2 size={24} className="animate-spin text-gray-400" />
                    </div>
                  ) : (
                    <ChartRenderer
                      chartType={chart.chartType}
                      data={data?.rows || []}
                      columns={data?.columns || []}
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
