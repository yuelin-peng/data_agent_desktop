import React from 'react'
import { Table } from 'lucide-react'

interface TableTagsProps {
  tables: string[]
  matchScores?: Record<string, number>
}

export const TableTags: React.FC<TableTagsProps> = ({ tables, matchScores }) => {
  if (!tables || tables.length === 0) return null

  return (
    <div className="flex flex-wrap items-center gap-2">
      <span className="text-xs font-medium text-slate-400">Tables:</span>
      {tables.map((table) => {
        const score = matchScores?.[table]
        const scorePercent = score ? Math.round(score * 100) : null

        return (
          <div
            key={table}
            className="flex items-center gap-1.5 rounded-full bg-blue-50 px-3 py-1 text-xs font-medium text-blue-700 border border-blue-100"
          >
            <Table size={12} />
            <span>{table}</span>
            {scorePercent !== null && (
              <span className="rounded-full bg-blue-100 px-1.5 py-0.5 text-[10px] text-blue-600">
                {scorePercent}%
              </span>
            )}
          </div>
        )
      })}
    </div>
  )
}
