import React, { useEffect, useRef, useState } from 'react'
import { Send, Loader2, Plus, Database, Sparkles, ChevronDown, MessageSquare } from 'lucide-react'
import { Button } from '../components/ui/Button'
import { Input } from '../components/ui/Input'
import { ChatBubble } from '../components/chat/ChatBubble'
import { SqlCard } from '../components/chat/SqlCard'
import { useChatStore } from '../stores/chatStore'
import { ChatMessageType, SqlCard as SqlCardType, DbConnection, LlmProviderConfig } from '@shared/types'

export const ChatPage: React.FC = () => {
  const [input, setInput] = useState('')
  const [connections, setConnections] = useState<DbConnection[]>([])
  const [providers, setProviders] = useState<LlmProviderConfig[]>([])
  const [selectedConnection, setSelectedConnection] = useState('')
  const [selectedProvider, setSelectedProvider] = useState('')
  const [isLoading, setIsLoading] = useState(true)
  const messagesEndRef = useRef<HTMLDivElement>(null)

  const {
    messages,
    sqlCards,
    queryResults,
    isStreaming,
    error,
    activeSessionId,
    sessions,
    setActiveSession,
    setMessages,
    setSessions,
    addMessage,
    setSqlCard,
    setQueryResult,
    setIsStreaming,
    setError
  } = useChatStore()

  useEffect(() => {
    loadData()
  }, [])

  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' })
  }, [messages])

  useEffect(() => {
    const unsubscribeMessage = window.electron.chat.onMessage((message: ChatMessageType) => {
      addMessage(message)
    })
    const unsubscribeSqlCard = window.electron.chat.onSqlCard((sqlCard: SqlCardType) => {
      setSqlCard(sqlCard)
    })
    return () => {
      unsubscribeMessage()
      unsubscribeSqlCard()
    }
  }, [addMessage, setSqlCard])

  const loadData = async () => {
    try {
      const [connList, provList, sessList] = await Promise.all([
        window.electron.db.listConnections(),
        window.electron.llm.listProviders(),
        window.electron.chat.listSessions(20)
      ])
      setConnections(connList)
      setProviders(provList)
      setSessions(sessList)
      if (connList.length > 0 && !selectedConnection) setSelectedConnection(connList[0].id)
      if (provList.length > 0 && !selectedProvider) setSelectedProvider(provList[0].id)
    } catch (err) {
      console.error('Failed to load chat data:', err)
    } finally {
      setIsLoading(false)
    }
  }

  const createSession = async () => {
    if (!selectedConnection || !selectedProvider) return
    try {
      const session = await window.electron.chat.createSession(selectedConnection, selectedProvider)
      setActiveSession(session.id)
      setMessages([])
      setSqlCard({} as any)
      setQueryResult('', {} as any)
      // Refresh sessions list
      const sessList = await window.electron.chat.listSessions(20)
      setSessions(sessList)
      return session.id
    } catch (err) {
      setError('Failed to create session: ' + String(err))
      return null
    }
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!input.trim() || isStreaming) return
    let sessionId = activeSessionId
    if (!sessionId) {
      sessionId = await createSession()
      if (!sessionId) return
    }
    setIsStreaming(true)
    setError(null)
    try {
      await window.electron.chat.sendMessage({
        sessionId,
        connectionId: selectedConnection,
        providerId: selectedProvider,
        naturalLanguage: input.trim()
      })
      addMessage({
        id: crypto.randomUUID(),
        role: 'user',
        content: input.trim(),
        createdAt: Date.now()
      })
      setInput('')
    } catch (err) {
      setError(String(err))
    } finally {
      setIsStreaming(false)
    }
  }

  const handleExecute = async (sqlCardId: string) => {
    try {
      const result = await window.electron.chat.executeSql(sqlCardId)
      setQueryResult(sqlCardId, result)
    } catch (err) {
      setError(String(err))
    }
  }

  const handleEdit = async (sqlCardId: string, newSql: string) => {
    try {
      await window.electron.chat.editSql(sqlCardId, newSql)
    } catch (err) {
      setError(String(err))
    }
  }

  const handlePin = async (sqlCardId: string) => {
    try {
      await window.electron.chat.pinToDashboard(sqlCardId)
    } catch (err) {
      setError(String(err))
    }
  }

  const renderMessageContent = (message: ChatMessageType) => {
    const associatedSqlCard = Object.values(sqlCards).find(sc => message.sqlCardId === sc.id)
    return (
      <div className="space-y-5">
        <ChatBubble message={message} />
        {associatedSqlCard && (
          <div className="ml-12">
            <SqlCard
              sqlCard={associatedSqlCard}
              queryResult={queryResults[associatedSqlCard.id]}
              onExecute={handleExecute}
              onEdit={handleEdit}
              onPin={handlePin}
            />
          </div>
        )}
      </div>
    )
  }

  const selectedConnName = connections.find(c => c.id === selectedConnection)?.name
  const selectedProvName = providers.find(p => p.id === selectedProvider)?.name

  if (isLoading) {
    return (
      <div className="flex h-full items-center justify-center">
        <Loader2 size={24} className="animate-spin text-slate-300" />
      </div>
    )
  }

  return (
    <div className="flex h-full flex-col">
      {/* Top Bar */}
      <div className="flex items-center gap-3 border-b border-slate-100 bg-white px-6 py-3">
        {/* Database Selector */}
        <div className="relative">
          <div className="flex items-center gap-2 rounded-xl border border-slate-200 bg-white px-3 py-2 shadow-soft transition-colors hover:border-slate-300">
            <Database size={15} className="text-slate-400" />
            <select
              value={selectedConnection}
              onChange={e => setSelectedConnection(e.target.value)}
              className="min-w-[140px] appearance-none border-none bg-transparent py-0 pr-6 text-sm font-medium text-slate-700 focus:outline-none focus:ring-0"
            >
              <option value="">Select database...</option>
              {connections.map(conn => (
                <option key={conn.id} value={conn.id}>{conn.name}</option>
              ))}
            </select>
            <ChevronDown size={14} className="pointer-events-none absolute right-3 text-slate-400" />
          </div>
        </div>

        {/* Provider Selector */}
        <div className="relative">
          <div className="flex items-center gap-2 rounded-xl border border-slate-200 bg-white px-3 py-2 shadow-soft transition-colors hover:border-slate-300">
            <Sparkles size={15} className="text-slate-400" />
            <select
              value={selectedProvider}
              onChange={e => setSelectedProvider(e.target.value)}
              className="min-w-[140px] appearance-none border-none bg-transparent py-0 pr-6 text-sm font-medium text-slate-700 focus:outline-none focus:ring-0"
            >
              <option value="">Select LLM...</option>
              {providers.map(prov => (
                <option key={prov.id} value={prov.id}>{prov.name}</option>
              ))}
            </select>
            <ChevronDown size={14} className="pointer-events-none absolute right-3 text-slate-400" />
          </div>
        </div>

        <div className="flex-1" />

        <Button
          size="sm"
          variant="secondary"
          onClick={async () => {
            const id = await createSession()
            if (id) {
              addMessage({
                id: crypto.randomUUID(),
                role: 'system',
                content: 'New chat session started. Ask me anything about your data!',
                createdAt: Date.now()
              })
            }
          }}
          disabled={!selectedConnection || !selectedProvider}
        >
          <Plus size={14} className="mr-1.5" />
          New Chat
        </Button>
      </div>

      {/* Messages Area */}
      <div className="flex-1 overflow-y-auto px-6 py-6">
        {messages.length === 0 ? (
          <div className="flex h-full flex-col items-center justify-center text-slate-400">
            <div className="mb-6 flex h-16 w-16 items-center justify-center rounded-3xl bg-slate-50">
              <MessageSquare size={28} className="text-slate-300" />
            </div>
            <h2 className="mb-2 text-xl font-semibold text-slate-700">Start a conversation</h2>
            <p className="mb-8 max-w-sm text-center text-sm text-slate-400">
              Select a database and LLM provider above, then ask a question in natural language
            </p>
            <div className="flex flex-col gap-2">
              {connections.length === 0 && (
                <div className="flex items-center gap-2 rounded-xl bg-amber-50 px-4 py-3 text-xs font-medium text-amber-700">
                  <Database size={14} />
                  No database connections configured. Go to Settings to add one.
                </div>
              )}
              {providers.length === 0 && (
                <div className="flex items-center gap-2 rounded-xl bg-amber-50 px-4 py-3 text-xs font-medium text-amber-700">
                  <Sparkles size={14} />
                  No LLM providers configured. Go to Settings to add one.
                </div>
              )}
            </div>
          </div>
        ) : (
          <div className="mx-auto max-w-3xl space-y-6">
            {messages.map(message => (
              <div key={message.id}>{renderMessageContent(message)}</div>
            ))}
            {isStreaming && (
              <div className="flex items-center gap-3 text-slate-400">
                <div className="flex h-8 w-8 items-center justify-center rounded-2xl bg-slate-100">
                  <Loader2 size={16} className="animate-spin" />
                </div>
                <span className="text-sm font-medium">Thinking...</span>
              </div>
            )}
            {error && (
              <div className="flex items-start gap-3 rounded-2xl border border-red-100 bg-red-50 p-4 text-red-700">
                <div className="mt-0.5 h-2 w-2 shrink-0 rounded-full bg-red-500" />
                <div className="flex-1">
                  <p className="text-sm font-medium">{error}</p>
                </div>
                <button
                  onClick={() => setError(null)}
                  className="rounded-lg p-1 text-red-400 hover:bg-red-100 hover:text-red-600"
                >
                  <X size={16} />
                </button>
              </div>
            )}
            <div ref={messagesEndRef} />
          </div>
        )}
      </div>

      {/* Input Area */}
      <div className="border-t border-slate-100 bg-white px-6 py-4">
        <form onSubmit={handleSubmit} className="mx-auto flex max-w-3xl gap-3">
          <div className="relative flex-1">
            <input
              value={input}
              onChange={e => setInput(e.target.value)}
              placeholder={
                !selectedConnection || !selectedProvider
                  ? 'Select database and LLM provider above...'
                  : `Ask about ${selectedConnName} using ${selectedProvName}...`
              }
              disabled={isStreaming || !selectedConnection || !selectedProvider}
              className="h-12 w-full rounded-2xl border border-slate-200 bg-slate-50 pl-5 pr-4 text-sm text-slate-800 placeholder:text-slate-400 transition-all duration-150 focus:border-primary-300 focus:bg-white focus:shadow-input focus:outline-none focus:ring-0 disabled:opacity-50"
            />
          </div>
          <Button
            type="submit"
            size="lg"
            disabled={isStreaming || !input.trim() || !selectedConnection || !selectedProvider}
            className="h-12 w-12 rounded-2xl p-0"
          >
            <Send size={18} />
          </Button>
        </form>
        <p className="mt-2 text-center text-[11px] text-slate-300">
          Press Enter to send · Results are audited for safety
        </p>
      </div>
    </div>
  )
}

export default ChatPage
