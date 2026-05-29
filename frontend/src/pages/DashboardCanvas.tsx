import { useState, useEffect, useRef } from 'react'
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
  const [loading, setLoading] = useState(false)
  const mountedRef = useRef(true)

  useEffect(() => {
    mountedRef.current = true
    return () => { mountedRef.current = false }
  }, [])

  // Load chart list + data when dashboard changes
  useEffect(() => {
    if (!activeDashboard?.id) return

    const loadAll = async () => {
      setLoading(true)
      setChartData({})

      try {
        // 1. Load chart metadata
        const list = await App.GetDashboardCharts(activeDashboard.id)
        const mappedCharts = (list || []).map(mapChart)
        if (!mountedRef.current) return
        setCharts(mappedCharts)

        if (mappedCharts.length === 0) {
          setLoading(false)
          return
        }

        // 2. Execute all SQL queries in parallel
        const results = await Promise.all(
          mappedCharts.map(async (chart: any) => {
            try {
              const result = await App.ExecuteChartQuery(chart.id)
              return {
                id: chart.id,
                data: {
                  columns: result?.Columns || [],
                  rows: result?.Rows || [],
                },
              }
            } catch (err: any) {
              // Ignore context-canceled errors from unmounts
              if (err?.message?.includes('context canceled')) {
                return { id: chart.id, data: { columns: [], rows: [] } }
              }
              console.error(`Chart ${chart.id} query failed:`, err)
              return { id: chart.id, data: { columns: [], rows: [] } }
            }
          })
        )

        if (!mountedRef.current) return

        // 3. Batch-update all chart data at once
        const newData: Record<string, { columns: string[]; rows: any[] }> = {}
        for (const r of results) {
          newData[r.id] = r.data
        }
        setChartData(newData)
      } catch (err) {
        console.error('Failed to load dashboard:', err)
      } finally {
        if (mountedRef.current) setLoading(false)
      }
    }

    loadAll()
  }, [activeDashboard?.id, setCharts])

  const handleDeleteChart = async (chartId: string) => {
    try {
      await App.UnpinChart(chartId)
      setCharts(charts.filter((c: any) => c.id !== chartId))
      setChartData(prev => {
        const next = { ...prev }
        delete next[chartId]
        return next
      })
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
        {loading && (
          <div className="flex items-center gap-2 text-sm text-gray-500">
            <Loader2 size={16} className="animate-spin" />
            Loading charts...
          </div>
        )}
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

            return (
              <div
                key={chart.id}
                className="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 shadow-sm overflow-hidden"
              >
                <div className="flex items-center justify-between px-4 py-2 border-b border-gray-100 dark:border-gray-800">
                  <span className="text-sm font-medium text-gray-700 dark:text-gray-300">{chart.title}</span>
                  <div className="flex items-center gap-1">
                    {loading && !data && (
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
                  {loading && !data ? (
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
