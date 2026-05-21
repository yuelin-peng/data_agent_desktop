import React, { useState, useRef, useEffect, useCallback } from 'react'
import { Send, Loader2, Database, Sparkles, MessageSquare, AlertCircle, CheckCircle, Table, Code } from 'lucide-react'
import { Events } from '@wailsio/runtime'
import * as App from '../lib/bindings'

interface ChatMessage {
  id: string
  role: 'user' | 'assistant' | 'system'
  content: string
  sql?: string
  result?: any
  error?: any
  createdAt: number
}

interface PipelineStep {
  id: string
  label: string
  status: 'pending' | 'active' | 'completed' | 'error'
  detail?: string
}

export const ChatPage: React.FC = () => {
  const [input, setInput] = useState('')
  const [messages, setMessages] = useState<ChatMessage[]>([])
  const [connectionId, setConnectionId] = useState('')
  const [connections, setConnections] = useState<Array<{id: string, name: string}>>([])
  const [pipelineSteps, setPipelineSteps] = useState<PipelineStep[]>([])
  const [discoveredTables, setDiscoveredTables] = useState<string[]>([])
  const [generatedSQL, setGeneratedSQL] = useState('')
  const [isProcessing, setIsProcessing] = useState(false)
  const [currentError, setCurrentError] = useState<string | null>(null)
  const messagesEndRef = useRef<HTMLDivElement>(null)
  const activeSessionRef = useRef<string>('')

  useEffect(() => {
    loadConnections()
  }, [])

  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' })
  }, [messages, pipelineSteps, generatedSQL])

  // Use refs to avoid stale closures in event handler
  const generatedSQLRef = useRef('')
  const isProcessingRef = useRef(false)
  
  useEffect(() => { generatedSQLRef.current = generatedSQL }, [generatedSQL])
  useEffect(() => { isProcessingRef.current = isProcessing }, [isProcessing])

  // Listen to Text2SQL events - subscribe ONCE only
  useEffect(() => {
    const handler = (data: any) => {
      console.log('[Text2SQL Event]', data)
      
      if (data.session_id !== activeSessionRef.current) {
        return
      }

      switch (data.event) {
        case 'status': {
          const stage = data.payload?.stage || ''
          const message = data.payload?.message || ''
          updatePipelineStage(stage, message)
          break
        }
        case 'tables': {
          const tables = data.payload?.tables || []
          setDiscoveredTables(tables)
          updatePipelineStage('tables', `Found ${tables.length} relevant tables`)
          break
        }
        case 'sql': {
          const sql = data.payload?.sql || ''
          setGeneratedSQL(sql)
          updatePipelineStage('sql', 'SQL generated')
          break
        }
        case 'result': {
          const result = data.payload
          setIsProcessing(false)
          updatePipelineStage('result', `Query executed in ${result?.execution_time_ms || 0}ms`)
          addAssistantMessage(result, generatedSQLRef.current)
          break
        }
        case 'error': {
          const errorMsg = data.payload?.message || 'Unknown error'
          const errorDetail = data.payload?.detail || ''
          setIsProcessing(false)
          setCurrentError(`${errorMsg}${errorDetail ? `: ${errorDetail}` : ''}`)
          updatePipelineStage('error', errorMsg, true)
          addErrorMessage(errorMsg, errorDetail)
          break
        }
        case 'complete': {
          setIsProcessing(false)
          // If still processing and no result/error shown, mark complete
          if (isProcessingRef.current) {
            updatePipelineStage('complete', 'Done')
          }
          break
        }
      }
    }

    console.log('[ChatPage] Subscribing to text2sql:stream events')
    const unsubscribe = Events.On('text2sql:stream', handler)
    return () => {
      console.log('[ChatPage] Unsubscribing from text2sql:stream events')
      unsubscribe()
    }
  }, []) // EMPTY dependency array - subscribe only once

  const updatePipelineStage = (stage: string, detail: string, isError = false) => {
    setPipelineSteps(prev => {
      const steps = [...prev]
      const stageMap: Record<string, string> = {
        'input': '1',
        'discovery': '2',
        'tables': '2',
        'generation': '3',
        'sql': '3',
        'audit': '4',
        'execution': '5',
        'result': '5',
        'error': '6',
        'complete': '6'
      }
      
      // Look up step by mapped ID (e.g., "input" → "1")
      const stepId = stageMap[stage] || stage
      const stepIndex = steps.findIndex(s => s.id === stepId)
      if (stepIndex >= 0) {
        steps[stepIndex] = {
          ...steps[stepIndex],
          status: isError ? 'error' : 'completed',
          detail
        }
      }
      
      // Activate next step
      const currentStageNum = parseInt(stepId)
      steps.forEach((step, idx) => {
        const stepNum = parseInt(step.id)
        if (stepNum > currentStageNum && step.status === 'pending') {
          steps[idx] = { ...step, status: 'active' }
        }
      })
      
      return steps
    })
  }

  const addAssistantMessage = (result: any, sql: string) => {
    const rowCount = result?.rows?.length || 0
    const executionTime = result?.execution_time_ms || 0
    
    setMessages(prev => [
      ...prev,
      {
        id: crypto.randomUUID(),
        role: 'assistant',
        content: `Query executed successfully in ${executionTime}ms. Found ${rowCount} result${rowCount !== 1 ? 's' : ''}.`,
        sql,
        result,
        createdAt: Date.now()
      }
    ])
  }

  const addErrorMessage = (message: string, detail: string) => {
    setMessages(prev => [
      ...prev,
      {
        id: crypto.randomUUID(),
        role: 'system',
        content: `Error: ${message}${detail ? ` (${detail})` : ''}`,
        createdAt: Date.now()
      }
    ])
  }

  const loadConnections = async () => {
    try {
      const list = await App.ConnectionList()
      setConnections(list.map((c: any) => ({ id: c.id, name: c.name })))
      if (list.length > 0 && !connectionId) {
        setConnectionId(list[0].id)
      }
    } catch (err: any) {
      console.error('Failed to load connections:', err)
    }
  }

  const handleSubmit = useCallback(async (e: React.FormEvent) => {
    e.preventDefault()
    if (!input.trim() || !connectionId || isProcessing) return

    const sessionId = `session-${Date.now()}`
    activeSessionRef.current = sessionId

    // Reset state
    setPipelineSteps([
      { id: '1', label: 'Analyze Query', status: 'active', detail: 'Processing query...' },
      { id: '2', label: 'Discover Tables', status: 'pending' },
      { id: '3', label: 'Generate SQL', status: 'pending' },
      { id: '4', label: 'Security Audit', status: 'pending' },
      { id: '5', label: 'Execute Query', status: 'pending' },
    ])
    setDiscoveredTables([])
    setGeneratedSQL('')
    setCurrentError(null)
    setIsProcessing(true)

    const userMessage: ChatMessage = {
      id: crypto.randomUUID(),
      role: 'user',
      content: input.trim(),
      createdAt: Date.now()
    }

    setMessages(prev => [...prev, userMessage])
    setInput('')

    try {
      await App.Text2SqlExecute(sessionId, connectionId, userMessage.content)
    } catch (err: any) {
      setIsProcessing(false)
      setCurrentError(err.message)
      addErrorMessage(err.message, '')
    }
  }, [input, connectionId, isProcessing])

  return (
    <div className="flex h-full flex-col bg-gray-50">
      {/* Top Bar */}
      <div className="flex items-center gap-3 border-b border-gray-200 bg-white px-6 py-3">
        <Database size={18} className="text-blue-500" />
        <select
          value={connectionId}
          onChange={e => setConnectionId(e.target.value)}
          className="min-w-[180px] appearance-none border-none bg-transparent text-sm font-medium text-gray-700 focus:outline-none cursor-pointer"
        >
          <option value="">Select database...</option>
          {connections.map(conn => (
            <option key={conn.id} value={conn.id}>{conn.name}</option>
          ))}
        </select>
        <div className="flex-1" />
        {isProcessing && (
          <div className="flex items-center gap-2 text-sm text-blue-600 bg-blue-50 px-3 py-1.5 rounded-full">
            <Loader2 size={14} className="animate-spin" />
            <span>Processing...</span>
          </div>
        )}
      </div>

      {/* Messages Area */}
      <div className="flex-1 overflow-y-auto px-6 py-6">
        {messages.length === 0 ? (
          <div className="flex h-full flex-col items-center justify-center text-gray-400">
            <div className="mb-6 flex h-16 w-16 items-center justify-center rounded-2xl bg-blue-50">
              <MessageSquare size={28} className="text-blue-300" />
            </div>
            <h2 className="mb-2 text-xl font-semibold text-gray-700">Ask your database a question</h2>
            <p className="mb-8 max-w-sm text-center text-sm text-gray-400">
              Select a database and ask questions in natural language. <br/>
              <span className="text-xs">Example: "How many users registered last month?"</span>
            </p>
          </div>
        ) : (
          <div className="mx-auto max-w-3xl space-y-6">
            {messages.map((message) => (
              <div key={message.id} className="animate-in fade-in slide-in-from-bottom-2 duration-300">
                <div className={`flex gap-3 ${message.role === 'user' ? 'flex-row-reverse' : 'flex-row'}`}>
                  <div className={`flex h-9 w-9 shrink-0 items-center justify-center rounded-xl ${
                    message.role === 'user'
                      ? 'bg-blue-600 shadow-sm'
                      : message.role === 'system'
                      ? 'bg-red-100'
                      : 'bg-gray-100'
                  }`}>
                    {message.role === 'user' ? (
                      <span className="text-white text-xs font-bold">You</span>
                    ) : message.role === 'system' ? (
                      <AlertCircle size={16} className="text-red-500" />
                    ) : (
                      <Sparkles size={16} className="text-blue-500" />
                    )}
                  </div>
                  <div className="flex max-w-[80%] flex-col gap-1">
                    <div className={`rounded-2xl px-5 py-3.5 ${
                      message.role === 'user'
                        ? 'bg-blue-600 text-white shadow-sm'
                        : message.role === 'system'
                        ? 'bg-red-50 text-red-800 shadow-sm border border-red-100'
                        : 'bg-white text-gray-800 shadow-sm border border-gray-100'
                    }`}>
                      <p className="text-[15px] leading-relaxed">{message.content}</p>
                    </div>
                    <span className={`px-1 text-[11px] text-gray-400 ${
                      message.role === 'user' ? 'text-right' : ''
                    }`}>
                      {message.role === 'user' ? 'You' : message.role === 'system' ? 'Error' : 'Assistant'} · {new Date(message.createdAt).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}
                    </span>
                  </div>
                </div>
                
                {/* SQL Preview */}
                {message.sql && (
                  <div className="ml-12 mt-3">
                    <div className="bg-gray-900 rounded-xl overflow-hidden shadow-sm">
                      <div className="flex items-center gap-2 px-4 py-2 bg-gray-800 border-b border-gray-700">
                        <Code size={14} className="text-gray-400" />
                        <span className="text-xs font-medium text-gray-400">Generated SQL</span>
                      </div>
                      <div className="p-4 overflow-x-auto">
                        <pre className="text-sm font-mono text-green-400">{message.sql}</pre>
                      </div>
                    </div>
                  </div>
                )}
                
                {/* Results Table */}
                {message.result && (
                  <div className="ml-12 mt-3">
                    <div className="bg-white rounded-xl border border-gray-200 shadow-sm overflow-hidden">
                      <div className="flex items-center gap-2 px-4 py-2 bg-gray-50 border-b border-gray-200">
                        <Table size={14} className="text-gray-500" />
                        <span className="text-xs font-medium text-gray-600">
                          Results ({message.result.rows?.length || 0} rows)
                        </span>
                        {message.result.execution_time_ms > 0 && (
                          <span className="text-xs text-gray-400 ml-auto">
                            {message.result.execution_time_ms}ms
                          </span>
                        )}
                      </div>
                      <div className="overflow-x-auto max-h-96 overflow-y-auto">
                        <table className="w-full text-sm">
                          <thead className="bg-gray-50 sticky top-0">
                            <tr>
                              {message.result.headers?.map((h: any) => (
                                <th key={h.key} className="px-4 py-2.5 text-left text-xs font-semibold text-gray-600 uppercase tracking-wider border-b">
                                  {h.display_name || h.key}
                                </th>
                              ))}
                            </tr>
                          </thead>
                          <tbody className="divide-y divide-gray-100">
                            {message.result.rows?.map((row: any, i: number) => (
                              <tr key={i} className="hover:bg-gray-50 transition-colors">
                                {message.result.headers?.map((h: any) => (
                                  <td key={h.key} className="px-4 py-2.5 text-gray-700 whitespace-nowrap">
                                    {row[h.key] !== null && row[h.key] !== undefined 
                                      ? String(row[h.key]) 
                                      : <span className="text-gray-300 italic">NULL</span>
                                    }
                                  </td>
                                ))}
                              </tr>
                            ))}
                          </tbody>
                        </table>
                      </div>
                      {message.result.has_more && (
                        <div className="px-4 py-2 text-xs text-gray-400 bg-gray-50 border-t text-center">
                          More results available
                        </div>
                      )}
                    </div>
                  </div>
                )}
              </div>
            ))}
            
            {/* Live Pipeline Progress */}
            {isProcessing && pipelineSteps.length > 0 && (
              <div className="ml-12 animate-in fade-in slide-in-from-bottom-2 duration-300">
                <div className="bg-white rounded-xl border border-gray-200 shadow-sm p-4">
                  <div className="flex items-center gap-2 mb-4">
                    <Loader2 size={16} className="animate-spin text-blue-500" />
                    <span className="text-sm font-medium text-gray-700">Processing your query</span>
                  </div>
                  
                  {/* Pipeline Steps */}
                  <div className="space-y-2">
                    {pipelineSteps.map((step, index) => (
                      <div key={step.id} className="flex items-center gap-3">
                        <div className={`flex h-6 w-6 items-center justify-center rounded-full text-xs font-bold ${
                          step.status === 'completed'
                            ? 'bg-green-100 text-green-600'
                            : step.status === 'active'
                            ? 'bg-blue-100 text-blue-600'
                            : step.status === 'error'
                            ? 'bg-red-100 text-red-600'
                            : 'bg-gray-100 text-gray-400'
                        }`}>
                          {step.status === 'completed' ? (
                            <CheckCircle size={14} />
                          ) : step.status === 'error' ? (
                            <AlertCircle size={14} />
                          ) : (
                            index + 1
                          )}
                        </div>
                        <div className="flex-1">
                          <div className={`text-sm ${
                            step.status === 'active' ? 'font-medium text-gray-900' : 'text-gray-600'
                          }`}>
                            {step.label}
                          </div>
                          {step.detail && (
                            <div className="text-xs text-gray-400">{step.detail}</div>
                          )}
                        </div>
                        {step.status === 'active' && (
                          <Loader2 size={14} className="animate-spin text-blue-500" />
                        )}
                      </div>
                    ))}
                  </div>
                  
                  {/* Discovered Tables */}
                  {discoveredTables.length > 0 && (
                    <div className="mt-4 pt-4 border-t border-gray-100">
                      <div className="text-xs font-medium text-gray-500 mb-2">Discovered Tables</div>
                      <div className="flex flex-wrap gap-1.5">
                        {discoveredTables.map(table => (
                          <span key={table} className="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-blue-50 text-blue-700 text-xs font-medium">
                            <Table size={12} />
                            {table}
                          </span>
                        ))}
                      </div>
                    </div>
                  )}
                  
                  {/* Generated SQL */}
                  {generatedSQL && (
                    <div className="mt-4 pt-4 border-t border-gray-100">
                      <div className="text-xs font-medium text-gray-500 mb-2">Generated SQL</div>
                      <div className="bg-gray-900 rounded-lg p-3 overflow-x-auto">
                        <pre className="text-xs font-mono text-green-400">{generatedSQL}</pre>
                      </div>
                    </div>
                  )}
                  
                  {/* Current Error */}
                  {currentError && (
                    <div className="mt-4 p-3 bg-red-50 rounded-lg border border-red-100">
                      <div className="flex items-center gap-2 text-red-700 text-sm">
                        <AlertCircle size={16} />
                        <span>{currentError}</span>
                      </div>
                    </div>
                  )}
                </div>
              </div>
            )}
            
            <div ref={messagesEndRef} />
          </div>
        )}
      </div>

      {/* Input Area */}
      <div className="border-t border-gray-200 bg-white px-6 py-4">
        <form onSubmit={handleSubmit} className="mx-auto flex max-w-3xl gap-3">
          <div className="relative flex-1">
            <input
              value={input}
              onChange={e => setInput(e.target.value)}
              placeholder={
                !connectionId
                  ? 'Select a database connection first...'
                  : 'Ask a question about your data...'
              }
              disabled={!connectionId || isProcessing}
              className="h-12 w-full rounded-xl border border-gray-200 bg-gray-50 pl-5 pr-4 text-sm text-gray-800 placeholder:text-gray-400 transition-all focus:border-blue-400 focus:bg-white focus:shadow-sm focus:outline-none focus:ring-2 focus:ring-blue-100 disabled:opacity-50"
            />
          </div>
          <button
            type="submit"
            disabled={!input.trim() || !connectionId || isProcessing}
            className="flex h-12 w-12 items-center justify-center rounded-xl bg-blue-600 text-white shadow-sm transition-all hover:bg-blue-700 active:scale-95 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {isProcessing ? (
              <Loader2 size={18} className="animate-spin" />
            ) : (
              <Send size={18} />
            )}
          </button>
        </form>
        <p className="mt-2 text-center text-[11px] text-gray-400">
          {connectionId 
            ? 'Press Enter to send · Queries are audited for safety'
            : 'Select a database connection to start querying'
          }
        </p>
      </div>
    </div>
  )
}

export default ChatPage
