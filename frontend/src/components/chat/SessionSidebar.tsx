import React, { useState } from 'react'
import { useSessionStore } from '../../stores/sessionStore'
import { Pencil, Trash2, Check, X } from 'lucide-react'

interface SessionSidebarProps {
  onSelectSession: (sessionId: string) => void
  onCreateSession: () => void
  onRenameSession: (sessionId: string, name: string) => void
  onDeleteSession: (sessionId: string) => void
}

export const SessionSidebar: React.FC<SessionSidebarProps> = ({
  onSelectSession,
  onCreateSession,
  onRenameSession,
  onDeleteSession,
}) => {
  const { groups, searchQuery, setSearchQuery, activeSession, removeSession, updateSession } = useSessionStore()
  const [expandedGroups, setExpandedGroups] = useState<Set<string>>(new Set())
  const [editingId, setEditingId] = useState<string | null>(null)
  const [editingName, setEditingName] = useState('')
  const [confirmDeleteId, setConfirmDeleteId] = useState<string | null>(null)

  const toggleGroup = (connectionId: string) => {
    setExpandedGroups((prev) => {
      const next = new Set(prev)
      if (next.has(connectionId)) {
        next.delete(connectionId)
      } else {
        next.add(connectionId)
      }
      return next
    })
  }

  const filteredGroups = groups.map((group) => ({
    ...group,
    sessions: group.sessions.filter((s) =>
      s.name.toLowerCase().includes(searchQuery.toLowerCase())
    ),
  })).filter((g) => g.sessions.length > 0)

  const handleStartRename = (session: { id: string; name: string }) => {
    setEditingId(session.id)
    setEditingName(session.name)
  }

  const handleConfirmRename = (sessionId: string) => {
    if (editingName.trim()) {
      onRenameSession(sessionId, editingName.trim())
      updateSession({ ...groups.flatMap(g => g.sessions).find(s => s.id === sessionId)!, name: editingName.trim() })
    }
    setEditingId(null)
    setEditingName('')
  }

  const handleCancelRename = () => {
    setEditingId(null)
    setEditingName('')
  }

  const handleConfirmDelete = (sessionId: string) => {
    onDeleteSession(sessionId)
    removeSession(sessionId)
    setConfirmDeleteId(null)
  }

  return (
    <div className="w-64 h-full bg-gray-50 border-r border-gray-200 flex flex-col">
      <div className="p-4 border-b border-gray-200">
        <div className="flex items-center justify-between mb-3">
          <h2 className="text-lg font-semibold text-gray-800">Sessions</h2>
          <button
            onClick={onCreateSession}
            className="px-3 py-1 bg-blue-600 text-white text-sm rounded hover:bg-blue-700 transition"
          >
            + New
          </button>
        </div>
        <input
          type="text"
          placeholder="Search sessions..."
          value={searchQuery}
          onChange={(e) => setSearchQuery(e.target.value)}
          className="w-full px-3 py-2 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
        />
      </div>

      <div className="flex-1 overflow-y-auto">
        {filteredGroups.length === 0 ? (
          <div className="p-4 text-center text-gray-500 text-sm">
            {searchQuery ? 'No sessions match your search' : 'No sessions yet'}
          </div>
        ) : (
          filteredGroups.map((group) => (
            <div key={group.connectionId} className="border-b border-gray-100">
              <button
                onClick={() => toggleGroup(group.connectionId)}
                className="w-full px-4 py-2 flex items-center justify-between hover:bg-gray-100 transition"
              >
                <span className="text-sm font-medium text-gray-700 truncate">
                  {group.connectionName}
                </span>
                <span className="text-xs text-gray-400">
                  {expandedGroups.has(group.connectionId) ? '▼' : '▶'}
                </span>
              </button>

              {expandedGroups.has(group.connectionId) && (
                <div className="bg-white">
                  {group.sessions.map((session) => (
                    <div
                      key={session.id}
                      className={`group relative w-full px-4 py-2 text-left text-sm hover:bg-blue-50 transition ${
                        activeSession?.id === session.id
                          ? 'bg-blue-100 text-blue-800'
                          : 'text-gray-600'
                      }`}
                    >
                      {editingId === session.id ? (
                        <div className="flex items-center gap-1">
                          <input
                            type="text"
                            value={editingName}
                            onChange={(e) => setEditingName(e.target.value)}
                            className="flex-1 px-2 py-1 text-sm border border-blue-300 rounded focus:outline-none focus:ring-1 focus:ring-blue-500"
                            autoFocus
                            onKeyDown={(e) => {
                              if (e.key === 'Enter') handleConfirmRename(session.id)
                              if (e.key === 'Escape') handleCancelRename()
                            }}
                          />
                          <button
                            onClick={() => handleConfirmRename(session.id)}
                            className="p-1 text-green-600 hover:bg-green-50 rounded"
                            title="Confirm rename"
                          >
                            <Check size={14} />
                          </button>
                          <button
                            onClick={handleCancelRename}
                            className="p-1 text-red-600 hover:bg-red-50 rounded"
                            title="Cancel rename"
                          >
                            <X size={14} />
                          </button>
                        </div>
                      ) : (
                        <div className="flex items-center justify-between">
                          <button
                            onClick={() => onSelectSession(session.id)}
                            className="flex-1 text-left"
                          >
                            <div className="truncate">{session.name}</div>
                            <div className="text-xs text-gray-400">
                              {new Date(session.createdAt).toLocaleDateString()}
                            </div>
                          </button>
                          <div className="flex items-center gap-1 opacity-0 group-hover:opacity-100 transition-opacity">
                            <button
                              onClick={(e) => {
                                e.stopPropagation()
                                handleStartRename(session)
                              }}
                              className="p-1 text-gray-400 hover:text-blue-600 hover:bg-blue-50 rounded"
                              title="Rename session"
                            >
                              <Pencil size={14} />
                            </button>
                            <button
                              onClick={(e) => {
                                e.stopPropagation()
                                setConfirmDeleteId(session.id)
                              }}
                              className="p-1 text-gray-400 hover:text-red-600 hover:bg-red-50 rounded"
                              title="Delete session"
                            >
                              <Trash2 size={14} />
                            </button>
                          </div>
                        </div>
                      )}
                      {confirmDeleteId === session.id && (
                        <div className="mt-2 p-2 bg-red-50 rounded border border-red-200">
                          <p className="text-xs text-red-700 mb-2">Are you sure? This session will be permanently removed.</p>
                          <div className="flex gap-2">
                            <button
                              onClick={() => handleConfirmDelete(session.id)}
                              className="px-2 py-1 text-xs bg-red-600 text-white rounded hover:bg-red-700"
                            >
                              Delete
                            </button>
                            <button
                              onClick={() => setConfirmDeleteId(null)}
                              className="px-2 py-1 text-xs bg-gray-200 text-gray-700 rounded hover:bg-gray-300"
                            >
                              Cancel
                            </button>
                          </div>
                        </div>
                      )}
                    </div>
                  ))}
                </div>
              )}
            </div>
          ))
        )}
      </div>
    </div>
  )
}
