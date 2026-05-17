import { useState } from 'react'
import { useQueryStore } from '../stores/queryStore'

export default function QueryHistory() {
  const { history } = useQueryStore()
  const [selectedSession, setSelectedSession] = useState<string | null>(null)
  const [filter, setFilter] = useState('')

  const filteredHistory = history.filter((item) => {
    const searchTerm = filter.toLowerCase()
    return (
      item.sql.toLowerCase().includes(searchTerm) ||
      item.sessionId.toLowerCase().includes(searchTerm) ||
      item.status.toLowerCase().includes(searchTerm)
    )
  })

  const getStatusColor = (status: string) => {
    switch (status) {
      case 'success':
        return 'bg-green-100 text-green-800'
      case 'error':
        return 'bg-red-100 text-red-800'
      case 'blocked':
        return 'bg-yellow-100 text-yellow-800'
      default:
        return 'bg-gray-100 text-gray-800'
    }
  }

  const selectedItem = history.find((item) => item.sessionId === selectedSession)

  return (
    <div className="p-6">
      <div className="flex items-center justify-between mb-6">
        <h2 className="text-xl font-bold">Query History</h2>
        <div className="text-sm text-gray-500">
          {history.length} {history.length === 1 ? 'query' : 'queries'} executed
        </div>
      </div>

      {/* Search filter */}
      <div className="mb-4">
        <input
          type="text"
          placeholder="Search by SQL, session ID, or status..."
          value={filter}
          onChange={(e) => setFilter(e.target.value)}
          className="w-full border rounded px-3 py-2 text-sm"
        />
      </div>

      {history.length === 0 ? (
        <div className="text-center py-12 text-gray-500">
          <svg
            className="w-12 h-12 mx-auto mb-4 text-gray-300"
            fill="none"
            viewBox="0 0 24 24"
            stroke="currentColor"
          >
            <path
              strokeLinecap="round"
              strokeLinejoin="round"
              strokeWidth={1.5}
              d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z"
            />
          </svg>
          <p className="text-lg font-medium">No queries yet</p>
          <p className="text-sm mt-1">
            Run a query from the Query tab to see history here
          </p>
        </div>
      ) : (
        <div className="grid grid-cols-3 gap-6">
          {/* History list */}
          <div className="col-span-1 border rounded-lg overflow-hidden">
            <div className="bg-gray-50 px-4 py-2 border-b text-sm font-medium text-gray-700">
              Recent Queries
            </div>
            <div className="max-h-[500px] overflow-y-auto">
              {filteredHistory.map((item, index) => (
                <button
                  key={item.sessionId}
                  onClick={() => setSelectedSession(item.sessionId)}
                  className={`w-full text-left px-4 py-3 border-b last:border-b-0 hover:bg-gray-50 transition-colors ${
                    selectedSession === item.sessionId ? 'bg-blue-50 border-l-4 border-l-blue-600' : ''
                  }`}
                >
                  <div className="flex items-center justify-between mb-1">
                    <span className="text-xs text-gray-500">
                      #{history.length - index}
                    </span>
                    <span
                      className={`text-xs px-2 py-0.5 rounded-full ${getStatusColor(
                        item.status
                      )}`}
                    >
                      {item.status}
                    </span>
                  </div>
                  <div className="text-sm font-medium truncate text-gray-900">
                    {item.sql}
                  </div>
                  <div className="text-xs text-gray-500 mt-1">
                    {item.executionTimeMs}ms • {item.rowCount || item.rows?.length || 0} rows
                  </div>
                </button>
              ))}
            </div>
          </div>

          {/* Detail view */}
          <div className="col-span-2">
            {selectedItem ? (
              <div className="border rounded-lg p-4 space-y-4">
                <div className="flex items-center justify-between">
                  <h3 className="font-bold text-lg">Query Details</h3>
                  <span
                    className={`text-xs px-2 py-1 rounded-full ${getStatusColor(
                      selectedItem.status
                    )}`}
                  >
                    {selectedItem.status}
                  </span>
                </div>

                <div>
                  <label className="text-xs font-medium text-gray-500 uppercase">
                    Session ID
                  </label>
                  <div className="text-sm font-mono bg-gray-100 px-3 py-2 rounded mt-1">
                    {selectedItem.sessionId}
                  </div>
                </div>

                <div>
                  <label className="text-xs font-medium text-gray-500 uppercase">
                    Generated SQL
                  </label>
                  <pre className="text-sm font-mono bg-gray-900 text-green-400 px-3 py-2 rounded mt-1 overflow-x-auto">
                    {selectedItem.sql}
                  </pre>
                </div>

                <div className="grid grid-cols-3 gap-4">
                  <div>
                    <label className="text-xs font-medium text-gray-500 uppercase">
                      Execution Time
                    </label>
                    <div className="text-sm mt-1">{selectedItem.executionTimeMs}ms</div>
                  </div>
                  <div>
                    <label className="text-xs font-medium text-gray-500 uppercase">
                      Rows Returned
                    </label>
                    <div className="text-sm mt-1">
                      {selectedItem.rowCount || selectedItem.rows?.length || 0}
                    </div>
                  </div>
                  <div>
                    <label className="text-xs font-medium text-gray-500 uppercase">
                      Visualization
                    </label>
                    <div className="text-sm mt-1">
                      {selectedItem.visualizationType || 'table'}
                    </div>
                  </div>
                </div>

                {selectedItem.columns && selectedItem.columns.length > 0 && (
                  <div>
                    <label className="text-xs font-medium text-gray-500 uppercase">
                      Columns
                    </label>
                    <div className="flex flex-wrap gap-2 mt-1">
                      {selectedItem.columns.map((col) => (
                        <span
                          key={col}
                          className="text-xs bg-blue-100 text-blue-800 px-2 py-1 rounded"
                        >
                          {col}
                        </span>
                      ))}
                    </div>
                  </div>
                )}
              </div>
            ) : (
              <div className="border rounded-lg p-8 text-center text-gray-500">
                <svg
                  className="w-12 h-12 mx-auto mb-4 text-gray-300"
                  fill="none"
                  viewBox="0 0 24 24"
                  stroke="currentColor"
                >
                  <path
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    strokeWidth={1.5}
                    d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z"
                  />
                </svg>
                <p>Select a query from the list to view details</p>
              </div>
            )}
          </div>
        </div>
      )}
    </div>
  )
}
