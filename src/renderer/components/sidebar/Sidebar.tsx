import React, { useState } from 'react'
import { MessageSquare, LayoutDashboard, Settings, Server, ChevronLeft, ChevronRight, Trash2, Clock, Edit2, Check, X } from 'lucide-react'
import { useAppStore } from '../../stores/appStore'
import { useChatStore } from '../../stores/chatStore'
import { ChatSession } from '@shared/types'

const navItems = [
  { id: 'chat' as const, label: 'Chat', icon: MessageSquare },
  { id: 'dashboard' as const, label: 'Dashboards', icon: LayoutDashboard },
  { id: 'settings' as const, label: 'Settings', icon: Settings },
  { id: 'mcp' as const, label: 'MCP', icon: Server }
]

function formatTime(ts: number): string {
  const d = new Date(ts)
  const now = new Date()
  const isToday = d.toDateString() === now.toDateString()
  if (isToday) return d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
  return d.toLocaleDateString([], { month: 'short', day: 'numeric' })
}

export const Sidebar: React.FC = () => {
  const { activeWorkspace, sidebarCollapsed, setActiveWorkspace, toggleSidebar } = useAppStore()
  const { sessions, activeSessionId, setActiveSession, setMessages, setSessions, setSqlCard, setQueryResult } = useChatStore()

  const handleSelectSession = async (session: ChatSession) => {
    try {
      const fullSession = await window.electron.chat.getSession(session.id)
      if (fullSession) {
        setActiveSession(session.id)
        setMessages(fullSession.messages)
        setSqlCard({} as any)
        setQueryResult('', {} as any)
      }
    } catch (err) {
      console.error('Failed to load session:', err)
    }
  }

  const [editingId, setEditingId] = useState<string | null>(null)
  const [editTitle, setEditTitle] = useState('')

  const startRename = (e: React.MouseEvent, session: ChatSession) => {
    e.stopPropagation()
    setEditingId(session.id)
    setEditTitle(session.title)
  }

  const confirmRename = async (sessionId: string) => {
    if (!editTitle.trim()) return
    try {
      await window.electron.chat.renameSession(sessionId, editTitle.trim())
      const updated = sessions.map(s =>
        s.id === sessionId ? { ...s, title: editTitle.trim() } : s
      )
      setSessions(updated)
    } catch (err) {
      console.error('Failed to rename session:', err)
    } finally {
      setEditingId(null)
      setEditTitle('')
    }
  }

  const cancelRename = () => {
    setEditingId(null)
    setEditTitle('')
  }

  const handleDeleteSession = async (e: React.MouseEvent, sessionId: string) => {
    e.stopPropagation()
    try {
      await window.electron.chat.deleteSession(sessionId)
      const updated = sessions.filter(s => s.id !== sessionId)
      setSessions(updated)
      if (activeSessionId === sessionId) {
        setActiveSession(null)
        setMessages([])
      }
    } catch (err) {
      console.error('Failed to delete session:', err)
    }
  }

  return (
    <aside
      className={`flex shrink-0 flex-col border-r border-slate-100 bg-white transition-all duration-200 ease-smooth ${
        sidebarCollapsed ? 'w-16' : 'w-60'
      }`}
      aria-label="Main navigation"
    >
      {/* Logo Area */}
      <div className="flex h-14 items-center justify-between border-b border-slate-50 px-4">
        {!sidebarCollapsed && (
          <div className="flex items-center gap-2.5">
            <div className="flex h-8 w-8 items-center justify-center rounded-xl bg-gradient-to-br from-primary-500 to-primary-700 shadow-soft">
              <span className="text-xs font-bold text-white">T2</span>
            </div>
            <span className="text-sm font-bold tracking-tight text-slate-800">Text2SQL</span>
          </div>
        )}
        {sidebarCollapsed && (
          <div className="mx-auto flex h-8 w-8 items-center justify-center rounded-xl bg-gradient-to-br from-primary-500 to-primary-700 shadow-soft">
            <span className="text-xs font-bold text-white">T2</span>
          </div>
        )}
        {!sidebarCollapsed && (
          <button
            onClick={toggleSidebar}
            className="flex h-7 w-7 items-center justify-center rounded-lg text-slate-400 transition-colors hover:bg-slate-100 hover:text-slate-600"
            aria-label="Collapse sidebar"
          >
            <ChevronLeft size={16} />
          </button>
        )}
      </div>

      {/* Navigation */}
      <nav className="flex-1 space-y-1 p-3" role="navigation">
        {navItems.map((item) => {
          const Icon = item.icon
          const isActive = activeWorkspace === item.id
          return (
            <button
              key={item.id}
              onClick={() => setActiveWorkspace(item.id)}
              className={`nav-pill w-full ${
                isActive ? 'nav-pill-active' : 'nav-pill-inactive'
              } ${sidebarCollapsed ? 'justify-center px-2' : ''}`}
              aria-current={isActive ? 'page' : undefined}
              aria-label={item.label}
              title={sidebarCollapsed ? item.label : undefined}
            >
              <Icon size={20} className={isActive ? 'text-primary-600' : 'text-slate-400'} />
              {!sidebarCollapsed && <span>{item.label}</span>}
              {isActive && !sidebarCollapsed && (
                <span className="ml-auto h-1.5 w-1.5 rounded-full bg-primary-500" />
              )}
            </button>
          )
        })}
      </nav>

      {/* Collapse toggle (when collapsed) */}
      {sidebarCollapsed && (
        <div className="border-t border-slate-50 p-3">
          <button
            onClick={toggleSidebar}
            className="nav-pill nav-pill-inactive w-full justify-center"
            aria-label="Expand sidebar"
          >
            <ChevronRight size={18} />
          </button>
        </div>
      )}

      {/* Recent Chats */}
      {activeWorkspace === 'chat' && !sidebarCollapsed && (
        <div className="flex-1 overflow-y-auto border-t border-slate-50 px-3 py-3">
          <div className="mb-2 flex items-center gap-2 px-1">
            <Clock size={13} className="text-slate-400" />
            <span className="text-[11px] font-semibold uppercase tracking-wider text-slate-400">Recent Chats</span>
          </div>
          {sessions.length === 0 ? (
            <p className="px-1 text-xs text-slate-300">No chats yet</p>
          ) : (
            <div className="space-y-0.5">
              {sessions.map((session) => (
                <div
                  key={session.id}
                  onClick={() => editingId !== session.id && handleSelectSession(session)}
                  className={`group flex w-full items-center gap-2 rounded-lg px-2 py-1.5 text-left transition-colors ${
                    activeSessionId === session.id
                      ? 'bg-primary-50 text-primary-700'
                      : 'text-slate-600 hover:bg-slate-50'
                  } ${editingId === session.id ? 'cursor-default' : 'cursor-pointer'}`}
                  title={session.title}
                >
                  <MessageSquare size={14} className={activeSessionId === session.id ? 'text-primary-500' : 'text-slate-400'} />
                  {editingId === session.id ? (
                    <>
                      <input
                        autoFocus
                        value={editTitle}
                        onChange={e => setEditTitle(e.target.value)}
                        onKeyDown={e => {
                          if (e.key === 'Enter') confirmRename(session.id)
                          if (e.key === 'Escape') cancelRename()
                        }}
                        onClick={e => e.stopPropagation()}
                        className="flex-1 rounded border border-primary-300 bg-white px-1.5 py-0.5 text-xs text-slate-800 outline-none focus:ring-1 focus:ring-primary-300"
                      />
                      <button onClick={(e) => { e.stopPropagation(); confirmRename(session.id) }} className="rounded p-0.5 text-green-500 hover:bg-green-50">
                        <Check size={12} />
                      </button>
                      <button onClick={(e) => { e.stopPropagation(); cancelRename() }} className="rounded p-0.5 text-slate-400 hover:bg-slate-100">
                        <X size={12} />
                      </button>
                    </>
                  ) : (
                    <>
                      <span className="flex-1 truncate text-xs font-medium">{session.title}</span>
                      <span className="text-[10px] text-slate-300">{formatTime(session.updatedAt)}</span>
                      <button
                        onClick={(e) => startRename(e, session)}
                        className="rounded p-0.5 text-slate-300 opacity-0 transition-opacity hover:bg-slate-100 hover:text-slate-500 group-hover:opacity-100"
                        title="Rename chat"
                      >
                        <Edit2 size={12} />
                      </button>
                      <button
                        onClick={(e) => handleDeleteSession(e, session.id)}
                        className="rounded p-0.5 text-slate-300 opacity-0 transition-opacity hover:bg-red-50 hover:text-red-500 group-hover:opacity-100"
                        title="Delete chat"
                      >
                        <Trash2 size={12} />
                      </button>
                    </>
                  )}
                </div>
              ))}
            </div>
          )}
        </div>
      )}

      {/* Footer */}
      {!sidebarCollapsed && (
        <div className="border-t border-slate-50 p-4">
          <div className="rounded-xl bg-slate-50 p-3">
            <p className="text-xs font-medium text-slate-600">v2.0.0</p>
            <p className="mt-0.5 text-xs text-slate-400">Natural Language to SQL</p>
          </div>
        </div>
      )}
    </aside>
  )
}
