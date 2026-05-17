import React from 'react'

interface DataGridProps {
  columns: string[]
  rows: (string | number | null)[][]
}

export const DataGrid: React.FC<DataGridProps> = ({ columns, rows }) => {
  const [sortColumn, setSortColumn] = React.useState<string | null>(null)
  const [sortDirection, setSortDirection] = React.useState<'asc' | 'desc'>('asc')
  const [filter, setFilter] = React.useState('')

  const sortedRows = React.useMemo(() => {
    let result = [...rows]
    if (filter) {
      const lowerFilter = filter.toLowerCase()
      result = result.filter(row =>
        row.some(cell => String(cell).toLowerCase().includes(lowerFilter))
      )
    }
    if (sortColumn) {
      const colIndex = columns.indexOf(sortColumn)
      result.sort((a, b) => {
        const aVal = a[colIndex]
        const bVal = b[colIndex]
        if (aVal === null) return 1
        if (bVal === null) return -1
        if (aVal < bVal) return sortDirection === 'asc' ? -1 : 1
        if (aVal > bVal) return sortDirection === 'asc' ? 1 : -1
        return 0
      })
    }
    return result
  }, [rows, sortColumn, sortDirection, filter, columns])

  const handleSort = (col: string) => {
    if (sortColumn === col) {
      setSortDirection(prev => prev === 'asc' ? 'desc' : 'asc')
    } else {
      setSortColumn(col)
      setSortDirection('asc')
    }
  }

  return (
    <div className="space-y-2">
      <input
        type="text"
        placeholder="Filter results..."
        value={filter}
        onChange={(e) => setFilter(e.target.value)}
        className="w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-primary-600"
      />
      <div className="overflow-auto rounded-lg border border-slate-200">
        <table className="w-full text-sm">
          <thead className="bg-slate-50">
            <tr>
              {columns.map(col => (
                <th
                  key={col}
                  onClick={() => handleSort(col)}
                  className="cursor-pointer px-4 py-2 text-left font-medium text-slate-700 hover:bg-slate-100"
                >
                  {col}
                  {sortColumn === col && (
                    <span className="ml-1">{sortDirection === 'asc' ? '↑' : '↓'}</span>
                  )}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {sortedRows.slice(0, 100).map((row, i) => (
              <tr key={i} className="border-t border-slate-100 hover:bg-slate-50">
                {row.map((cell, j) => (
                  <td key={j} className="px-4 py-2 text-slate-800">
                    {cell === null ? <span className="text-slate-400">NULL</span> : String(cell)}
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
        {sortedRows.length > 100 && (
          <div className="px-4 py-2 text-xs text-slate-500">
            Showing 100 of {sortedRows.length} rows
          </div>
        )}
      </div>
    </div>
  )
}
