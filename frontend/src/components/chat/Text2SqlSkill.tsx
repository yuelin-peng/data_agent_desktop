import React, { useCallback, useState } from 'react'
import { useText2SqlStream } from '../../hooks/useText2SqlStream'
import { useText2SqlStore } from '../../stores/text2sqlStore'
import { SqlPreviewCard } from './SqlPreviewCard'
import { ResultTable } from './ResultTable'
import { TableTags } from './TableTags'
import { Brain, Sparkles, Database, AlertCircle } from 'lucide-react'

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
        store.setPipeline(sessionId, {
          tables: event.payload.tables,
          matchScores: event.payload.match_scores || {},
          confidence: event.payload.confidence,
          reasoning: event.payload.reasoning,
          fromCache: event.payload.from_cache,
          fromLLM: event.payload.from_llm,
          loading: false
        })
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

  const isDiscoveryStage = pipeline?.stage === 'discovery'
  const showLLMBadge = pipeline?.fromLLM && !pipeline?.fromCache
  const showCacheBadge = pipeline?.fromCache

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
        <div className="flex items-center gap-2 text-xs text-slate-500">
          <span>Stage: <span className="font-medium capitalize">{pipeline.stage}</span></span>
          {isDiscoveryStage && (
            <span className="flex items-center gap-1 text-blue-600">
              <Brain size={12} className="animate-pulse" />
              LLM analyzing...
            </span>
          )}
        </div>
      )}

      {showLLMBadge && (
        <div className="flex items-center gap-1.5 rounded-full bg-purple-50 px-2 py-1 text-xs text-purple-700 border border-purple-100 w-fit">
          <Sparkles size={12} />
          <span>LLM-selected</span>
        </div>
      )}

      {showCacheBadge && (
        <div className="flex items-center gap-1.5 rounded-full bg-green-50 px-2 py-1 text-xs text-green-700 border border-green-100 w-fit">
          <Database size={12} />
          <span>From cache</span>
        </div>
      )}

      {pipeline?.tables && pipeline.tables.length > 0 && (
        <TableTags
          tables={pipeline.tables}
          matchScores={pipeline.matchScores}
          confidence={pipeline.confidence}
          reasoning={pipeline.reasoning}
        />
      )}

      {pipeline?.reasoning && (
        <div className="rounded-md bg-slate-50 p-3 text-xs text-slate-600 border border-slate-200">
          <div className="flex items-center gap-1.5 mb-1 font-medium text-slate-700">
            <Brain size={12} />
            Reasoning
          </div>
          {pipeline.reasoning}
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
          <div className="flex items-center gap-2 mb-1">
            <AlertCircle size={16} />
            <strong>Error</strong>
          </div>
          {pipeline.error.message}
        </div>
      )}
    </div>
  )
}
