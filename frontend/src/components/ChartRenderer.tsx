import { useQueryStore } from '../stores/queryStore'

export default function ChartRenderer() {
  const { currentResult } = useQueryStore()

  if (!currentResult) {
    return (
      <div className="flex items-center justify-center h-64 text-gray-400">
        No chart data available
      </div>
    )
  }

  return (
    <div className="bg-white rounded-lg shadow p-4">
      <h3 className="text-lg font-medium mb-4">{currentResult.visualizationType || 'Chart'}</h3>
      <div className="flex items-center justify-center h-64 bg-gray-50 rounded">
        <span className="text-gray-400">
          Chart rendering for {currentResult.rows.length} rows
        </span>
      </div>
    </div>
  )
}
