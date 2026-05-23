import React from 'react'
import { Table, Zap, AlertTriangle } from 'lucide-react'

interface TableTagsProps {
  tables: string[]
  matchScores?: Record<string, number>
  confidence?: number
  reasoning?: string
}

export const TableTags: React.FC<TableTagsProps> = ({ tables, matchScores, confidence }) => {
  if (!tables || tables.length === 0) return null

  const confidencePercent = confidence ? Math.round(confidence * 100) : null
  const isLowConfidence = confidence && confidence < 0.5

  return (
    <div className="space-y-2">
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-2">
          <span className="text-xs font-medium text-slate-400">Tables:</span>
          {confidencePercent !== null && (
            <span
              className={`flex items-center gap-1 rounded-full px-2 py-0.5 text-[10px] font-medium ${
                isLowConfidence
                  ? 'bg-yellow-50 text-yellow-700 border border-yellow-200'
                  : 'bg-green-50 text-green-700 border border-green-200'
              }`}
            >
              {isLowConfidence ? <AlertTriangle size={10} /> : <Zap size={10} />}
              {confidencePercent}% confidence
            </span>
          )}
        </div>
      </div>
      <div className="flex flex-wrap items-center gap-2">
        {tables.map((table) => {
          const score = matchScores?.[table]
          const scorePercent = score ? Math.round(score * 100) : null

          return (
            <div
              key={table}
              className="flex items-center gap-1.5 rounded-full bg-blue-50 px-3 py-1 text-xs font-medium text-blue-700 border border-blue-100 hover:bg-blue-100 transition-colors"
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
    </div>
  )
}
