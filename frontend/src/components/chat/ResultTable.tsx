import React from 'react'

interface ColumnHeader {
  key: string
  displayName: string
  dataType: string
}

interface ResultTableProps {
  headers: ColumnHeader[]
  rows: Record<string, any>[]
  executionTimeMs: number
  hasMore?: boolean
  onLoadMore?: () => void
}

export const ResultTable: React.FC<ResultTableProps> = ({
  headers,
  rows,
  executionTimeMs,
  hasMore,
  onLoadMore
}) => {
  return (
    <div className="my-2 overflow-hidden rounded-lg border border-slate-200">
      <div className="flex items-center justify-between bg-slate-50 px-4 py-2">
        <span className="text-xs text-slate-500">
          {rows.length} rows · {executionTimeMs}ms
        </span>
      </div>
      <div className="overflow-x-auto">
        <table className="w-full text-sm">
          <thead>
            <tr className="border-b bg-slate-50">
              {headers.map((h) => (
                <th key={h.key} className="px-4 py-2 text-left font-medium text-slate-700">
                  {h.displayName}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {rows.map((row, i) => (
              <tr key={i} className="border-b hover:bg-slate-50">
                {headers.map((h) => (
                  <td key={h.key} className="px-4 py-2 text-slate-600">
                    {String(row[h.key] ?? '')}
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      {hasMore && onLoadMore && (
        <div className="px-4 py-2">
          <button
            onClick={onLoadMore}
            className="w-full rounded-md bg-slate-100 py-2 text-sm font-medium text-slate-700 hover:bg-slate-200"
          >
            Load More
          </button>
        </div>
      )}
    </div>
  )
}
