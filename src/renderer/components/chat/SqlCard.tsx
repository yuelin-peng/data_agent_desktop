import React from 'react'
import { Copy, Play, Edit3, Pin, Check, X } from 'lucide-react'
import { SqlCard as SqlCardType, QueryResult } from '@shared/types'
import { Button } from '../ui/Button'
import { DataGrid } from './DataGrid'

interface SqlCardProps {
  sqlCard: SqlCardType
  queryResult?: QueryResult
  onExecute: (sqlCardId: string) => void
  onEdit: (sqlCardId: string, newSql: string) => void
  onPin: (sqlCardId: string) => void
}

export const SqlCard: React.FC<SqlCardProps> = ({ sqlCard, queryResult, onExecute, onEdit, onPin }) => {
  const [isEditing, setIsEditing] = React.useState(false)
  const [editSql, setEditSql] = React.useState(sqlCard.sql)
  const [copied, setCopied] = React.useState(false)

  const handleCopy = async () => {
    await navigator.clipboard.writeText(sqlCard.sql)
    setCopied(true)
    setTimeout(() => setCopied(false), 2000)
  }

  const handleSaveEdit = () => {
    onEdit(sqlCard.id, editSql)
    setIsEditing(false)
  }

  const getStatusBadge = () => {
    switch (sqlCard.executionStatus) {
      case 'success':
        return { color: 'bg-emerald-50 text-emerald-700 border-emerald-200', dot: 'bg-emerald-500' }
      case 'error':
        return { color: 'bg-red-50 text-red-700 border-red-200', dot: 'bg-red-500' }
      case 'blocked':
        return { color: 'bg-amber-50 text-amber-700 border-amber-200', dot: 'bg-amber-500' }
      default:
        return { color: 'bg-slate-50 text-slate-600 border-slate-200', dot: 'bg-slate-400' }
    }
  }

  const status = getStatusBadge()

  return (
    <div className="overflow-hidden rounded-2xl border border-slate-100 bg-white shadow-card">
      {/* Header */}
      <div className="flex items-center justify-between border-b border-slate-50 px-5 py-3.5">
        <div className="flex items-center gap-3">
          <span className={`badge border ${status.color}`}>
            <span className={`mr-1.5 h-1.5 w-1.5 rounded-full ${status.dot}`} />
            {sqlCard.executionStatus}
          </span>
          {sqlCard.executionTimeMs !== undefined && (
            <span className="text-xs text-slate-400">{sqlCard.executionTimeMs}ms</span>
          )}
          {sqlCard.rowCount !== undefined && (
            <span className="text-xs text-slate-400">{sqlCard.rowCount} rows</span>
          )}
        </div>
        <div className="flex items-center gap-0.5">
          <Button variant="ghost" size="icon" onClick={handleCopy} aria-label="Copy SQL">
            {copied ? <Check size={15} className="text-emerald-500" /> : <Copy size={15} />}
          </Button>
          <Button variant="ghost" size="icon" onClick={() => onExecute(sqlCard.id)} aria-label="Execute SQL">
            <Play size={15} />
          </Button>
          <Button variant="ghost" size="icon" onClick={() => setIsEditing(!isEditing)} aria-label="Edit SQL">
            <Edit3 size={15} />
          </Button>
          <Button variant="ghost" size="icon" onClick={() => onPin(sqlCard.id)} aria-label="Pin to dashboard">
            <Pin size={15} />
          </Button>
        </div>
      </div>

      {/* Body */}
      <div className="p-5">
        {isEditing ? (
          <div className="space-y-3">
            <textarea
              value={editSql}
              onChange={(e) => setEditSql(e.target.value)}
              className="w-full rounded-xl border border-slate-200 bg-slate-50 p-4 font-mono text-sm text-slate-800 focus:border-primary-300 focus:ring-4 focus:ring-primary-500/10 focus:outline-none"
              rows={4}
            />
            <div className="flex gap-2">
              <Button size="sm" onClick={handleSaveEdit}>
                <Check size={14} className="mr-1.5" />
                Save
              </Button>
              <Button variant="secondary" size="sm" onClick={() => setIsEditing(false)}>
                <X size={14} className="mr-1.5" />
                Cancel
              </Button>
            </div>
          </div>
        ) : (
          <div className="overflow-hidden rounded-xl bg-slate-900">
            <div className="flex items-center gap-1.5 border-b border-slate-800 px-4 py-2.5">
              <div className="h-2.5 w-2.5 rounded-full bg-red-400/80" />
              <div className="h-2.5 w-2.5 rounded-full bg-amber-400/80" />
              <div className="h-2.5 w-2.5 rounded-full bg-green-400/80" />
              <span className="ml-2 text-[11px] font-medium uppercase tracking-wider text-slate-500">SQL</span>
            </div>
            <pre className="overflow-x-auto p-4 font-mono text-sm leading-relaxed text-slate-200">
              <code>{sqlCard.sql}</code>
            </pre>
          </div>
        )}

        {sqlCard.explanation && (
          <p className="mt-4 text-sm leading-relaxed text-slate-500">{sqlCard.explanation}</p>
        )}
      </div>

      {/* Results */}
      {queryResult && queryResult.rows.length > 0 && (
        <div className="border-t border-slate-50 p-5">
          <DataGrid columns={queryResult.columns} rows={queryResult.rows} />
        </div>
      )}
    </div>
  )
}
