import React, { useState, useRef, useEffect, useCallback } from 'react'
import { Send, Loader2, Database, Sparkles, MessageSquare, AlertCircle, CheckCircle, Table, Code, Plus, Copy, Check } from 'lucide-react'
import * as App from '../lib/bindings'
import { ModelConfigModal } from '../components/chat/ModelConfigModal'
import { SessionSidebar } from '../components/chat/SessionSidebar'
import { PinButton } from '../components/chat/PinButton'
import { useSessionStore } from '../stores/sessionStore'
import { startAutoSave, loadDraft, clearDraft } from '../components/chat/AutoSaveDraft'

interface ChatMessage {
  id: string
  role: 'user' | 'assistant' | 'system'
  content: string
  sql?: string
  result?: any
  error?: any
  createdAt: number
  modelConfigId?: string // ID of the LLM model used for this message
  // Pipeline process info for history
  pipelineSteps?: PipelineStep[]
  discoveredTables?: string[]
  generatedSQL?: string
  currentError?: string | null
}

interface PipelineStep {
  id: string
  label: string
  status: 'pending' | 'active' | 'completed' | 'error'
  detail?: string
}

const ACTIVE_SESSION_KEY = 'chat:activeSessionId'
const ACTIVE_CONNECTION_KEY = 'chat:activeConnectionId'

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
  const [showModelConfig, setShowModelConfig] = useState(false)
  const [showSidebar, setShowSidebar] = useState(true)
  const [isInitializing, setIsInitializing] = useState(true)
  const [copiedId, setCopiedId] = useState<string | null>(null)
  const messagesEndRef = useRef<HTMLDivElement>(null)
  const activeSessionRef = useRef<string>('')
  const pendingSessionRef = useRef<string>('')
  const pollIntervalRef = useRef<ReturnType<typeof setInterval>>()
  const generatedSQLRef = useRef<string>('')
  const pipelineStepsRef = useRef<PipelineStep[]>([])
  const discoveredTablesRef = useRef<string[]>([])
  const currentErrorRef = useRef<string | null>(null)

  // Session store integration
  const { 
    groups,
    setGroups, 
    setActiveSession, 
    activeSession, 
    setActiveMessages,
    removeSession
  } = useSessionStore()

  // Persist active session to localStorage whenever it changes
  useEffect(() => {
    if (activeSession?.id) {
      localStorage.setItem(ACTIVE_SESSION_KEY, activeSession.id)
    } else {
      localStorage.removeItem(ACTIVE_SESSION_KEY)
    }
  }, [activeSession?.id])

  // Persist connection ID to localStorage whenever it changes
  useEffect(() => {
    if (connectionId) {
      localStorage.setItem(ACTIVE_CONNECTION_KEY, connectionId)
    } else {
      localStorage.removeItem(ACTIVE_CONNECTION_KEY)
    }
  }, [connectionId])

  // Initialize page: restore session state if returning from another page
  useEffect(() => {
    const init = async () => {
      setIsInitializing(true)
      try {
        // Step 1: Load connections (always needed for the dropdown)
        const connectionList = await loadConnections()

        // Step 2: Load sessions (capture fresh data, don't rely on stale closure)
        const freshGroups = await loadSessions()

        // Step 3: Try to restore from localStorage first (most reliable)
        const persistedSessionId = localStorage.getItem(ACTIVE_SESSION_KEY)
        const persistedConnectionId = localStorage.getItem(ACTIVE_CONNECTION_KEY)

        if (persistedSessionId) {
          console.log('[Chat Init] Restoring from localStorage, sessionId:', persistedSessionId)
          const restored = await restoreSessionById(persistedSessionId)
          if (restored) {
            console.log('[Chat Init] Successfully restored session from localStorage')
            setIsInitializing(false)
            return
          }
        }

        // Step 4: Fall back to store's activeSession
        const storedSession = useSessionStore.getState().activeSession
        if (storedSession?.id) {
          console.log('[Chat Init] Restoring from store, sessionId:', storedSession.id)
          pendingSessionRef.current = storedSession.id
          const restored = await restoreSessionState(storedSession)
          if (restored && pendingSessionRef.current === storedSession.id) {
            console.log('[Chat Init] Successfully restored session from store')
            setIsInitializing(false)
            return
          }
        }

        // Step 5: No session to restore — initialize for current or persisted connection
        // Use freshGroups (not the stale `groups` closure) to find existing sessions
        const targetConnectionId = connectionId || persistedConnectionId || ''
        if (targetConnectionId) {
          console.log('[Chat Init] No session found, initializing for connection:', targetConnectionId)
          await initializeSessionForConnection(targetConnectionId, undefined, freshGroups)
        } else if (connectionList.length > 0) {
          console.log('[Chat Init] No session found, initializing for first connection:', connectionList[0].id)
          setConnectionId(connectionList[0].id)
          await initializeSessionForConnection(connectionList[0].id, undefined, freshGroups)
        }
      } catch (err) {
        console.error('[Chat Init] Initialization failed:', err)
      } finally {
        setIsInitializing(false)
      }
    }

    init()

    return () => {
      if (pollIntervalRef.current) clearInterval(pollIntervalRef.current)
    }
  }, [])

  // Restore session by ID from backend
  const restoreSessionById = async (sessionId: string): Promise<boolean> => {
    pendingSessionRef.current = sessionId
    try {
      const session = await App.GetSession(sessionId)
      return await restoreSessionState(session)
    } catch (err) {
      console.error('[Chat Init] Failed to restore session by ID:', err)
      return false
    }
  }

  // Restore session state when returning from another page
  const restoreSessionState = async (session: any): Promise<boolean> => {
    try {
      if (!session?.id) {
        console.warn('[Chat Init] Invalid session object:', session)
        return false
      }

      // Handle both camelCase and PascalCase field names for backward compatibility
      const connId = session.connectionId || session.ConnectionID || ''
      const sessionId = session.id || session.ID || ''

      if (!connId || !sessionId) {
        console.warn('[Chat Init] Session missing connectionId or id:', session)
        return false
      }

      setConnectionId(connId)
      setActiveSession(session)

      // Load messages for this session
      // @ts-ignore
      const msgs = await App.GetSessionMessages(sessionId, 0, 50)
      if (pendingSessionRef.current !== sessionId) return false
      const messageList = msgs || []
      setActiveMessages(messageList)

      // Sync local messages state with stored messages
      const restoredMessages: ChatMessage[] = messageList.map((m: any) => parseMessageMetadata(m))
      setMessages(restoredMessages)

      // Load draft if exists
      const draft = await loadDraft(sessionId)
      if (draft) setInput(draft)

      activeSessionRef.current = sessionId

      // Check if there's a pending pipeline for this session and resume polling
      await checkAndResumePolling(sessionId)

      return true
    } catch (err) {
      console.error('[Chat Init] Failed to restore session state:', err)
      return false
    }
  }

  const loadSessions = async () => {
    try {
      // @ts-ignore
      const sessionGroups = await App.ListSessionGroups()
      setGroups(sessionGroups || [])
      return sessionGroups || []
    } catch (err) {
      console.error('Failed to load sessions:', err)
      return []
    }
  }

  const handleRenameSession = async (sessionId: string, name: string) => {
    try {
      // @ts-ignore
      await App.RenameSession(sessionId, name)
      await loadSessions()
    } catch (err) {
      console.error('Failed to rename session:', err)
      alert('Failed to rename session')
    }
  }

  const handleDeleteSession = async (sessionId: string) => {
    try {
      // @ts-ignore
      await App.DeleteSession(sessionId)
      removeSession(sessionId)
      if (activeSession?.id === sessionId) {
        setActiveSession(null)
        setMessages([])
        setActiveMessages([])
        setInput('')
        localStorage.removeItem(ACTIVE_SESSION_KEY)
      }
    } catch (err) {
      console.error('Failed to delete session:', err)
      alert('Failed to delete session')
    }
  }

  const handleSelectSession = async (sessionId: string) => {
    pendingSessionRef.current = sessionId
    try {
      resetSessionUIState()

      // @ts-ignore
      const session = await App.GetSession(sessionId)
      if (pendingSessionRef.current !== sessionId) return
      setActiveSession(session)

      // Load messages for this session
      // @ts-ignore
      const msgs = await App.GetSessionMessages(sessionId, 0, 50)
      if (pendingSessionRef.current !== sessionId) return
      const messageList = msgs || []
      setActiveMessages(messageList)

      // Sync local messages state
      const restoredMessages: ChatMessage[] = messageList.map((m: any) => parseMessageMetadata(m))
      setMessages(restoredMessages)

      // Load draft if exists
      const draft = await loadDraft(sessionId)
      if (draft) setInput(draft)

      activeSessionRef.current = sessionId

      // Update connectionId to match this session
      const connId = session.connectionId || session.ConnectionID || ''
      if (connId) setConnectionId(connId)

      // Check if there's a pending pipeline for this session and resume polling
      await checkAndResumePolling(sessionId)
    } catch (err) {
      console.error('Failed to select session:', err)
    }
  }

  // Parse message metadata to reconstruct full UI state (SQL, results, pipeline)
  const parseMessageMetadata = (m: any): ChatMessage => {
    const base: ChatMessage = {
      id: m.id || m.ID,
      role: (m.role || m.Role || 'assistant') as 'user' | 'assistant' | 'system',
      content: m.content || m.Content || '',
      createdAt: new Date(m.timestamp || m.Timestamp).getTime() || Date.now(),
      modelConfigId: m.modelId || m.ModelID
    }
    if (m.metadata || m.Metadata) {
      try {
        const meta = JSON.parse(m.metadata || m.Metadata)
        if (meta.sql) base.sql = meta.sql
        if (meta.result) base.result = meta.result
        if (meta.pipelineSteps) base.pipelineSteps = meta.pipelineSteps
        if (meta.discoveredTables) base.discoveredTables = meta.discoveredTables
        if (meta.generatedSQL) base.generatedSQL = meta.generatedSQL
        if (meta.currentError) base.currentError = meta.currentError
      } catch {
        // ignore invalid metadata
      }
    }
    return base
  }

  // Reset all transient UI state when switching sessions
  const resetSessionUIState = () => {
    if (pollIntervalRef.current) {
      clearInterval(pollIntervalRef.current)
      pollIntervalRef.current = undefined
    }
    setPipelineSteps([])
    setDiscoveredTables([])
    setGeneratedSQL('')
    setCurrentError(null)
    setIsProcessing(false)
    pipelineStepsRef.current = []
    discoveredTablesRef.current = []
    generatedSQLRef.current = ''
    currentErrorRef.current = null
  }

  const handleCreateSession = async () => {
    // Auto-select first connection if none selected
    let targetConnectionId = connectionId
    if (!targetConnectionId && connections.length > 0) {
      targetConnectionId = connections[0].id
      setConnectionId(targetConnectionId)
    }

    if (!targetConnectionId) {
      setShowModelConfig(true)
      return
    }

    try {
      resetSessionUIState()
      // @ts-ignore
      const session = await App.CreateSession(targetConnectionId, 'New Session')
      const sessionId = session.id || session.ID || ''
      pendingSessionRef.current = sessionId
      if (pendingSessionRef.current !== sessionId) return
      setActiveSession(session)
      setMessages([])
      setActiveMessages([])
      setInput('')
      await loadSessions()
      activeSessionRef.current = sessionId
    } catch (err) {
      console.error('Failed to create session:', err)
      alert('Failed to create session. Please try again.')
    }
  }

  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' })
  }, [messages, pipelineSteps, generatedSQL])

  // Keep refs in sync with state so processEvents and message creation always read latest values
  useEffect(() => {
    generatedSQLRef.current = generatedSQL
  }, [generatedSQL])

  useEffect(() => {
    pipelineStepsRef.current = pipelineSteps
  }, [pipelineSteps])

  useEffect(() => {
    discoveredTablesRef.current = discoveredTables
  }, [discoveredTables])

  useEffect(() => {
    currentErrorRef.current = currentError
  }, [currentError])

  const loadConnections = async () => {
    try {
      const list = await App.ConnectionList()
      setConnections(list.map((c: any) => ({ id: c.id, name: c.name })))
      return list
    } catch (err: any) {
      console.error('Failed to load connections:', err)
      return []
    }
  }

  /** Find the most recent session for a connection from a given groups array */
  const findMostRecentSession = (connId: string, sessionGroups: any[]) => {
    const group = sessionGroups.find((g: any) => g.connectionId === connId)
    if (group && group.sessions && group.sessions.length > 0) {
      return group.sessions[0]
    }
    return null
  }

  // Initialize session for a connection: use existing or create new
  // Pass freshGroups explicitly to avoid stale closure issues
  const initializeSessionForConnection = async (
    connId: string,
    targetSessionId?: string,
    freshGroups?: any[]
  ) => {
    if (!connId) return

    // Use passed-in groups or fall back to the (possibly stale) state
    const sessionGroups = freshGroups || groups
    const existingSession = findMostRecentSession(connId, sessionGroups)

    if (existingSession) {
      const sessionId = existingSession.id
      pendingSessionRef.current = targetSessionId || sessionId
      // Use the most recent session
      setActiveSession(existingSession)
      try {
        // @ts-ignore
        const msgs = await App.GetSessionMessages(sessionId, 0, 50)
        if (pendingSessionRef.current !== (targetSessionId || sessionId)) return
        const messageList = msgs || []
        setActiveMessages(messageList)

        const restoredMessages: ChatMessage[] = messageList.map((m: any) => parseMessageMetadata(m))
        setMessages(restoredMessages)
        activeSessionRef.current = sessionId
      } catch (err) {
        console.error('Failed to load session messages:', err)
      }
    } else {
      // Create a new session for this connection only if none exists
      try {
        // @ts-ignore
        const session = await App.CreateSession(connId, 'New Session')
        const sessionId = session.id || session.ID || ''
        pendingSessionRef.current = targetSessionId || sessionId
        if (pendingSessionRef.current !== (targetSessionId || sessionId)) return
        setActiveSession(session)
        setMessages([])
        setActiveMessages([])
        await loadSessions()
        activeSessionRef.current = sessionId
      } catch (err: any) {
        console.error('Failed to create initial session:', err)
      }
    }
  }

  const processEvents = async (events: any[], expectedSessionId: string) => {
    for (const data of events) {
      // Strict session isolation: only process events belonging to the expected session
      if (data.session_id !== expectedSessionId) {
        console.warn(`[Chat] Ignoring event for session ${data.session_id}, expected ${expectedSessionId}`)
        continue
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
          discoveredTablesRef.current = tables
          updatePipelineStage('tables', `Found ${tables.length} relevant tables`)
          break
        }
        case 'sql': {
          const sql = data.payload?.sql || ''
          setGeneratedSQL(sql)
          generatedSQLRef.current = sql
          updatePipelineStage('sql', 'SQL generated')
          break
        }
        case 'result': {
          const result = data.payload
          setIsProcessing(false)
          updatePipelineStage('result', `${result?.rows?.length || 0} rows`)
          const rowCount = result?.rows?.length || 0
          const executionTime = result?.execution_time_ms || 0
          const assistantContent = `Query executed successfully in ${executionTime}ms. Found ${rowCount} result${rowCount !== 1 ? 's' : ''}.`
          const metadata = JSON.stringify({
            sql: generatedSQLRef.current,
            result,
            pipelineSteps: pipelineStepsRef.current,
            discoveredTables: discoveredTablesRef.current,
            generatedSQL: generatedSQLRef.current,
            currentError: currentErrorRef.current
          })
          // Persist assistant response to database using the event's session_id
          try {
            await App.SendMessage(expectedSessionId, 'assistant', assistantContent, '', metadata)
          } catch (err: any) {
            console.error('Failed to save assistant response:', err)
          }
          // Only update UI if this is still the active session
          if (expectedSessionId === activeSessionRef.current) {
            setMessages(prev => [
              ...prev,
              {
                id: crypto.randomUUID(),
                role: 'assistant',
                content: assistantContent,
                sql: generatedSQLRef.current,
                result,
                createdAt: Date.now(),
                pipelineSteps: [...pipelineStepsRef.current],
                discoveredTables: [...discoveredTablesRef.current],
                generatedSQL: generatedSQLRef.current,
                currentError: currentErrorRef.current
              }
            ])
          }
          break
        }
        case 'retry': {
          const attempt = data.payload?.attempt || 1
          const maxRetries = data.payload?.max_retries || 3
          const backoffMs = data.payload?.backoff_ms || 1000
          updatePipelineStage('generation', `LLM timeout, retrying (${attempt}/${maxRetries}) in ${backoffMs}ms...`)
          break
        }
        case 'error': {
          const errorMsg = data.payload?.message || 'Unknown error'
          const errorDetail = data.payload?.detail || ''
          const errorCode = data.payload?.code || 0
          // For LLM auth errors (4601-4604), show only user-friendly message; log detail for debugging
          const isAuthError = errorCode >= 4601 && errorCode <= 4604
          if (isAuthError && errorDetail) {
            console.error('[Auth Error Detail]', errorDetail)
          }
          const fullError = isAuthError ? errorMsg : `${errorMsg}${errorDetail ? `: ${errorDetail}` : ''}`
          setIsProcessing(false)
          setCurrentError(fullError)
          currentErrorRef.current = fullError
          updatePipelineStage('error', errorMsg, true)
          const errorContent = `Error: ${fullError}`
          const metadata = JSON.stringify({
            pipelineSteps: pipelineStepsRef.current,
            discoveredTables: discoveredTablesRef.current,
            generatedSQL: generatedSQLRef.current,
            currentError: fullError
          })
          // Persist error response to database using the event's session_id
          try {
            await App.SendMessage(expectedSessionId, 'assistant', errorContent, '', metadata)
          } catch (err: any) {
            console.error('Failed to save error response:', err)
          }
          // Only update UI if this is still the active session
          if (expectedSessionId === activeSessionRef.current) {
            setMessages(prev => [
              ...prev,
              {
                id: crypto.randomUUID(),
                role: 'system',
                content: errorContent,
                createdAt: Date.now(),
                pipelineSteps: [...pipelineStepsRef.current],
                discoveredTables: [...discoveredTablesRef.current],
                generatedSQL: generatedSQLRef.current,
                currentError: fullError
              }
            ])
          }
          break
        }
      }
    }
  }

  const startPolling = (sessionId: string) => {
    if (pollIntervalRef.current) clearInterval(pollIntervalRef.current)

    pollIntervalRef.current = setInterval(async () => {
      try {
        const [events, isDone] = await App.Text2SqlPollEvents(sessionId)
        if (events && events.length > 0) {
          await processEvents(events, sessionId)
        }
        if (isDone) {
          if (pollIntervalRef.current) clearInterval(pollIntervalRef.current)
          setIsProcessing(false)
        }
      } catch (err) {
        console.error('Poll error:', err)
      }
    }, 300)
  }

  // Check if a session has pending pipeline events and resume polling
  const checkAndResumePolling = async (sessionId: string) => {
    try {
      const [events, isDone] = await App.Text2SqlPollEvents(sessionId)
      if (events && events.length > 0) {
        await processEvents(events, sessionId)
      }
      if (!isDone) {
        // Pipeline is still running — resume polling
        setIsProcessing(true)
        startPolling(sessionId)
      }
    } catch (err: any) {
      console.error('[Chat] Error resuming polling:', err)
    }
  }

  const renderProcessPanel = (steps: PipelineStep[], tables: string[], sql: string | undefined, error: string | null | undefined, isLive: boolean) => (
    <div className={`ml-12 ${isLive ? 'animate-in fade-in slide-in-from-bottom-2 duration-300' : 'mt-3'}`}>
      <div className="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 shadow-sm p-4">
        <div className="flex items-center gap-2 mb-4">
          {isLive && isProcessing ? (
            <Loader2 size={16} className="animate-spin text-blue-500" />
          ) : (
            <CheckCircle size={16} className="text-green-500" />
          )}
          <span className="text-sm font-medium text-gray-700 dark:text-gray-300">
            {isLive && isProcessing ? 'Processing your query' : 'Query process'}
          </span>
        </div>

        <div className="space-y-2">
          {steps.map((step, index) => (
            <div key={step.id} className="flex items-center gap-3">
              <div className={`flex h-6 w-6 items-center justify-center rounded-full text-xs font-bold ${
                step.status === 'completed' ? 'bg-green-100 dark:bg-green-900/30 text-green-600 dark:text-green-400' :
                step.status === 'active' ? 'bg-blue-100 dark:bg-blue-900/30 text-blue-600 dark:text-blue-400' :
                step.status === 'error' ? 'bg-red-100 dark:bg-red-900/30 text-red-600 dark:text-red-400' :
                'bg-gray-100 dark:bg-gray-800 text-gray-400 dark:text-gray-500'
              }`}>
                {step.status === 'completed' ? <CheckCircle size={14} /> : step.status === 'error' ? <AlertCircle size={14} /> : index + 1}
              </div>
              <div className="flex-1">
                <div className={`text-sm ${step.status === 'active' ? 'font-medium text-gray-900 dark:text-gray-100' : 'text-gray-600 dark:text-gray-400'}`}>{step.label}</div>
                {step.detail && <div className="text-xs text-gray-400 dark:text-gray-500">{step.detail}</div>}
              </div>
              {step.status === 'active' && isLive && isProcessing && <Loader2 size={14} className="animate-spin text-blue-500" />}
            </div>
          ))}
        </div>

        {tables.length > 0 && (
          <div className="mt-4 pt-4 border-t border-gray-100 dark:border-gray-800">
            <div className="text-xs font-medium text-gray-500 dark:text-gray-400 mb-2">Discovered Tables</div>
            <div className="flex flex-wrap gap-1.5">
              {tables.map(table => (
                <span key={table} className="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-blue-50 dark:bg-blue-900/20 text-blue-700 dark:text-blue-400 text-xs font-medium">
                  <Table size={12} />{table}
                </span>
              ))}
            </div>
          </div>
        )}

        {sql && (
          <div className="mt-4 pt-4 border-t border-gray-100 dark:border-gray-800">
            <div className="text-xs font-medium text-gray-500 dark:text-gray-400 mb-2">Generated SQL</div>
            <div className="bg-gray-900 dark:bg-gray-950 rounded-lg p-3 overflow-x-auto border border-gray-800">
              <pre className="text-xs font-mono text-green-400">{sql}</pre>
            </div>
          </div>
        )}

        {error && (
          <div className="mt-4 p-3 bg-red-50 dark:bg-red-900/20 rounded-lg border border-red-100 dark:border-red-900/30">
            <div className="flex items-center gap-2 text-red-700 dark:text-red-400 text-sm"><AlertCircle size={16} /><span>{error}</span></div>
          </div>
        )}
      </div>
    </div>
  )

  const updatePipelineStage = (stage: string, detail: string, isError = false) => {
    setPipelineSteps(prev => {
      const steps = [...prev]
      const stageMap: Record<string, string> = {
        'input': '1', 'discovery': '2', 'tables': '2', 'generation': '3',
        'sql': '3', 'audit': '4', 'execution': '5', 'result': '5', 'error': '6', 'complete': '6'
      }
      const stepId = stageMap[stage] || stage
      const stepIndex = steps.findIndex(s => s.id === stepId)
      if (stepIndex >= 0) {
        steps[stepIndex] = { ...steps[stepIndex], status: isError ? 'error' : 'completed', detail }
      }
      const currentStageNum = parseInt(stepId)
      steps.forEach((step, idx) => {
        if (parseInt(step.id) > currentStageNum && step.status === 'pending') {
          steps[idx] = { ...step, status: 'active' }
        }
      })
      pipelineStepsRef.current = steps
      return steps
    })
  }

  // Handle connection switch: create session if none exists, else switch to most recent
  const handleCopyMessage = async (messageId: string, content: string) => {
    try {
      await navigator.clipboard.writeText(content)
      setCopiedId(messageId)
      setTimeout(() => setCopiedId(null), 2000)
    } catch (err) {
      console.error('Failed to copy message:', err)
    }
  }

  const handleConnectionChange = useCallback(async (newConnectionId: string) => {
    setConnectionId(newConnectionId)

    if (!newConnectionId) {
      resetSessionUIState()
      setActiveSession(null)
      setMessages([])
      setActiveMessages([])
      return
    }

    // Refresh sessions from backend to avoid stale data, then check for existing session
    const freshGroups = await loadSessions()
    const existingSession = findMostRecentSession(newConnectionId, freshGroups)

    if (existingSession) {
      // Switch to the most recent session
      await handleSelectSession(existingSession.id)
    } else {
      // No session exists for this connection - create one
      try {
        resetSessionUIState()
        // @ts-ignore
        const session = await App.CreateSession(newConnectionId, 'New Session')
        const sessionId = session.id || session.ID || ''
        pendingSessionRef.current = sessionId
        if (pendingSessionRef.current !== sessionId) return
        setActiveSession(session)
        setMessages([])
        setActiveMessages([])
        await loadSessions()
        activeSessionRef.current = sessionId
      } catch (err: any) {
        console.error('Failed to create session for connection:', err)
      }
    }
  }, [setActiveSession, setMessages, setActiveMessages, loadSessions, handleSelectSession])

  const handleSubmit = useCallback(async (e: React.FormEvent) => {
    e.preventDefault()
    if (!input.trim() || !connectionId || isProcessing) return

    // Create or get session for the current connection
    let sessionId = activeSession?.id

    // If no active session or active session belongs to a different connection,
    // check for an existing session first before creating a new one
    if (!sessionId || (activeSession?.connectionId !== connectionId && (activeSession as any)?.ConnectionID !== connectionId)) {
      const freshGroups = await loadSessions()
      const existing = findMostRecentSession(connectionId, freshGroups)
      if (existing) {
        sessionId = existing.id
        setActiveSession(existing)
      } else {
        try {
          // @ts-ignore
          const session = await App.CreateSession(connectionId, input.trim())
          sessionId = session.id || session.ID
          setActiveSession(session)
          await loadSessions()
        } catch (err: any) {
          console.error('Failed to create session:', err)
        }
      }
    }

    if (!sessionId) {
      console.error('No session available for submission')
      return
    }
    activeSessionRef.current = sessionId

    // Save message to database
    try {
      await App.SendMessage(sessionId, 'user', input.trim(), '', '')
    } catch (err: any) {
      console.error('Failed to save message:', err)
    }

    // Clear draft
    await clearDraft(sessionId)

    if (pollIntervalRef.current) clearInterval(pollIntervalRef.current)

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
      startPolling(sessionId)
    } catch (err: any) {
      setIsProcessing(false)
      const isAuthError = err.code >= 4601 && err.code <= 4604
      if (isAuthError && err.detail) {
        console.error('[Auth Error Detail]', err.detail)
      }
      const errorMessage = isAuthError ? err.message : err.message
      setCurrentError(errorMessage)
      setMessages(prev => [
        ...prev,
        { id: crypto.randomUUID(), role: 'system', content: `Error: ${errorMessage}`, createdAt: Date.now() }
      ])
    }
  }, [input, connectionId, isProcessing, activeSession])

  // Start auto-save when session changes
  useEffect(() => {
    if (activeSession?.id) {
      const cleanup = startAutoSave(activeSession.id, () => input)
      return cleanup
    }
  }, [activeSession?.id, input])

  if (isInitializing) {
    return (
      <div className="flex h-full items-center justify-center bg-gray-50 dark:bg-gray-950">
        <div className="flex flex-col items-center gap-4">
          <Loader2 size={32} className="animate-spin text-blue-500" />
          <p className="text-sm text-gray-500 dark:text-gray-400">Loading chat...</p>
        </div>
      </div>
    )
  }

  return (
    <div className="flex h-full bg-gray-50 dark:bg-gray-950">
      {/* Session Sidebar */}
      {showSidebar && (
        <SessionSidebar 
          onSelectSession={handleSelectSession}
          onCreateSession={handleCreateSession}
          onRenameSession={handleRenameSession}
          onDeleteSession={handleDeleteSession}
        />
      )}
      
      <div className="flex-1 flex flex-col">
        {/* Top Bar */}
        <div className="sticky top-0 z-10 flex items-center gap-3 border-b border-gray-200 dark:border-gray-800 bg-white dark:bg-gray-900 px-6 py-3 shadow-sm">
          <button
            onClick={() => setShowSidebar(!showSidebar)}
            className="p-1 hover:bg-gray-100 dark:hover:bg-gray-800 rounded"
          >
            <MessageSquare size={18} className="text-gray-500" />
          </button>
          <Database size={18} className="text-blue-500" />
          <select
            value={connectionId}
            onChange={e => handleConnectionChange(e.target.value)}
            className="min-w-[180px] appearance-none border-none bg-transparent text-sm font-medium text-gray-700 dark:text-gray-300 focus:outline-none cursor-pointer"
          >
            <option value="">Select database...</option>
            {connections.map(conn => (
              <option key={conn.id} value={conn.id}>{conn.name}</option>
            ))}
          </select>
          <div className="h-6 w-px bg-gray-200 dark:bg-gray-700 mx-2" />
          <div className="flex-1" />
          {isProcessing && (
            <div className="flex items-center gap-2 text-sm text-blue-600 dark:text-blue-400 bg-blue-50 dark:bg-blue-900/20 px-3 py-1.5 rounded-full">
              <Loader2 size={14} className="animate-spin" />
              <span>Processing...</span>
            </div>
          )}
        </div>

        {/* Messages Area */}
        <div className="flex-1 overflow-y-auto px-6 py-6">
          {connections.length === 0 ? (
            <div className="flex h-full flex-col items-center justify-center text-gray-400 dark:text-gray-600">
              <div className="mb-6 flex h-16 w-16 items-center justify-center rounded-2xl bg-yellow-50 dark:bg-yellow-900/20">
                <Database size={28} className="text-yellow-500 dark:text-yellow-600" />
              </div>
              <h2 className="mb-2 text-xl font-semibold text-gray-700 dark:text-gray-300">No Database Connections</h2>
              <p className="mb-6 max-w-sm text-center text-sm text-gray-400 dark:text-gray-500">
                You need to create or select a database connection before starting a chat session.
              </p>
              <button
                onClick={() => setShowModelConfig(true)}
                className="flex items-center gap-2 px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition"
              >
                <Plus size={18} />
                Add Connection
              </button>
            </div>
          ) : messages.length === 0 ? (
            <div className="flex h-full flex-col items-center justify-center text-gray-400 dark:text-gray-600">
              <div className="mb-6 flex h-16 w-16 items-center justify-center rounded-2xl bg-blue-50 dark:bg-blue-900/20">
                <MessageSquare size={28} className="text-blue-300 dark:text-blue-700" />
              </div>
              <h2 className="mb-2 text-xl font-semibold text-gray-700 dark:text-gray-300">Ask your database a question</h2>
              <p className="mb-8 max-w-sm text-center text-sm text-gray-400 dark:text-gray-500">
                Select a database and ask questions in natural language.<br/>
                <span className="text-xs">Example: "How many users registered last month?"</span>
              </p>
            </div>
          ) : (
          <div className="mx-auto max-w-3xl space-y-6">
            {messages.map((message) => (
              <div key={message.id} className="animate-in fade-in slide-in-from-bottom-2 duration-300">
                <div className={`flex gap-3 ${message.role === 'user' ? 'flex-row-reverse' : 'flex-row'}`}>
                    <div className={`flex h-9 w-9 shrink-0 items-center justify-center rounded-xl ${
                      message.role === 'user' ? 'bg-blue-600 shadow-sm' :
                      message.role === 'system' ? 'bg-red-100 dark:bg-red-900/30' : 'bg-gray-100 dark:bg-gray-800'
                    }`}>
                      {message.role === 'user' ? (
                        <span className="text-white text-xs font-bold">You</span>
                      ) : message.role === 'system' ? (
                        <AlertCircle size={16} className="text-red-500 dark:text-red-400" />
                      ) : (
                        <Sparkles size={16} className="text-blue-500 dark:text-blue-400" />
                      )}
                    </div>
                    <div className="flex max-w-[80%] flex-col gap-1">
                      <div className={`rounded-2xl px-5 py-3.5 ${
                        message.role === 'user' ? 'bg-blue-600 text-white shadow-sm' :
                        message.role === 'system' ? 'bg-red-50 dark:bg-red-900/20 text-red-800 dark:text-red-300 shadow-sm border border-red-100 dark:border-red-900/30' :
                        'bg-white dark:bg-gray-900 text-gray-800 dark:text-gray-200 shadow-sm border border-gray-100 dark:border-gray-800'
                      }`}>
                        <p className="text-[15px] leading-relaxed">{message.content}</p>
                      </div>
                      <div className={`flex items-center gap-2 ${message.role === 'user' ? 'justify-end' : ''}`}>
                        <span className="px-1 text-[11px] text-gray-400 dark:text-gray-500">
                          {message.role === 'user' ? 'You' : message.role === 'system' ? 'Error' : 'Assistant'} · {new Date(message.createdAt).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}
                        </span>
                        <button
                          onClick={() => handleCopyMessage(message.id, message.content)}
                          className="p-1 text-gray-400 hover:text-blue-600 hover:bg-blue-50 dark:hover:bg-blue-900/20 rounded transition"
                          title="Copy message"
                        >
                          {copiedId === message.id ? <Check size={12} /> : <Copy size={12} />}
                        </button>
                      </div>
                    </div>
                </div>
                
                {message.sql && (
                  <div className="ml-12 mt-3">
                    <div className="bg-gray-900 dark:bg-gray-950 rounded-xl overflow-hidden shadow-sm border border-gray-800">
                      <div className="flex items-center justify-between px-4 py-2 bg-gray-800 dark:bg-gray-900 border-b border-gray-700 dark:border-gray-800">
                        <div className="flex items-center gap-2">
                          <Code size={14} className="text-gray-400" />
                          <span className="text-xs font-medium text-gray-400">Generated SQL</span>
                        </div>
                        <div className="flex items-center gap-2">
                          <PinButton
                            messageId={message.id}
                            sqlQuery={message.sql}
                            connectionId={connectionId}
                          />
                            <button
                            onClick={() => handleCopyMessage(message.id, message.sql || '')}
                            className="flex items-center gap-1 px-2 py-1 text-xs text-gray-500 hover:text-blue-600 hover:bg-blue-50 dark:hover:bg-blue-900/20 rounded transition"
                          >
                            {copiedId === message.id ? <Check size={12} /> : <Copy size={12} />}
                            {copiedId === message.id ? 'Copied' : 'Copy'}
                          </button>
                        </div>
                      </div>
                      <div className="p-4 overflow-x-auto">
                        <pre className="text-sm font-mono text-green-400">{message.sql}</pre>
                      </div>
                    </div>
                  </div>
                )}
                
                {(message.pipelineSteps || message.generatedSQL || message.discoveredTables) && renderProcessPanel(
                  message.pipelineSteps || [],
                  message.discoveredTables || [],
                  message.generatedSQL,
                  message.currentError,
                  false
                )}

                {message.result && (
                  <div className="ml-12 mt-3">
                    <div className="bg-white dark:bg-gray-900 rounded-xl border border-gray-200 dark:border-gray-800 shadow-sm overflow-hidden">
                      <div className="flex items-center gap-2 px-4 py-2 bg-gray-50 dark:bg-gray-800/50 border-b border-gray-200 dark:border-gray-800">
                        <Table size={14} className="text-gray-500 dark:text-gray-400" />
                        <span className="text-xs font-medium text-gray-600 dark:text-gray-400">Results ({message.result.rows?.length || 0} rows)</span>
                        {message.result.execution_time_ms > 0 && (
                          <span className="text-xs text-gray-400 dark:text-gray-500 ml-auto">{message.result.execution_time_ms}ms</span>
                        )}
                      </div>
                      <div className="overflow-x-auto max-h-96 overflow-y-auto">
                        <table className="w-full text-sm">
                          <thead className="bg-gray-50 dark:bg-gray-800/50 sticky top-0">
                            <tr>
                              {message.result.headers?.map((h: any) => (
                                <th key={h.key} className="px-4 py-2.5 text-left text-xs font-semibold text-gray-600 dark:text-gray-400 uppercase tracking-wider border-b border-gray-200 dark:border-gray-800">
                                  {h.display_name || h.key}
                                </th>
                              ))}
                            </tr>
                          </thead>
                          <tbody className="divide-y divide-gray-100 dark:divide-gray-800">
                            {message.result.rows?.map((row: any, i: number) => (
                              <tr key={i} className="hover:bg-gray-50 dark:hover:bg-gray-800/50 transition-colors">
                                {message.result.headers?.map((h: any) => (
                                  <td key={h.key} className="px-4 py-2.5 text-gray-700 dark:text-gray-300 whitespace-nowrap">
                                    {row[h.key] !== null && row[h.key] !== undefined ? String(row[h.key]) : <span className="text-gray-300 dark:text-gray-600 italic">NULL</span>}
                                  </td>
                                ))}
                              </tr>
                            ))}
                          </tbody>
                        </table>
                      </div>
                      {message.result.has_more && (
                        <div className="px-4 py-2 text-xs text-gray-400 dark:text-gray-500 bg-gray-50 dark:bg-gray-800/50 border-t text-center">More results available</div>
                      )}
                    </div>
                  </div>
                )}
              </div>
            ))}

            {/* Live Pipeline Progress */}
            {pipelineSteps.length > 0 && renderProcessPanel(pipelineSteps, discoveredTables, generatedSQL, currentError, true)}
            
            <div ref={messagesEndRef} />
          </div>
          )}
        </div>

        {/* Input Area */}
        <div className="border-t border-gray-200 dark:border-gray-800 bg-white dark:bg-gray-900 px-6 py-4">
          <form onSubmit={handleSubmit} className="mx-auto flex max-w-3xl gap-3">
            <div className="relative flex-1">
              <input
                value={input}
                onChange={e => setInput(e.target.value)}
                placeholder={!connectionId ? 'Select a database connection first...' : 'Ask a question about your data...'}
                disabled={!connectionId || isProcessing}
                className="h-12 w-full rounded-xl border border-gray-200 dark:border-gray-700 bg-gray-50 dark:bg-gray-800 pl-5 pr-4 text-sm text-gray-800 dark:text-gray-200 placeholder:text-gray-400 dark:placeholder:text-gray-500 transition-all focus:border-blue-400 focus:bg-white dark:focus:bg-gray-800 focus:shadow-sm focus:outline-none focus:ring-2 focus:ring-blue-100 dark:focus:ring-blue-900/50 disabled:opacity-50"
              />
            </div>
            <button
              type="submit"
              disabled={!input.trim() || !connectionId || isProcessing}
              className="flex h-12 w-12 items-center justify-center rounded-xl bg-blue-600 text-white shadow-sm transition-all hover:bg-blue-700 active:scale-95 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {isProcessing ? <Loader2 size={18} className="animate-spin" /> : <Send size={18} />}
            </button>
          </form>
          <p className="mt-2 text-center text-[11px] text-gray-400 dark:text-gray-500">
            {connectionId ? 'Press Enter to send · Queries are audited for safety' : 'Select a database connection to start querying'}
          </p>
        </div>
        
          <ModelConfigModal 
            isOpen={showModelConfig} 
            onClose={() => setShowModelConfig(false)} 
          />
        </div>
    </div>
  )
}

export default ChatPage