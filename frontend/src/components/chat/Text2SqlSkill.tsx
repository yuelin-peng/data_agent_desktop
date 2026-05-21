import React, { useCallback, useState } from 'react'
import { useText2SqlStream } from '../../hooks/useText2SqlStream'
import { useText2SqlStore } from '../../stores/text2sqlStore'
import { SqlPreviewCard } from './SqlPreviewCard'
import { ResultTable } from './ResultTable'

interface Text2SqlSkillProps {
  sessionId: string
  connectionId: string
}

export const Text2SqlSkill: React.FC<Text2SqlSkillProps> = ({ sessionId, connectionId }) => {
  const [query, setQuery] = useState('')
  const { execute } = useText2SqlStream(sessionId, (event) => {
    const store = useText2SqlStore.getState()

    switch (event.event) {
      case 'status':
        store.setPipeline(sessionId, { stage: event.payload.stage, loading: true })
        break
      case 'tables':
        store.setPipeline(sessionId, { tables: event.payload.tables })
        break
      case 'sql':
        store.setPipeline(sessionId, { sql: event.payload.sql })
        break
      case 'result':
        store.setPipeline(sessionId, { result: event.payload, loading: false })
        break
      case 'error':
        store.setPipeline(sessionId, { error: event.payload, loading: false })
        break
      case 'complete':
        store.setPipeline(sessionId, { loading: false })
        break
    }
  })

  const pipeline = useText2SqlStore((state) => state.pipelines[sessionId])

  const handleSubmit = useCallback(async () => {
    if (!query.trim()) return
    useText2SqlStore.getState().resetPipeline(sessionId)
    await execute(connectionId, query)
  }, [query, sessionId, connectionId, execute])

  return (
    <div className="space-y-4">
      <div className="flex gap-2">
        <input
          type="text"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder="Ask a question about your data..."
          className="flex-1 rounded-md border border-slate-300 px-3 py-2 text-sm focus:border-blue-500 focus:outline-none"
          onKeyDown={(e) => e.key === 'Enter' && handleSubmit()}
        />
        <button
          onClick={handleSubmit}
          disabled={pipeline?.loading}
          className="rounded-md bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-50"
        >
          {pipeline?.loading ? 'Running...' : 'Run SQL'}
        </button>
      </div>

      {pipeline?.stage && (
        <div className="text-xs text-slate-500">
          Stage: <span className="font-medium capitalize">{pipeline.stage}</span>
        </div>
      )}

      {pipeline?.tables && pipeline.tables.length > 0 && (
        <div className="flex flex-wrap gap-2">
          {pipeline.tables.map((table: string) => (
            <span key={table} className="rounded-full bg-blue-100 px-2 py-1 text-xs text-blue-700">
              {table}
            </span>
          ))}
        </div>
      )}

      {pipeline?.sql && <SqlPreviewCard sql={pipeline.sql} />}

      {pipeline?.result && (
        <ResultTable
          headers={pipeline.result.headers}
          rows={pipeline.result.rows}
          executionTimeMs={pipeline.result.execution_time_ms}
          hasMore={pipeline.result.has_more}
        />
      )}

      {pipeline?.error && (
        <div className="rounded-lg bg-red-50 p-4 text-sm text-red-700">
          <strong>Error:</strong> {pipeline.error.message}
        </div>
      )}
    </div>
  )
}
