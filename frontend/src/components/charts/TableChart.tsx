import React from 'react'

interface TableChartProps {
  data: Array<{ [key: string]: any }>
  columns?: string[]
  title?: string
}

export const TableChart: React.FC<TableChartProps> = ({ data, columns, title }) => {
  const cols = columns || (data.length > 0 ? Object.keys(data[0]) : [])

  return (
    <div className="h-full flex flex-col">
      {title && (
        <div className="text-sm font-medium text-gray-700 dark:text-gray-300 mb-2 text-center">{title}</div>
      )}
      <div className="flex-1 overflow-auto">
        <table className="w-full text-sm">
          <thead className="bg-gray-50 dark:bg-gray-800 sticky top-0">
            <tr>
              {cols.map((col) => (
                <th
                  key={col}
                  className="px-3 py-2 text-left text-xs font-semibold text-gray-600 dark:text-gray-400 uppercase tracking-wider border-b border-gray-200 dark:border-gray-700"
                >
                  {col}
                </th>
              ))}
            </tr>
          </thead>
          <tbody className="divide-y divide-gray-100 dark:divide-gray-800">
            {data.map((row, i) => (
              <tr key={i} className="hover:bg-gray-50 dark:hover:bg-gray-800/50 transition-colors">
                {cols.map((col) => (
                  <td key={col} className="px-3 py-2 text-gray-700 dark:text-gray-300 whitespace-nowrap">
                    {row[col] !== null && row[col] !== undefined ? String(row[col]) : (
                      <span className="text-gray-300 dark:text-gray-600 italic">NULL</span>
                    )}
                  </td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  )
}

export default TableChart
