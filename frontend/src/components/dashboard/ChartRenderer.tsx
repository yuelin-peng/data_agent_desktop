import React from 'react'
import { AreaChart } from '../charts/AreaChart'
import { ScatterChart } from '../charts/ScatterChart'
import { TableChart } from '../charts/TableChart'

interface ChartRendererProps {
  chartType: string
  data: Array<{ [key: string]: any }>
  xAxisKey?: string
  yAxisKey?: string
  title?: string
  isLoading?: boolean
}

export const ChartRenderer: React.FC<ChartRendererProps> = ({
  chartType,
  data,
  xAxisKey,
  yAxisKey,
  title,
  isLoading,
}) => {
  if (isLoading) {
    return (
      <div className="flex items-center justify-center h-full">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600" />
      </div>
    )
  }

  if (!data || data.length === 0) {
    return (
      <div className="flex items-center justify-center h-full text-gray-400 dark:text-gray-600">
        <span className="text-sm">No data available</span>
      </div>
    )
  }

  // Auto-detect keys if not provided
  const cols = data.length > 0 ? Object.keys(data[0]) : []
  const xKey = xAxisKey || cols[0] || 'x'
  const yKey = yAxisKey || cols[1] || 'y'

  switch (chartType) {
    case 'area':
      return <AreaChart data={data} xAxisKey={xKey} yAxisKey={yKey} title={title} />
    case 'scatter':
      return <ScatterChart data={data} xAxisKey={xKey} yAxisKey={yKey} title={title} />
    case 'table':
      return <TableChart data={data} title={title} />
    case 'bar':
    case 'line':
    case 'pie':
    case 'metric':
      // Placeholder for existing chart types
      return (
        <div className="flex items-center justify-center h-full">
          <span className="text-sm text-gray-500 dark:text-gray-400">{chartType} chart rendering</span>
        </div>
      )
    default:
      return (
        <div className="flex items-center justify-center h-full">
          <span className="text-sm text-gray-500 dark:text-gray-400">Unknown chart type: {chartType}</span>
        </div>
      )
  }
}

export default ChartRenderer
