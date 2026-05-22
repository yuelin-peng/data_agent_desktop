import React from 'react'

interface SqlPreviewCardProps {
  sql: string
  modified?: boolean
}

export const SqlPreviewCard: React.FC<SqlPreviewCardProps> = ({ sql, modified }) => {
  return (
    <div className="my-2 rounded-lg bg-slate-900 p-4">
      <div className="mb-2 flex items-center justify-between">
        <span className="text-xs font-medium text-slate-400">Generated SQL</span>
        {modified && (
          <span className="rounded-full bg-amber-500/20 px-2 py-0.5 text-xs text-amber-400">
            Modified
          </span>
        )}
      </div>
      <pre className="overflow-x-auto text-sm text-slate-200">
        <code>{sql}</code>
      </pre>
    </div>
  )
}
