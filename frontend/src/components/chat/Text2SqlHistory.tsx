import React, { useEffect, useState } from 'react'
import { History, Play, Clock } from 'lucide-react'

interface Text2SqlHistoryProps {
  connectionId: string
  onReplay: (session: any) => void
}

export const Text2SqlHistory: React.FC<Text2SqlHistoryProps> = ({ connectionId, onReplay }) => {
  const [sessions, setSessions] = useState<any[]>([])
  const [isLoading, setIsLoading] = useState(false)

  useEffect(() => {
    loadHistory()
  }, [connectionId])

  const loadHistory = async () => {
    setIsLoading(true)
    try {
      // Query history is loaded from the query repository via backend bindings
      // when the query history API is available. For now, display empty state.
      setSessions([])
    } catch (err) {
      console.error('Failed to load history:', err)
    } finally {
      setIsLoading(false)
    }
  }

  const getStatusColor = (status: any['status']) => {
    switch (status) {
      case 'success':
        return 'text-green-600 bg-green-50'
      case 'error':
        return 'text-red-600 bg-red-50'
      case 'rejected':
        return 'text-amber-600 bg-amber-50'
      default:
        return 'text-slate-600 bg-slate-50'
    }
  }

  if (isLoading) {
    return (
      <div className="flex items-center justify-center py-8">
        <div className="h-5 w-5 animate-spin rounded-full border-2 border-slate-300 border-t-blue-500" />
      </div>
    )
  }

  if (sessions.length === 0) {
    return (
      <div className="flex flex-col items-center justify-center py-8 text-slate-400">
        <History size={24} className="mb-2" />
        <p className="text-sm">No query history yet</p>
        <p className="text-xs">Your SQL queries will appear here</p>
      </div>
    )
  }

  return (
    <div className="space-y-2">
      <div className="flex items-center justify-between">
        <h3 className="text-sm font-semibold text-slate-700">Query History</h3>
        <button
          onClick={loadHistory}
          className="text-xs text-blue-600 hover:text-blue-700"
        >
          Refresh
        </button>
      </div>
      <div className="max-h-64 space-y-2 overflow-y-auto">
        {sessions.map((session) => (
          <div
            key={session.id}
            className="group flex items-start gap-3 rounded-lg border border-slate-200 bg-white p-3 hover:border-blue-300 hover:shadow-sm"
          >
            <div className="flex-1 min-w-0">
              <p className="truncate text-sm font-medium text-slate-800">
                {session.naturalLanguageQuery}
              </p>
              <div className="mt-1 flex items-center gap-2 text-xs text-slate-500">
                <Clock size={12} />
                <span>{new Date(session.createdAt).toLocaleDateString()}</span>
                {session.executionTimeMs && (
                  <>
                    <span>·</span>
                    <span>{session.executionTimeMs}ms</span>
                  </>
                )}
              </div>
            </div>
            <div className="flex items-center gap-1">
              <span className={`rounded-full px-2 py-0.5 text-[10px] font-medium capitalize ${getStatusColor(session.status)}`}>
                {session.status}
              </span>
              <button
                onClick={() => onReplay(session)}
                className="rounded-md p-1.5 text-slate-400 opacity-0 transition-opacity hover:bg-blue-50 hover:text-blue-600 group-hover:opacity-100"
                title="Replay query"
              >
                <Play size={14} />
              </button>
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}
