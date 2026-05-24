import React, { useState } from 'react'
import { useSessionStore } from '../../stores/sessionStore'

interface SessionSidebarProps {
  onSelectSession: (sessionId: string) => void
  onCreateSession: () => void
}

export const SessionSidebar: React.FC<SessionSidebarProps> = ({
  onSelectSession,
  onCreateSession,
}) => {
  const { groups, searchQuery, setSearchQuery, activeSession } = useSessionStore()
  const [expandedGroups, setExpandedGroups] = useState<Set<string>>(new Set())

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
                    <button
                      key={session.id}
                      onClick={() => onSelectSession(session.id)}
                      className={`w-full px-4 py-2 text-left text-sm hover:bg-blue-50 transition ${
                        activeSession?.id === session.id
                          ? 'bg-blue-100 text-blue-800'
                          : 'text-gray-600'
                      }`}
                    >
                      <div className="truncate">{session.name}</div>
                      <div className="text-xs text-gray-400">
                        {new Date(session.createdAt).toLocaleDateString()}
                      </div>
                    </button>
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
