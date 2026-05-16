import { useQueryStore } from '../stores/queryStore'

export default function ResultsTable() {
  const { currentResult, isLoading } = useQueryStore()

  if (isLoading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600"></div>
        <span className="ml-2 text-gray-600">Processing your question...</span>
      </div>
    )
  }

  if (!currentResult) {
    return (
      <div className="flex items-center justify-center h-64 text-gray-400">
        Results will appear here
      </div>
    )
  }

  return (
    <div className="overflow-auto">
      <div className="mb-2 text-sm text-gray-600">
        Generated SQL: <code className="bg-gray-100 px-2 py-1 rounded">{currentResult.sql}</code>
        <span className="ml-4">{currentResult.executionTimeMs}ms</span>
      </div>
      <table className="w-full border-collapse">
        <thead>
          <tr className="bg-gray-50">
            {currentResult.columns.map((col) => (
              <th key={col} className="border px-4 py-2 text-left font-medium">
                {col}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {currentResult.rows.map((row, i) => (
            <tr key={i} className="hover:bg-gray-50">
              {row.map((cell, j) => (
                <td key={j} className="border px-4 py-2">
                  {cell}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}
